package sender

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/akhmy/notification-service/internal/domain"
	"github.com/akhmy/notification-service/internal/usecase"
)

type TelegramSender struct {
	client *http.Client
	token  string
}

func NewTelegramSender(client *http.Client, token string) *TelegramSender {
	return &TelegramSender{
		client: client,
		token:  token,
	}
}

type telegramMessage struct {
	ChatID    int64  `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

func (s *TelegramSender) Send(ctx context.Context, notification *domain.Notification) error {
	logger, err := usecase.ContextLogger(ctx)
	if err != nil {
		return err
	}

	chatID, err := strconv.Atoi(notification.Addressee)
	if err != nil {
		return err
	}

	body, err := json.Marshal(telegramMessage{
		ChatID:    int64(chatID),
		Text:      string(notification.Body),
		ParseMode: "HTML",
	})
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	resp, err := s.client.Post(
		"https://api.telegram.org/bot"+s.token+"/sendMessage",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	logger.Info("sent message", "response", string(respBody))

	return nil
}
