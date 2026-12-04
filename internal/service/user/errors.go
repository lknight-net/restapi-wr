package user

import "errors"

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrRefreshTokenExpired = errors.New("refresh token is expired")
)
