package event

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"strconv"

	"github.com/akhmy/notification-service/internal/usecase"
	"github.com/twmb/franz-go/pkg/kgo"
)

type ProcessEventUseCase interface {
	Execute(ctx context.Context, in *usecase.ProcessEventUseCaseInput) error
}

type KafkaEventConsumer struct {
	logger         *slog.Logger
	client         *kgo.Client
	maxPollRecords int
	processEvent   ProcessEventUseCase
}

func NewKafkaEventConsumer(logger *slog.Logger, client *kgo.Client, maxPollRecords int, processEvent ProcessEventUseCase) (*KafkaEventConsumer, error) {
	return &KafkaEventConsumer{
		logger:         logger,
		client:         client,
		maxPollRecords: maxPollRecords,
		processEvent:   processEvent,
	}, nil
}

func (ec *KafkaEventConsumer) Run(ctx context.Context) error {
	for {
		fetches := ec.client.PollRecords(ctx, ec.maxPollRecords)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			return nil
		}

		if errs := fetches.Errors(); len(errs) > 0 {
			ec.logger.Error("failed to poll fetches", "errors", errs)
		}

		for record := range fetches.RecordsAll() {
			var (
				eventType string
				userID    int = -1
			)

			for _, header := range record.Headers {
				if header.Key == "event_type" {
					eventType = string(header.Value)
				} else if header.Key == "user_id" {
					v, err := strconv.Atoi(string(header.Value))
					if err != nil {
						continue
					}
					userID = v
				}
			}

			if eventType == "" {
				ec.logger.Error("no event type specified")
				continue
			}

			if userID == -1 {
				ec.logger.Error("no user ID specified")
				continue
			}

			payload := make(map[string]any)
			if err := json.Unmarshal(record.Value, &payload); err != nil {
				ec.logger.Error("failed to unmarshal payload", "error", err.Error())
				continue
			}

			if err := ec.processEvent.Execute(usecase.ContextWithLogger(
				ctx, ec.logger.With("somekey", "someval")),
				&usecase.ProcessEventUseCaseInput{
					UserID:    userID,
					EventType: eventType,
					Payload:   payload,
				}); err != nil {
				ec.logger.Error("failed to process event", "error", err.Error())
				continue
			}
		}

		if err := ec.client.CommitUncommittedOffsets(ctx); err != nil {
			ec.logger.Error("failed to commit uncommitted offsets", "error", err.Error())
		}

		ec.client.AllowRebalance()
	}
}
