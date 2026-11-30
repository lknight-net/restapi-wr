package jwt

import "github.com/golang-jwt/jwt/v5"

type Claims struct {
	UserID      int
	SessionUUID string
	TokenType   string
	jwt.RegisteredClaims
}

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)
