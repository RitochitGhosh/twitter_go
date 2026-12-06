package testdb

import (
	"context"
	"errors"
	"testing"

	"github.com/RitochitGhosh/twitter/internal/platfrom/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The compose Postgres (make up). Tests gets a database of their own, never the one the API uses.
const (
	adminURL = "postgres://twitter:twitter@localhost:5433/twitter?sslmode=disable&connect_timeout=5"
	testURL  = "postgres://twitter:twitter@localhost:5433/twitter_test?sslmode=disable&connect_timeout=5"
)

// New returns a pool on twitter_test, migrated, with every table empty.
func New(t *testing.T) *pgxpool.Pool {
	// INFO: What is it? Why is it?
	t.Helper()
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to postgres(did you run make up?): %v", err)
	}
	defer admin.Close(ctx)

	_, err = admin.Exec(ctx, `CREATE DATABASE twitter_test`)
	var pgErr *pgconn.PgError
	if err != nil && !(errors.As(err, &pgErr) && pgErr.Code == "42P04") { // duplicate database
		t.Fatalf("create twitter_test: %v", err)
	}

	if err := postgres.Migrate(testURL); err != nil {
		t.Fatalf("migrate twitter_test: %v", err)
	}

	pool, err := postgres.Connect(ctx, testURL, 0)
	if err != nil {
		t.Fatalf("connect to twitter_test: %v", err)
	}

	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `TRUNCATE users, posts, follows RESTART IDENTITY`); err != nil {
		t.Fatalf("empty the tables: %v", err)
	}

	return pool
}
