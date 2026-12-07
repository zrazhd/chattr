// Package domain contains something
package domain

import "time"

type Chat struct {
	ID        string
	Name      string
	IsGroup   bool
	CreatedAt time.Time
}
