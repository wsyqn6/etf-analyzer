package scheduler

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"time"

	"github.com/wsyqn6/etf-analyzer/internal/fetcher"
	"github.com/wsyqn6/etf-analyzer/internal/store"
)

type Scheduler struct {
	db     *sql.DB
	apiKey string
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc
	running bool
	mu      sync.Mutex
}

func NewScheduler(db *sql.DB, apiKey string) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		db:     db,
		apiKey: apiKey,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	s.wg.Add(3)
	go func() {
		defer s.wg.Done()
		s.runFetchETFList()
	}()
	go func() {
		defer s.wg.Done()
		s.runFetchQuotes()
	}()
	go func() {
		defer s.wg.Done()
		s.runFetchKLines()
	}()

	slog.Info("scheduler started")
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()

	s.cancel()
	s.wg.Wait()
	slog.Info("scheduler stopped")
}

func (s *Scheduler) runFetchETFList() {
	slog.Info("scheduler: fetching ETF list")
	f := fetcher.NewTickFlowFetcher(s.db, s.apiKey)
	if err := f.FetchETFList(s.ctx, false); err != nil {
		slog.Error("scheduler: failed to fetch ETF list", "error", err)
		return
	}
	store.UpdateFetchMeta(s.db, "etf_list", "success")
	slog.Info("scheduler: ETF list fetched")
}

func (s *Scheduler) runFetchQuotes() {
	delay := 10 * time.Second
	interval := 30 * time.Minute

	timer := time.NewTimer(delay)
	defer timer.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-timer.C:
			now := time.Now()
			hour := now.Hour()
			// only fetch during trading hours (9:00-15:30)
			if hour < 9 || (hour == 15 && now.Minute() > 30) || hour > 15 {
				timer.Reset(interval)
				continue
			}

			slog.Info("scheduler: fetching quotes")
			f := fetcher.NewTickFlowFetcher(s.db, s.apiKey)
			if err := f.FetchQuotes(s.ctx); err != nil {
				slog.Error("scheduler: failed to fetch quotes", "error", err)
			} else {
				store.UpdateFetchMeta(s.db, "quotes", "success")
				slog.Info("scheduler: quotes fetched")
			}
			timer.Reset(interval)
		}
	}
}

func (s *Scheduler) runFetchKLines() {
	delay := 30 * time.Second

	timer := time.NewTimer(delay)
	defer timer.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-timer.C:
			now := time.Now()
			marketClose := time.Date(now.Year(), now.Month(), now.Day(), 15, 30, 0, 0, now.Location())

			if now.Before(marketClose) {
				next := marketClose.Add(time.Minute)
				timer.Reset(time.Until(next))
				continue
			}

			slog.Info("scheduler: fetching klines")
			f := fetcher.NewTickFlowFetcher(s.db, s.apiKey)
			count, err := f.FetchAllKLines(s.ctx, true)
			if err != nil {
				slog.Error("scheduler: failed to fetch klines", "error", err)
			} else {
				store.UpdateFetchMeta(s.db, "klines", "success")
				store.RefreshETFRefs(s.db)
				slog.Info("scheduler: klines fetched", "count", count)
			}

			timer.Reset(24 * time.Hour)
		}
	}
}
