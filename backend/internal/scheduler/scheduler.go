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
	db      *sql.DB
	wg      sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc
	running bool
	mu      sync.Mutex
}

func NewScheduler(db *sql.DB) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		db:     db,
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

	s.wg.Add(4)
	go s.scheduleIndexPrices()
	go s.scheduleETFPrices()
	go s.scheduleETFList()
	go s.scheduleETFDetails()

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

func (s *Scheduler) scheduleIndexPrices() {
	defer s.wg.Done()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	time.Sleep(10 * time.Second)

	s.runFetchIndexPrices()

	for {
		select {
		case <-ticker.C:
			s.runFetchIndexPrices()
		case <-s.ctx.Done():
			return
		}
	}
}

func (s *Scheduler) scheduleETFPrices() {
	defer s.wg.Done()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	time.Sleep(15 * time.Second)

	s.runFetchETFPrices()

	for {
		select {
		case <-ticker.C:
			s.runFetchETFPrices()
		case <-s.ctx.Done():
			return
		}
	}
}

func (s *Scheduler) scheduleETFList() {
	defer s.wg.Done()
	ticker := time.NewTicker(7 * 24 * time.Hour)
	defer ticker.Stop()

	time.Sleep(5 * time.Second)

	s.runFetchETFList()

	for {
		select {
		case <-ticker.C:
			s.runFetchETFList()
		case <-s.ctx.Done():
			return
		}
	}
}

func (s *Scheduler) scheduleETFDetails() {
	defer s.wg.Done()
	ticker := time.NewTicker(30 * 24 * time.Hour)
	defer ticker.Stop()

	time.Sleep(20 * time.Second)

	s.runFetchETFDetails()

	for {
		select {
		case <-ticker.C:
			s.runFetchETFDetails()
		case <-s.ctx.Done():
			return
		}
	}
}

func (s *Scheduler) runFetchIndexPrices() {
	if !isTradingTime() {
		return
	}

	slog.Info("scheduler: fetching index prices")
	f := fetcher.NewTencentFetcher(s.db)
	indexes, err := store.GetAllIndexCodes(s.db)
	if err != nil {
		slog.Error("scheduler: failed to get index codes", "error", err)
		return
	}

	for _, idx := range indexes {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		if err := f.FetchIndexKLine(s.ctx, idx, 365, true); err != nil {
			slog.Error("scheduler: failed to fetch index K-line", "code", idx, "error", err)
			continue
		}
	}
	store.UpdateFetchMeta(s.db, "indexes", "success")
	slog.Info("scheduler: index prices fetched")
}

func (s *Scheduler) runFetchETFPrices() {
	if !isTradingTime() {
		return
	}

	slog.Info("scheduler: fetching ETF prices")
	f := fetcher.NewTencentFetcher(s.db)
	etfs, err := store.GetAllETFCodes(s.db)
	if err != nil {
		slog.Error("scheduler: failed to get ETF codes", "error", err)
		return
	}

	for _, etf := range etfs {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		if err := f.FetchKLine(s.ctx, etf, 365, true); err != nil {
			slog.Error("scheduler: failed to fetch ETF K-line", "code", etf, "error", err)
			continue
		}
	}

	slog.Info("scheduler: fetching NAV")
	ef := fetcher.NewEastMoneyFetcher(s.db)
	if err := ef.FetchAllNAV(s.ctx, true); err != nil {
		slog.Error("scheduler: failed to fetch NAV", "error", err)
	}

	store.UpdateFetchMeta(s.db, "prices", "success")
	slog.Info("scheduler: ETF prices fetched")
}

func (s *Scheduler) runFetchETFList() {
	slog.Info("scheduler: fetching ETF list")
	f := fetcher.NewTencentFetcher(s.db)
	if err := f.FetchETFList(s.ctx, false); err != nil {
		slog.Error("scheduler: failed to fetch ETF list", "error", err)
		return
	}
	store.UpdateFetchMeta(s.db, "etf_list", "success")
	slog.Info("scheduler: ETF list fetched")
}

func (s *Scheduler) runFetchETFDetails() {
	slog.Info("scheduler: fetching ETF details")
	f := fetcher.NewEastMoneyFetcher(s.db)
	if err := f.FetchAllETFDetails(s.ctx, false); err != nil {
		slog.Error("scheduler: failed to fetch ETF details", "error", err)
		return
	}
	f.UpdateIndexCodes()
	store.UpdateFetchMeta(s.db, "details", "success")
	slog.Info("scheduler: ETF details fetched")
}

func isTradingTime() bool {
	now := time.Now()

	if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		return false
	}

	hour := now.Hour()
	minute := now.Minute()

	if (hour == 15 && minute >= 30) || hour > 15 {
		return true
	}

	return true
}
