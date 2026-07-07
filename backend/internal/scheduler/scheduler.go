package scheduler

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"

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

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.runFetchETFList()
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
