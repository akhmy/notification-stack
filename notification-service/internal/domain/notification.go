package domain

import "errors"

type Notification struct {
	Addressee string
	Subject   string // May be empty
	Body      []byte
}

var (
	ErrEmptyAddressee = errors.New("no addressee specified")
	ErrNoBody         = errors.New("no body specified")
)

func NewNotification(addressee, subject string, body []byte) (*Notification, error) {
	if addressee == "" {
		return nil, ErrEmptyAddressee
	}

	if len(body) == 0 {
		return nil, ErrNoBody
	}

	return &Notification{
		Addressee: addressee,
		Subject:   subject,
		Body:      body,
	}, nil
}
