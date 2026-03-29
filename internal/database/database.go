package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(ctx context.Context, connectingString string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(connectingString)
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = 10
	cfg.MaxConnIdleTime = time.Minute

	pl, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if err := pl.Ping(ctx); err != nil {
		pl.Close()
		return nil, err
	}

	return pl, nil
}
