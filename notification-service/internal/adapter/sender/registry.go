package sender

import (
	"github.com/akhmy/notification-service/internal/adapter/codec"
	"github.com/akhmy/notification-service/internal/domain"
	"github.com/akhmy/notification-service/internal/usecase"
)

type Registry struct {
	senders map[domain.ChannelType]usecase.Sender
	codec   codec.Codec
}

func NewRegistry(senders map[domain.ChannelType]usecase.Sender) *Registry {
	return &Registry{senders: senders}
}

type NotRegisteredError struct {
	ChannelType string
}

func (e *NotRegisteredError) Error() string {
	return "no sender specified for channel type \"" + e.ChannelType + "\""
}

func (r *Registry) Get(ct domain.ChannelType) (usecase.Sender, error) {
	sender, ok := r.senders[ct]
	if !ok {
		return nil, &NotRegisteredError{ChannelType: r.codec.DecodeChannelType(ct)}
	}

	return sender, nil
}
