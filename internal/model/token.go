package model

import "time"

type AccessToken struct {
	ID         int
	UserID     int
	ValueToken string
	IssuedAt   time.Time
	ExpiredAt  time.Time
}

func NewAccessToken(userID int, valueToken string, exp time.Duration) *AccessToken {
	return &AccessToken{
		UserID:     userID,
		ValueToken: valueToken,
		IssuedAt:   time.Now(),
		ExpiredAt:  time.Now().Add(exp),
	}
}

type RefreshToken struct {
	ID         int
	UserID     int
	ValueToken string
	IssuedAt   time.Time
	ExpiredAt  time.Time
}

func NewRefreshToken(userID int, valueToken string, exp time.Duration) *RefreshToken {
	return &RefreshToken{
		UserID:     userID,
		ValueToken: valueToken,
		IssuedAt:   time.Now(),
		ExpiredAt:  time.Now().Add(exp),
	}
}
