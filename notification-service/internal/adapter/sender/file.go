package sender

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"uuid"

	"github.com/akhmy/notification-service/internal/domain"
)

type FileSender struct {
	dir string
}

func NewFileSender(dir string) *FileSender {
	return &FileSender{dir: dir}
}

func (s *FileSender) Send(_ context.Context, notification *domain.Notification) error {
	file, err := os.Create(filepath.Join(s.dir, uuid.NewV7().String()))
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	_, err = fmt.Fprintf(
		file,
		"To: %s\n"+
			"Subject: %s\n"+
			"Body: %s",
		notification.Addressee,
		notification.Subject,
		notification.Body,
	)
	if err != nil {
		return fmt.Errorf("write notification: %w", err)
	}

	return nil
}
