package model

import "time"

type AccessToken struct {
	ID        int
	UserID    int
	Value     string
	IssuedAt  time.Time
	ExpiredAt time.Time
}

func NewAccessToken(userID int, valueToken string, iat time.Time, exp time.Duration) *AccessToken {
	return &AccessToken{
		UserID:    userID,
		Value:     valueToken,
		IssuedAt:  iat,
		ExpiredAt: iat.Add(exp),
	}
}

type RefreshToken struct {
	ID        int
	UserID    int
	Value     string
	IssuedAt  time.Time
	ExpiredAt time.Time
}

func NewRefreshToken(userID int, valueToken string, iat time.Time, exp time.Duration) *RefreshToken {
	return &RefreshToken{
		UserID:    userID,
		Value:     valueToken,
		IssuedAt:  iat,
		ExpiredAt: iat.Add(exp),
	}
}
