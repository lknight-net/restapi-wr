package model

import "time"

type AccessToken struct {
	ID          int
	UserID      int
	Value       string
	SessionUUID string
	IssuedAt    time.Time
	ExpiredAt   time.Time
}

type RefreshToken struct {
	ID          int
	UserID      int
	Value       string
	SessionUUID string
	IssuedAt    time.Time
	ExpiredAt   time.Time
}
