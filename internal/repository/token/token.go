package token

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"restapi-watermark-remove/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Token struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

func (t *Token) UpdateActualRefreshTokenState(ctx context.Context, userID int) error {
	query := `
		UPDATE tokens
		SET state = $1
		WHERE user_id = $2 AND state = $3
	`

	tag, err := t.pool.Exec(ctx, query, model.RefreshTokenStateOff, userID, model.RefreshTokenStateOn)
	if err != nil {
		return fmt.Errorf("failed to update actual refresh token state: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrTokenNotFound
	}

	return nil
}

func (t *Token) GetRefreshTokenBySessionUUIDAndUserID(ctx context.Context, userID int, sessionUUID string) (*model.RefreshToken, error) {
	query := `SELECT id, user_id, session_uuid, iot, exp FROM tokens WHERE user_id = $1 AND session_uuid = $2 AND state = $3`

	var token model.RefreshToken
	err := t.pool.QueryRow(ctx, query, userID, sessionUUID, model.RefreshTokenStateOn).Scan(&token.ID, &token.UserID, &token.SessionUUID, &token.IssuedAt, &token.ExpiredAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			t.log.ErrorContext(ctx, "token not found", "user_id", userID, "session_uuid", sessionUUID)
			return nil, ErrTokenNotFound
		}
		t.log.ErrorContext(ctx, "failed to get refresh token", "error", err)
		return nil, err
	}
	return &token, nil
}

func (t *Token) CreateRefreshToken(ctx context.Context, refreshToken *model.RefreshToken) (int, error) {
	query := `INSERT INTO tokens (user_id, value, session_uuid, iot, exp, state) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	var refreshTokenID int
	err := t.pool.QueryRow(ctx, query, &refreshToken.UserID, &refreshToken.Value, &refreshToken.SessionUUID, &refreshToken.IssuedAt, &refreshToken.ExpiredAt, &refreshToken.State).Scan(&refreshTokenID)
	if err != nil {
		t.log.ErrorContext(ctx, "failed to create refresh token", "error", err)
	}
	return refreshTokenID, err
}

func NewTokenRepository(pool *pgxpool.Pool, log *slog.Logger) *Token {
	return &Token{pool: pool, log: log}
}
