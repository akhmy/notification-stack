package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/akhmy/notification-service/internal/domain"
)

type EventRoute struct {
	ChannelType  domain.ChannelType
	TemplateFile string
	Address      string
}

type EventRouteStore interface {
	ListUserEventRoutes(ctx context.Context, eventType string, userID int) ([]EventRoute, error)
}

type Sender interface {
	Send(ctx context.Context, notification *domain.Notification) error
}

type SenderRegistry interface {
	Get(ct domain.ChannelType) (Sender, error)
}

type Renderer interface {
	Render(data map[string]any) ([]byte, error)
}

type RendererRegistry interface {
	Get(templateFile string) (Renderer, error)
}

type ProcessEventUseCase struct {
	routes    EventRouteStore
	senders   SenderRegistry
	renderers RendererRegistry
}

func NewProcessEventUseCase(
	routes EventRouteStore,
	renderers RendererRegistry,
	senders SenderRegistry,
) *ProcessEventUseCase {
	return &ProcessEventUseCase{
		routes:    routes,
		renderers: renderers,
		senders:   senders,
	}
}

var (
	ErrNoRoutes        = errors.New("no routes")
	ErrAllRoutesFailed = errors.New("all routes failed")
)

type ProcessEventUseCaseInput struct {
	UserID    int
	EventType string
	Payload   map[string]any
}

func (uc *ProcessEventUseCase) Execute(ctx context.Context, in *ProcessEventUseCaseInput) error {
	logger, err := ContextLogger(ctx)
	if err != nil {
		return fmt.Errorf("get context logger: %w", err)
	}

	routes, err := uc.routes.ListUserEventRoutes(ctx, in.EventType, in.UserID)
	if err != nil {
		return fmt.Errorf("list user event routes: %w", err)
	}

	if len(routes) == 0 {
		return ErrNoRoutes
	}

	for _, route := range routes {
		sender, err := uc.senders.Get(route.ChannelType)
		if err != nil {
			logger.Warn("failed to get sender", "error", err.Error())
			continue
		}

		renderer, err := uc.renderers.Get(route.TemplateFile)
		if err != nil {
			logger.Warn("failed to get renderer", "error", err.Error())
			continue
		}

		body, err := renderer.Render(in.Payload)
		if err != nil {
			logger.Warn("failed to render notification", "error", err.Error())
			continue
		}

		notification, err := domain.NewNotification(
			route.Address,
			"fake subject",
			body,
		)
		if err != nil {
			logger.Warn("failed to create notification", "error", err.Error())
			continue
		}

		err = sender.Send(ctx, notification)
		if err != nil {
			logger.Warn("failed to send notification", "error", err.Error())
			continue
		}

		return nil
	}

	return ErrAllRoutesFailed
}
