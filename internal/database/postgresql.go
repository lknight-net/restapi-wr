package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgresql struct {
	Pool   *pgxpool.Pool
	config *pgxpool.Config
}

const (
	defaultMaxConns        = 5
	defaultMaxConnLifeTime = 5 * time.Minute
)

func ParseConfig(username, password, host, port, databaseName string) (*Postgresql, error) {
	pool, err := pgxpool.ParseConfig(fmt.Sprintf("postgres://%s:%s@%s:%s/%s", username, password, host, port, databaseName))
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	pool.MaxConns = defaultMaxConns
	pool.MaxConnLifetime = defaultMaxConnLifeTime

	return &Postgresql{
		config: pool,
	}, nil
}

func (p *Postgresql) SetMaxConns(maxConns int32) {
	p.config.MaxConns = maxConns
}

func (p *Postgresql) SetMinConns(minConns int32) {
	p.config.MinConns = minConns
}

func (p *Postgresql) SetMaxIdleTime(maxIdleTime time.Duration) {
	p.config.MaxConnIdleTime = maxIdleTime
}

func (p *Postgresql) SetMaxLifeTime(maxLifeTime time.Duration) {
	p.config.MaxConnLifetime = maxLifeTime
}

func (p *Postgresql) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}

func (p *Postgresql) Run(ctx context.Context) (*Postgresql, error) {
	pool, err := pgxpool.NewWithConfig(ctx, p.config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	p.Pool = pool

	if err := p.Pool.Ping(ctx); err != nil {
		p.Pool.Close()
		return nil, fmt.Errorf("ping pool: %w", err)
	}
	return p, nil
}
