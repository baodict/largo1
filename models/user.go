package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            string     `json:"role" db:",default"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func ManageMembers() auth.Ability[User] {
	return func(_ context.Context, user *User) error { return auth.Allow(user != nil && user.Role == "admin") }
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
