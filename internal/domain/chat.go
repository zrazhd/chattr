// Package domain contains something
package domain

import (
	"context"
	"time"
)

type Chat struct {
	ID        string
	Name      string
	IsGroup   bool
	CreatedAt time.Time
}

type ChatRepo interface {
	Save(ctx context.Context, chat *Chat) error
	IsMember(ctx context.Context, chatID, senderID string) (bool, error)
}
