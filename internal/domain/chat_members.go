package domain

import "time"

type ChatMembers struct {
	ChatID   string
	UserID   string
	Role     string
	JoinedAt time.Time
}
