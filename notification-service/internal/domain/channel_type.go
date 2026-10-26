package domain

type ChannelType int

const (
	ChannelTypeInvalid ChannelType = iota
	ChannelTypeFile
	ChannelTypeEmail
	ChannelTypeTelegram
)

func (ct ChannelType) Valid() bool {
	switch ct {
	case ChannelTypeFile, ChannelTypeEmail, ChannelTypeTelegram:
		return true
	default:
		return false
	}
}
