package pgx

import (
	"context"

	"github.com/akhmy/notification-service/internal/adapter/store/pgx/sqlc"
	"github.com/akhmy/notification-service/internal/domain"
	"github.com/akhmy/notification-service/internal/usecase"
)

type ChannelTypeCodec interface {
	EncodeChannelType(channelType string) domain.ChannelType
	DecodeChannelType(channelType domain.ChannelType) string
}

type EventRouteStore struct {
	queries *sqlc.Queries
	codec   ChannelTypeCodec
}

func NewEventRouteStore(queries *sqlc.Queries, codec ChannelTypeCodec) *EventRouteStore {
	return &EventRouteStore{
		queries: queries,
		codec:   codec,
	}
}

func (ers *EventRouteStore) ListUserEventRoutes(ctx context.Context, eventType string, userID int) ([]usecase.EventRoute, error) {
	in := sqlc.ListUserEventRoutesParams{
		EventType: eventType,
		UserID:    int64(userID),
	}
	rows, err := ers.queries.ListUserEventRoutes(ctx, in)
	if err != nil {
		return nil, err
	}

	routes := make([]usecase.EventRoute, 0, len(rows))
	for _, row := range rows {
		routes = append(routes, usecase.EventRoute{
			ChannelType:  ers.codec.EncodeChannelType(row.Name),
			TemplateFile: row.TemplateFile,
			Address:      row.Address,
		})
	}

	return routes, nil
}
