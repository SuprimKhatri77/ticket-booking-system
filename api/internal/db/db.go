package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New opens a connection pool and checks that the database answers.
func New(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	// limits only the ping, the pool itself lives as long as ctx
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("cannot establish a connection with the db: %w", err)
	}

	// pgxpool.New doesn't wait for a connection, so this is the real check
	err = pool.Ping(pingCtx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("cannot reach the database: %w", err)
	}

	return pool, nil
}
