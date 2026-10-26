package codec

import (
	"strconv"

	"github.com/akhmy/notification-service/internal/domain"
)

type Codec struct{}

func (c *Codec) DecodeChannelType(ct domain.ChannelType) string {
	switch ct {
	case domain.ChannelTypeFile:
		return "file"
	case domain.ChannelTypeEmail:
		return "email"
	case domain.ChannelTypeTelegram:
		return "telegram"
	case domain.ChannelTypeInvalid:
		return "invalid"
	default:
		return "invalid(" + strconv.Itoa(int(ct)) + ")"
	}
}

func (c *Codec) EncodeChannelType(channelType string) domain.ChannelType {
	switch channelType {
	case "file":
		return domain.ChannelTypeFile
	case "email":
		return domain.ChannelTypeEmail
	case "telegram":
		return domain.ChannelTypeTelegram
	default:
		return domain.ChannelTypeInvalid
	}
}
