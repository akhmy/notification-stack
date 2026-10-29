package usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/akhmy/notification-service/internal/adapter/renderer/renderertest"
	"github.com/akhmy/notification-service/internal/adapter/sender/sendertest"
	"github.com/akhmy/notification-service/internal/adapter/store/storetest"
	"github.com/akhmy/notification-service/internal/domain"
	"github.com/akhmy/notification-service/internal/usecase"
	"github.com/stretchr/testify/assert"
)

func contextWithLogger(t *testing.T) context.Context {
	t.Helper()

	return usecase.ContextWithLogger(t.Context(), slog.New(slog.NewTextHandler(os.Stdout, nil)))
}

var errMock = errors.New("mock error")

func TestProcessEventUseCase_Execute(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		routes    usecase.EventRouteStore
		renderers usecase.RendererRegistry
		senders   usecase.SenderRegistry
		ctx       context.Context
		in        *usecase.ProcessEventUseCaseInput
		checkFunc func(t *testing.T, err error)
	}{
		{
			name: "valid",
			routes: storetest.MockEventRouteStore{
				ListUserEventRoutesFunc: func(ctx context.Context, eventType string, userID int) ([]usecase.EventRoute, error) {
					return []usecase.EventRoute{
						{
							ChannelType:  domain.ChannelTypeFile,
							TemplateFile: "test",
							Address:      "test",
						},
					}, nil
				},
			},
			renderers: renderertest.MockRendererRegistry{
				GetFunc: func(templateFile string) (usecase.Renderer, error) {
					return renderertest.MockRenderer{
						RenderFunc: func(data map[string]any) ([]byte, error) {
							return []byte("test"), nil
						},
					}, nil
				},
			},
			senders: sendertest.MockSenderRegistry{
				GetFunc: func(ct domain.ChannelType) (usecase.Sender, error) {
					return sendertest.MockSender{
						SendFunc: func(ctx context.Context, notification *domain.Notification) error {
							return nil
						},
					}, nil
				},
			},
			ctx: contextWithLogger(t),
			in: &usecase.ProcessEventUseCaseInput{
				UserID:    1,
				EventType: "mock_event",
				Payload: map[string]any{
					"something": "something",
				},
			},
			checkFunc: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:      "no logger",
			routes:    storetest.MockEventRouteStore{},
			renderers: renderertest.MockRendererRegistry{},
			senders:   sendertest.MockSenderRegistry{},
			ctx:       t.Context(),
			in:        &usecase.ProcessEventUseCaseInput{},
			checkFunc: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, usecase.ErrNoLogger)
			},
		},
		{
			name: "no routes",
			routes: storetest.MockEventRouteStore{
				ListUserEventRoutesFunc: func(ctx context.Context, eventType string, userID int) ([]usecase.EventRoute, error) {
					return []usecase.EventRoute{}, nil
				},
			},
			renderers: renderertest.MockRendererRegistry{},
			senders:   sendertest.MockSenderRegistry{},
			ctx:       contextWithLogger(t),
			in:        &usecase.ProcessEventUseCaseInput{},
			checkFunc: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, usecase.ErrNoRoutes)
			},
		},
		{
			name: "all routes failed",
			routes: storetest.MockEventRouteStore{
				ListUserEventRoutesFunc: func(ctx context.Context, eventType string, userID int) ([]usecase.EventRoute, error) {
					return []usecase.EventRoute{
						{
							ChannelType:  domain.ChannelTypeFile,
							TemplateFile: "test",
							Address:      "test",
						},
					}, nil
				},
			},
			renderers: renderertest.MockRendererRegistry{
				GetFunc: func(templateFile string) (usecase.Renderer, error) {
					return &renderertest.MockRenderer{
						RenderFunc: func(data map[string]any) ([]byte, error) {
							return nil, nil
						},
					}, nil
				},
			},
			senders: sendertest.MockSenderRegistry{
				GetFunc: func(ct domain.ChannelType) (usecase.Sender, error) {
					return &sendertest.MockSender{
						SendFunc: func(ctx context.Context, notification *domain.Notification) error {
							return errMock
						},
					}, nil
				},
			},
			ctx: contextWithLogger(t),
			in:  &usecase.ProcessEventUseCaseInput{},
			checkFunc: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, usecase.ErrAllRoutesFailed)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			uc := usecase.NewProcessEventUseCase(test.routes, test.renderers, test.senders)
			err := uc.Execute(test.ctx, test.in)
			test.checkFunc(t, err)
		})
	}
}
