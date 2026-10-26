package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/akhmy/notification-service/internal/adapter/codec"
	"github.com/akhmy/notification-service/internal/adapter/event"
	"github.com/akhmy/notification-service/internal/adapter/renderer"
	"github.com/akhmy/notification-service/internal/adapter/sender"
	"github.com/akhmy/notification-service/internal/adapter/store/pgx"
	"github.com/akhmy/notification-service/internal/adapter/store/pgx/sqlc"
	"github.com/akhmy/notification-service/internal/domain"
	"github.com/akhmy/notification-service/internal/pkg/config"
	pkgpgx "github.com/akhmy/notification-service/internal/pkg/pgx"
	"github.com/akhmy/notification-service/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/resend/resend-go/v4"
	"github.com/twmb/franz-go/pkg/kgo"
)

var (
	//go:embed templates
	tmplFS embed.FS
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.ReadConfig()
	if err != nil {
		logger.Error("failed to read config", "error", err.Error())
		os.Exit(1)
	}

	resendAPIKeyBytes, err := os.ReadFile(cfg.Resend.APIKeyFile)
	if err != nil {
		logger.Error("failed to read resend api key", "error", err.Error())
		os.Exit(1)
	}

	pwBytes, err := os.ReadFile(cfg.DB.PasswordFile)
	if err != nil {
		logger.Error("failed to read password file", "error", err.Error())
		os.Exit(1)
	}

	connString := pkgpgx.BuildConnString(
		cfg.DB.User,
		string(pwBytes),
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
		cfg.DB.Options...,
	)

	resendClient := resend.NewClient(string(resendAPIKeyBytes))

	telegramTokenBytes, err := os.ReadFile(cfg.TelegramTokenFile)
	if err != nil {
		logger.Error("failed to read telegram token file", "error", err.Error())
		os.Exit(1)
	}

	senders := sender.NewRegistry(map[domain.ChannelType]usecase.Sender{
		domain.ChannelTypeFile:     sender.NewFileSender(cfg.FileSenderDir),
		domain.ChannelTypeEmail:    sender.NewEmailSender(resendClient, cfg.Resend.From),
		domain.ChannelTypeTelegram: sender.NewTelegramSender(http.DefaultClient, string(telegramTokenBytes)),
	})

	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		logger.Error("failed to create pgx pool", "error", err.Error())
		os.Exit(1)
	}
	queries := sqlc.New(pool)

	codec := &codec.Codec{}

	routes := pgx.NewEventRouteStore(queries, codec)

	subFS, err := fs.Sub(tmplFS, "templates")
	if err != nil {
		logger.Error("failed to sub fs", "error", err.Error())
		os.Exit(1)
	}

	renderers := renderer.NewRegistry(subFS, codec)

	processEvent := usecase.NewProcessEventUseCase(routes, renderers, senders)

	kgoClient, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Kafka.Brokers...),
		kgo.ConsumeTopics(cfg.Kafka.Topics...),
		kgo.ConsumerGroup(cfg.Kafka.ConsumerGroup),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		logger.Error("failed to create kgo client", "error", err.Error())
		os.Exit(1)
	}

	consumer, err := event.NewKafkaEventConsumer(logger, kgoClient, cfg.Kafka.MaxPollRecords, processEvent)
	if err != nil {
		logger.Error("failed to create kafka event consumer", "error", err.Error())
		os.Exit(1)
	}

	runCtx, runCancel := context.WithCancel(context.Background())
	defer runCancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- consumer.Run(runCtx)
	}()

	sigCtx, sigCancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer sigCancel()

	select {
	case err := <-errCh:
		logger.Error("consumer error", "error", err.Error())
	case <-sigCtx.Done():
		logger.Info("shutdown signal intercepted", "cause", context.Cause(sigCtx))
		runCancel()
	}
}
