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

type State string

const (
	RefreshTokenStateOn  = "on"
	RefreshTokenStateOff = "off"
)

type RefreshToken struct {
	ID          int
	UserID      int
	Value       string
	SessionUUID string
	IssuedAt    time.Time
	ExpiredAt   time.Time
	State       State
}
