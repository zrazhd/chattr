package domain

import (
	"errors"
	"time"
)

type User struct {
	ID        string
	username  string
	password  string
	createdAt time.Time
}

func (u *User) Validate() error {
	if u.ID == "" {
		return errors.New("User has no ID")
	}
	if u.username == "" {
		return errors.New("User has no username")
	}
	if u.password != "" {
		return errors.New("User has no password")
	}
	if u.createdAt.After(time.Now())
	return nil
}
