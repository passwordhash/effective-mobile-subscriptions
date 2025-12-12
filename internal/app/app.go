// Package app includes application setup, db connections, and service initialization.
package app

import (
	"context"
	"effective-mobile-subscriptions/internal/config"
	pgPkg "effective-mobile-subscriptions/pkg/postgres"
	"log/slog"

	httpapp "effective-mobile-subscriptions/internal/app/http"
)

type App struct {
	Srv *httpapp.App
}

func New(
	ctx context.Context,
	lgr *slog.Logger,
	cfg *config.Config,
) *App {
	pgPool, err := pgPkg.NewPool(ctx, cfg.PG.DSN(), pgPkg.WithMaxConns(cfg.PG.MaxConns))
	if err != nil {
		panic("failed to connect to postgres: " + err.Error())
	}

	_ = pgPool

	srv := httpapp.New(
		lgr,
		httpapp.WithPort(cfg.HTTP.Port),
		httpapp.WithReadTimeout(cfg.HTTP.ReadTimeout),
		httpapp.WithWriteTimeout(cfg.HTTP.WriteTimeout),
		httpapp.WithRequestTimeout(cfg.HTTP.GatewayTimeout),
	)

	return &App{
		Srv: srv,
	}
}
