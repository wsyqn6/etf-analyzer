package main

import (
	"bufio"
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"

	"github.com/wsyqn6/etf-analyzer/internal/api"
	"github.com/wsyqn6/etf-analyzer/internal/scheduler"
	"github.com/wsyqn6/etf-analyzer/internal/store"
)

func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	start := time.Now()
	slog.Info("starting server...")

	dbPath := "../data/etf.db"
	slog.Info("opening database", "path", dbPath)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		slog.Error("failed to open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("initializing database schema")
	if err := store.InitDB(db); err != nil {
		slog.Error("failed to init db", "error", err)
		os.Exit(1)
	}
	slog.Info("database ready", "elapsed", time.Since(start))

	loadEnv(".env")

	apiKey := os.Getenv("TICKFLOW_API_KEY")
	if apiKey == "" {
		slog.Warn("TICKFLOW_API_KEY not set, tickflow fetcher will fail")
	}

	sched := scheduler.NewScheduler(db, apiKey)
	sched.Start()
	defer sched.Stop()

	r := chi.NewRouter()
	api.RegisterRoutes(r, db, apiKey)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		slog.Info("server ready", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown failed", "error", err)
	}

	slog.Info("server exited")
}
