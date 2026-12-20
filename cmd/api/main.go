package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/RitochitGhosh/twitter/internal/feed"
	"github.com/RitochitGhosh/twitter/internal/platfrom/postgres"
	"github.com/RitochitGhosh/twitter/internal/platfrom/redisx"
	"github.com/RitochitGhosh/twitter/internal/posts"
	"github.com/RitochitGhosh/twitter/internal/timeline"
	"github.com/RitochitGhosh/twitter/internal/users"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("twitter stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not specidied")
	}
	addr := cmp.Or(os.Getenv("ADDR"), ":8082")

	pool, err := postgres.Connect(ctx, url, 0)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer pool.Close()

	if err := postgres.Migrate(url); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	rdb, err := redisx.Connect(ctx, os.Getenv("REDIS_URL"))
	if err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}
	defer rdb.Close()

	big, err := strconv.Atoi(cmp.Or(os.Getenv("BIG_ACCOUNT"), "1000"))
	if err != nil {
		return fmt.Errorf("BIG_ACCOUNT: %w", err)
	}

	timelines := timeline.New(pool, rdb, big)

	mux := http.NewServeMux()
	u := users.New(pool, timelines)
	mux.HandleFunc("POST /users", u.Create)
	mux.HandleFunc("POST /users/{handle}/follow", u.Auth(u.Follow))
	mux.HandleFunc("DELETE /users/{handle}/follow", u.Auth(u.Unfollow))
	p := posts.New(pool, timelines)
	mux.HandleFunc("POST /posts", u.Auth(p.Create))
	mux.HandleFunc("GET /users/{handle}/posts", p.List)
	f := feed.New(pool, timelines)
	mux.HandleFunc("GET /feed", u.Auth(f.List))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       1 * time.Minute,
	}

	errc := make(chan error, 1)
	go func() {
		errc <- srv.ListenAndServe()
	}()
	slog.Info("listenting", "addr", addr)

	// INFO: What does ctx.Done() event actually means?
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		stop()
	}
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
