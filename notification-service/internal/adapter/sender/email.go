package sender

import (
	"context"
	"fmt"

	"github.com/akhmy/notification-service/internal/domain"
	"github.com/resend/resend-go/v4"
)

type EmailSender struct {
	client *resend.Client
	from   string
}

func NewEmailSender(client *resend.Client, from string) *EmailSender {
	return &EmailSender{
		client: client,
		from:   from,
	}
}

func (s *EmailSender) Send(ctx context.Context, notification *domain.Notification) error {
	params := &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{notification.Addressee},
		Subject: notification.Subject,
		Text:    string(notification.Body),
	}

	_, err := s.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}
