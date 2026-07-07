package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"github.com/wsyqn6/etf-analyzer/internal/fetcher"
	"github.com/wsyqn6/etf-analyzer/internal/store"
)

func main() {
	dbPath := flag.String("db", "../../../data/etf.db", "SQLite 路径")
	code := flag.String("code", "", "指定单个 ETF code（留空爬全部）")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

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

	var codes []string
	if *code != "" {
		codes = []string{*code}
	} else {
		codes, err = store.GetAllETFCodes(db)
		if err != nil {
			slog.Error("failed to get ETF codes", "error", err)
			os.Exit(1)
		}
	}
	slog.Info("loaded ETF codes", "count", len(codes))

	f := fetcher.NewEastMoneyFetcher(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	for i, c := range codes {
		slog.Info("fetch", "code", c, "progress", fmt.Sprintf("%d/%d", i+1, len(codes)))
		if err := f.FetchFundData(ctx, c); err != nil {
			slog.Warn("skip", "code", c, "progress", fmt.Sprintf("%d/%d", i+1, len(codes)), "error", err)
			continue
		}
	}

	fmt.Println("all done")
}
