package model

import "time"

type User struct {
	ID        int     `json:"id"`
	Name      *string `json:"username"`
	Password  *string
	CreatedAt time.Time `json:"created_at"`
}
