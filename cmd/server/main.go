package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LAGGOUNE-Walid/go-observability-api/internal/health"
	"github.com/LAGGOUNE-Walid/go-observability-api/internal/metrics"
	"github.com/LAGGOUNE-Walid/go-observability-api/internal/middleware"
	"github.com/LAGGOUNE-Walid/go-observability-api/internal/product"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("DATABASE_URL must be set")
		os.Exit(1)
	}

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = ":8080"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		slog.Error("database unreachable", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to database")

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS products (
		id         SERIAL PRIMARY KEY,
		name       VARCHAR(255) NOT NULL,
		price      DECIMAL(10,2) NOT NULL,
		stock      INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`); err != nil {
		slog.Error("failed to run migration", "error", err)
		os.Exit(1)
	}

	metrics.Register()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(middleware.Metrics)
	r.Use(middleware.RateLimit)
	// for k8s
	r.Get("/health/live", health.NewHandler(db).Live)
	r.Get("/health/ready", health.NewHandler(db).Ready)

	r.Handle("/metrics", promhttp.Handler())

	productHandler := product.NewHandler(product.NewRepository(db))
	r.Mount("/api/products", productHandler.Routes())

	srv := &http.Server{
		Addr:    port,
		Handler: r,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-quit
		slog.Info("shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	slog.Info("server started", "port", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
