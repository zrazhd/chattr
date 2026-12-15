package domain

import (
	"context"
	"errors"
	"time"
)

type Message struct {
	ID        string
	ChatID    string
	SenderID  string
	Content   string
	CreatedAt time.Time
}

func (m *Message) Validate() error {
	if m.ID == "" {
		return errors.New("Message doesn't have ID")
	}
	if m.ChatID == "" {
		return errors.New("Message doesn't have ChatID")
	}
	if m.SenderID == "" {
		return errors.New("Message doesn't have SenderID")
	}
	if m.Content == "" {
		return errors.New("Message doesn't have Content")
	}
	if m.CreatedAt.After(time.Now()) {
		return errors.New("Message cannot be created after time now")
	}

	return nil
}

type MessageRepo interface {
	SaveMessage(ctx context.Context, mes *Message) error
	DeleteMessage(ctx context.Context, messageID string) error
	IsHisMessage(ctx context.Context, messageID, senderID string) (bool, error)
}
