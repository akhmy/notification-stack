package storetest

import (
	"context"

	"github.com/akhmy/notification-service/internal/usecase"
)

type MockEventRouteStore struct {
	ListUserEventRoutesFunc func(ctx context.Context, eventType string, userID int) ([]usecase.EventRoute, error)
}

func (m MockEventRouteStore) ListUserEventRoutes(ctx context.Context, eventType string, userID int) ([]usecase.EventRoute, error) {
	return m.ListUserEventRoutesFunc(ctx, eventType, userID)
}
