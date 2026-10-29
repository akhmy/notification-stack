package domain_test

import (
	"testing"

	"github.com/akhmy/notification-service/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewNotification(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, addressee, subject string
		body                     []byte
		checkFunc                func(t *testing.T, n *domain.Notification, err error)
	}{
		{
			name:      "valid",
			addressee: "test",
			subject:   "test",
			body:      []byte("test"),
			checkFunc: func(t *testing.T, n *domain.Notification, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "test", n.Addressee)
				assert.Equal(t, "test", n.Subject)
				assert.Equal(t, []byte("test"), n.Body)
			},
		},
		{
			name:      "empty addressee",
			addressee: "",
			subject:   "test",
			body:      []byte("test"),
			checkFunc: func(t *testing.T, n *domain.Notification, err error) {
				assert.Nil(t, n)
				assert.ErrorIs(t, err, domain.ErrEmptyAddressee)
			},
		},
		{
			name:      "no body",
			addressee: "test",
			subject:   "test",
			body:      []byte{},
			checkFunc: func(t *testing.T, n *domain.Notification, err error) {
				assert.Nil(t, n)
				assert.ErrorIs(t, err, domain.ErrNoBody)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			notification, err := domain.NewNotification(test.addressee, test.subject, test.body)
			test.checkFunc(t, notification, err)
		})
	}
}
