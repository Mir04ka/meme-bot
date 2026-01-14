package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var pool *pgxpool.Pool
var loc *time.Location

func NewDB(ctx context.Context, connectingString string) error {
	cfg, err := pgxpool.ParseConfig(connectingString)
	if err != nil {
		return err
	}

	cfg.MaxConns = 10
	cfg.MaxConnIdleTime = time.Minute

	pl, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}

	if err := pl.Ping(ctx); err != nil {
		pl.Close()
		return err
	}

	pool = pl

	return nil
}

func Init() {
	loc, _ = time.LoadLocation("Europe/Moscow")
}
