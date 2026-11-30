package model

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      *string   `json:"username"`
	Password  string    `json:"-"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
