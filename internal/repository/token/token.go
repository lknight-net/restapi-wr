package token

import (
	"context"
	"log/slog"
	"restapi-watermark-remove/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Token struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

func (t *Token) CreateRefreshToken(ctx context.Context, refreshToken *model.RefreshToken) (int, error) {
	query := `INSERT INTO tokens (user_id, value, session_uuid, iot, exp) VALUES ($, $, $, $, $) RETURNINT id`

	var refreshTokenID int
	err := t.pool.QueryRow(ctx, query, &refreshToken.UserID, &refreshToken.Value, &refreshToken.SessionUUID, &refreshToken.IssuedAt, &refreshToken.ExpiredAt).Scan(&refreshTokenID)
	if err != nil {
		t.log.ErrorContext(ctx, "failed to create refresh token", "error", err)
	}
	return refreshTokenID, err
}

func NewTokenRepository(pool *pgxpool.Pool, log *slog.Logger) *Token {
	return &Token{pool: pool, log: log}
}
