package models

import (
	"time"

	"github.com/lib/pq"
)

type AccountType string

const (
	AccountTypeUser  AccountType = "user"
	AccountTypeAdmin AccountType = "admin"
)

type User struct {
	ID           string         `json:"id" db:"id"`
	Username     string         `json:"username" db:"username"`
	Email        string         `json:"email" db:"email"`
	PasswordHash string         `json:"-" db:"password_hash"`
	Name         string         `json:"name" db:"name"`
	AccountType  AccountType    `json:"account_type" db:"account_type"`
	Scopes       pq.StringArray `json:"scopes" db:"scopes"`
	TOTPSecret   *string        `json:"-" db:"totp_secret"`
	TOTPEnabled  bool           `json:"totp_enabled" db:"totp_enabled"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at"`
}

type RefreshToken struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
}
