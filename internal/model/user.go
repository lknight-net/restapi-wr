package model

import "time"

// User
//
// # IsEmailConfirmation default false
//
// # CreatedAt generate on level database
//
// Password saves password_hash
type User struct {
	ID                  int       `json:"id"`
	Name                *string   `json:"name"`
	Password            string    `json:"-"`
	Email               string    `json:"email"`
	IsEmailConfirmation bool      `json:"-"`
	CreatedAt           time.Time `json:"created_at"`
}
