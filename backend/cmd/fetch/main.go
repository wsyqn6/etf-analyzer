package main

import (
	"bufio"
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/wsyqn6/etf-analyzer/internal/fetcher"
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
	forceKLines := flag.Bool("force-klines", false, "重新拉取全部 klines (无视增量)")
	skipQuotes := flag.Bool("skip-quotes", false, "跳过 quotes 拉取")
	skipKLines := flag.Bool("skip-klines", false, "跳过 klines 拉取")
	dbPath := flag.String("db", "../data/etf.db", "SQLite 路径")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	loadEnv("../.env")

	apiKey := os.Getenv("TICKFLOW_API_KEY")
	if apiKey == "" {
		slog.Error("TICKFLOW_API_KEY not set")
		os.Exit(1)
	}

	slog.Info("opening database", "path", *dbPath)
	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		slog.Error("failed to open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := store.InitDB(db); err != nil {
		slog.Error("failed to init db", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	f := fetcher.NewTickFlowFetcher(db, apiKey)

	// 1. ETF list
	slog.Info("[1/3] fetching ETF list")
	if err := f.FetchETFList(ctx, false); err != nil {
		slog.Error("fetch ETF list failed", "error", err)
		os.Exit(1)
	}
	store.UpdateFetchMeta(db, "etf_list", "success")

	// 2. Quotes
	if !*skipQuotes {
		slog.Info("[2/3] fetching quotes")
		start := time.Now()
		if err := f.FetchQuotes(ctx); err != nil {
			slog.Error("fetch quotes failed", "error", err)
		} else {
			store.UpdateFetchMeta(db, "quotes", "success")
			slog.Info("quotes done", "elapsed", time.Since(start).Round(time.Second))
		}
	} else {
		slog.Info("[2/3] skipping quotes")
	}

	// 3. Klines
	if !*skipKLines {
		slog.Info("[3/3] fetching klines")
		start := time.Now()
		count, err := f.FetchAllKLines(ctx, !*forceKLines)
		if err != nil {
			slog.Error("fetch klines failed", "error", err)
			os.Exit(1)
		}
		store.UpdateFetchMeta(db, "klines", "success")
		store.RefreshETFRefs(db)
		slog.Info("klines done", "count", count, "elapsed", time.Since(start).Round(time.Second))
	} else {
		slog.Info("[3/3] skipping klines")
	}

	fmt.Println("all done")
}
