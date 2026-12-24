package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"go-gin-mining-oms-system-be/internal/docs"
)

const (
	defaultPort       = "8080"
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func newRouter() *gin.Engine {
	startedAt := time.Now().UTC()

	r := gin.New()
	r.Use(gin.Recovery())
	if err := r.SetTrustedProxies(nil); err != nil {
		slog.Error("failed to set trusted proxies", "error", err)
		os.Exit(1)
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service":     "go-gin-mining-oms-system-be",
			"name":        "Mining OMS API",
			"description": "Backend REST API for Mining Operations Management System (Mining OMS), managing identity, inventory, procurement, operations, assets, finance, approval workflows, and audit logs.",
			"docs":        "/docs",
			"openapi":     "/openapi.yaml",
			"health":      "/health",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		now := time.Now().UTC()
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "go-gin-mining-oms-system-be",
			"name":      "Mining OMS API",
			"timestamp": now.Format(time.RFC3339),
			"uptime":    now.Sub(startedAt).Round(time.Millisecond).String(),
		})
	})

	docs.RegisterRoutes(r)

	return r
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newRouter(),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		slog.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
			os.Exit(1)
		}
	}
}
