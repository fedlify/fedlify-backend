package infra

import (
	"context"
	"errors"
)

type Pool struct {
	DSN string
}

func NewPostgresPool(ctx context.Context, dsn string) (*Pool, error) {
	_ = ctx
	if dsn == "" {
		return nil, errors.New("postgres: empty dsn")
	}
	return &Pool{DSN: dsn}, nil
}
