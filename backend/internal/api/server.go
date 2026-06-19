// Package api contains the HTTP server: routing, middleware and handlers.
package api

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"myv2ex/internal/auth"
	"myv2ex/internal/config"
	"myv2ex/internal/db/sqlc"
)

// Server bundles the dependencies every handler needs.
type Server struct {
	cfg    config.Config
	pool   *pgxpool.Pool      // raw pool, used for transactions
	q      *sqlc.Queries      // generated, type-safe queries
	tokens *auth.TokenManager // JWT issue/verify
}

// NewServer constructs a Server from its dependencies.
func NewServer(cfg config.Config, pool *pgxpool.Pool) *Server {
	return &Server{
		cfg:    cfg,
		pool:   pool,
		q:      sqlc.New(pool),
		tokens: auth.NewTokenManager(cfg.JWTSecret, cfg.JWTExpiryHours),
	}
}
