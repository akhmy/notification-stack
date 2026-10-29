package sendertest

import (
	"context"

	"github.com/akhmy/notification-service/internal/domain"
	"github.com/akhmy/notification-service/internal/usecase"
)

type MockSenderRegistry struct {
	GetFunc func(ct domain.ChannelType) (usecase.Sender, error)
}

func (m MockSenderRegistry) Get(ct domain.ChannelType) (usecase.Sender, error) {
	return m.GetFunc(ct)
}

type MockSender struct {
	SendFunc func(ctx context.Context, notification *domain.Notification) error
}

func (m MockSender) Send(ctx context.Context, notification *domain.Notification) error {
	return m.SendFunc(ctx, notification)
}
