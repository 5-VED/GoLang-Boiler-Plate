package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/yourorg/go-boilerplate/internal/config"
	"github.com/yourorg/go-boilerplate/internal/routes"
	"gorm.io/gorm"
)

// Server wraps net/http.Server with a configured Gin engine.
type Server struct {
	httpServer *http.Server
	cfg        *config.Config
	log        zerolog.Logger
}

// New builds the HTTP server and wires all routes.
func New(cfg *config.Config, db *gorm.DB, rdb *redis.Client, log zerolog.Logger) *Server {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New() // no default middleware — we add our own
	routes.Setup(engine, cfg, db, rdb, log)

	srv := &http.Server{
		Addr:         cfg.Server.Addr(),
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &Server{httpServer: srv, cfg: cfg, log: log}
}

// Start begins listening for HTTP connections.
func (s *Server) Start() error {
	s.log.Info().Str("addr", s.cfg.Server.Addr()).Msg("HTTP server listening")
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen: %w", err)
	}
	return nil
}

// Shutdown gracefully drains active connections.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
