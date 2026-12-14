package domain

import (
	"context"
	"errors"
	"time"
)

type User struct {
	ID        string
	Username  string
	Email     string
	Password  string
	CreatedAt time.Time
}

func (u *User) Validate() error {
	if u.ID == "" {
		return errors.New("User has no ID")
	}
	if u.Username == "" {
		return errors.New("User has no username")
	}
	if u.Password == "" {
		return errors.New("User has no password")
	}
	if u.CreatedAt.After(time.Now()) {
		return errors.New("User created after NOW")
	}
	return nil
}

type UserRepo interface {
	SaveUser(ctx context.Context, u *User) error
	GetUserByID(ctx context.Context, ID string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
}
