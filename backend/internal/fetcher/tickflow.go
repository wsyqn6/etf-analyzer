package fetcher

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wsyqn6/etf-analyzer/internal/store"
	"golang.org/x/time/rate"
)

const (
	tickFlowBaseURL = "https://api.tickflow.org/v1"
	batchSize       = 1000
)

var tickFlowLimiter = rate.NewLimiter(rate.Every(6*time.Second), 1)

var retryAfterRe = regexp.MustCompile(`请\s*(\d+)\s*ms\s*后重试`)

func parseRetryDelay(body []byte, resp *http.Response) time.Duration {
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if sec, err := strconv.Atoi(ra); err == nil {
			return time.Duration(sec) * time.Second
		}
	}
	m := retryAfterRe.FindSubmatch(body)
	if len(m) >= 2 {
		if ms, err := strconv.Atoi(string(m[1])); err == nil {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return 0
}

type TickFlowFetcher struct {
	db     *sql.DB
	client *http.Client
	apiKey string
}

func NewTickFlowFetcher(db *sql.DB, apiKey string) *TickFlowFetcher {
	return &TickFlowFetcher{
		db:     db,
		client: &http.Client{Timeout: 120 * time.Second},
		apiKey: apiKey,
	}
}

type instrument struct {
	Symbol   string         `json:"symbol"`
	Code     string         `json:"code"`
	Name     string         `json:"name"`
	Exchange string         `json:"exchange"`
	Region   string         `json:"region"`
	Type     string         `json:"type"`
	Ext      *instrumentExt `json:"ext,omitempty"`
}

type instrumentExt struct {
	ListingDate string  `json:"listing_date"`
	TotalShares float64 `json:"total_shares"`
	FloatShares float64 `json:"float_shares"`
	NameEn      string  `json:"name_en"`
	TickSize    float64 `json:"tick_size"`
	LimitUp     float64 `json:"limit_up"`
	LimitDown   float64 `json:"limit_down"`
}

type universeDetailResponse struct {
	Data universeDetail `json:"data"`
}

type universeDetail struct {
	Symbols     []string `json:"symbols"`
	SymbolCount int      `json:"symbol_count"`
}

type instrumentsRequest struct {
	Symbols []string `json:"symbols"`
}

type instrumentsResponse struct {
	Data []instrument `json:"data"`
}

type quoteResponse struct {
	Data []quoteData `json:"data"`
}

type quoteData struct {
	Symbol    string    `json:"symbol"`
	LastPrice float64   `json:"last_price"`
	PrevClose float64   `json:"prev_close"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Volume    int64     `json:"volume"`
	Amount    float64   `json:"amount"`
	Timestamp int64     `json:"timestamp"`
	Session   string    `json:"session"`
	Ext       *quoteExt `json:"ext,omitempty"`
}

type quoteExt struct {
	Amplitude    float64 `json:"amplitude"`
	ChangeAmount float64 `json:"change_amount"`
	ChangePct    float64 `json:"change_pct"`
	Name         string  `json:"name"`
	TurnoverRate float64 `json:"turnover_rate"`
}

type klinesResponse struct {
	Data klinesData `json:"data"`
}

type klinesData struct {
	Symbol string      `json:"symbol"`
	Period string      `json:"period"`
	Klines []klineItem `json:"klines"`
}

type klineItem struct {
	Timestamp int64   `json:"timestamp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
	Amount    float64 `json:"amount"`
}

type klinesBatchResponse struct {
	Data map[string]compactKlineData `json:"data"`
}

type compactKlineData struct {
	Timestamp []int64   `json:"timestamp"`
	Open      []float64 `json:"open"`
	High      []float64 `json:"high"`
	Low       []float64 `json:"low"`
	Close     []float64 `json:"close"`
	Volume    []int64   `json:"volume"`
	Amount    []float64 `json:"amount"`
}

const klinesBatchSize = 50

func inferAssetType(name, code string) string {
	upper := strings.ToUpper(name)
	if strings.Contains(upper, "黄金") || strings.Contains(upper, "金ETF") {
		return "商品"
	}
	if strings.Contains(upper, "债券") || strings.Contains(upper, "国债") ||
		strings.Contains(upper, "转债") || strings.Contains(upper, "城投") {
		return "债券"
	}
	if strings.Contains(upper, "货币") || strings.Contains(upper, "现金") {
		return "货币"
	}
	if strings.Contains(upper, "恒生") || strings.Contains(upper, "H股") ||
		strings.Contains(upper, "纳指") || strings.Contains(upper, "标普") ||
		strings.Contains(upper, "日经") || strings.Contains(upper, "德国") ||
		strings.Contains(upper, "海外") || strings.Contains(upper, "全球") ||
		strings.Contains(upper, "美元") || strings.Contains(upper, "亚太") ||
		strings.Contains(upper, "欧洲") || strings.Contains(upper, "美股") ||
		strings.Contains(upper, "中概") || strings.Contains(upper, "港股") {
		return "跨境"
	}
	if strings.HasPrefix(code, "513") || strings.HasPrefix(code, "1598") ||
		strings.HasPrefix(code, "1597") || strings.HasPrefix(code, "161") {
		return "跨境"
	}
	return "股票"
}

func (f *TickFlowFetcher) doGet(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for range 3 {
		if err := tickFlowLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-API-Key", f.apiKey)
		req.Header.Set("User-Agent", "etf-analyzer/1.0")

		resp, err := f.client.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			if resp.StatusCode == http.StatusTooManyRequests {
				delay := parseRetryDelay(body, resp)
				if delay > 0 {
					slog.Warn("rate limited, retrying", "url", url, "retry_after", delay)
					select {
					case <-time.After(delay):
						lastErr = fmt.Errorf("tickflow GET %s: %s body=%s", url, resp.Status, string(body))
						continue
					case <-ctx.Done():
						return nil, ctx.Err()
					}
				}
			}
			return nil, fmt.Errorf("tickflow GET %s: %s body=%s", url, resp.Status, string(body))
		}

		return body, nil
	}

	return nil, fmt.Errorf("tickflow GET %s: max retries exceeded: %w", url, lastErr)
}

func (f *TickFlowFetcher) doPost(ctx context.Context, url string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for range 3 {
		if err := tickFlowLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-API-Key", f.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "etf-analyzer/1.0")

		resp, err := f.client.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			if resp.StatusCode == http.StatusTooManyRequests {
				delay := parseRetryDelay(body, resp)
				if delay > 0 {
					slog.Warn("rate limited, retrying", "url", url, "retry_after", delay)
					select {
					case <-time.After(delay):
						lastErr = fmt.Errorf("tickflow POST %s: %s body=%s", url, resp.Status, string(body))
						continue
					case <-ctx.Done():
						return nil, ctx.Err()
					}
				}
			}
			return nil, fmt.Errorf("tickflow POST %s: %s body=%s", url, resp.Status, string(body))
		}

		return body, nil
	}

	return nil, fmt.Errorf("tickflow POST %s: max retries exceeded: %w", url, lastErr)
}

func (f *TickFlowFetcher) fetchUniverseSymbols(ctx context.Context) ([]string, error) {
	body, err := f.doGet(ctx, tickFlowBaseURL+"/universes/CN_ETF")
	if err != nil {
		return nil, err
	}

	var resp universeDetailResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse universe: %w", err)
	}

	return resp.Data.Symbols, nil
}

func (f *TickFlowFetcher) batchFetchInstruments(ctx context.Context, symbols []string) ([]instrument, error) {
	body, err := f.doPost(ctx, tickFlowBaseURL+"/instruments", instrumentsRequest{Symbols: symbols})
	if err != nil {
		return nil, err
	}

	var resp instrumentsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse instruments: %w", err)
	}

	return resp.Data, nil
}

func (f *TickFlowFetcher) fetchAllInstrumentDetails(ctx context.Context) ([]instrument, error) {
	slog.Info("fetching CN_ETF universe symbols")
	symbols, err := f.fetchUniverseSymbols(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch universe: %w", err)
	}
	slog.Info("got universe symbols", "count", len(symbols))

	var all []instrument
	for i := 0; i < len(symbols); i += batchSize {
		end := i + batchSize
		if end > len(symbols) {
			end = len(symbols)
		}
		batch := symbols[i:end]

		insts, err := f.batchFetchInstruments(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("batch %d-%d: %w", i, end, err)
		}
		all = append(all, insts...)
		slog.Info("batch instruments fetched", "batch", fmt.Sprintf("%d-%d", i, end), "count", len(insts))
	}

	return all, nil
}

func (f *TickFlowFetcher) saveETF(inst instrument, assetType string) {
	ext := inst.Ext
	listingDate := ""
	totalShares := 0.0
	floatShares := 0.0
	nameEn := ""
	tickSize := 0.0
	limitUp := 0.0
	limitDown := 0.0
	if ext != nil {
		listingDate = ext.ListingDate
		totalShares = ext.TotalShares
		floatShares = ext.FloatShares
		nameEn = ext.NameEn
		tickSize = ext.TickSize
		limitUp = ext.LimitUp
		limitDown = ext.LimitDown
	}
	_, err := f.db.Exec(`
		INSERT INTO etfs (code, symbol, name, name_en, asset_type, exchange, region, type,
			listing_date, total_shares, float_shares, tick_size, limit_up, limit_down, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(code) DO UPDATE SET
			symbol = excluded.symbol,
			name = excluded.name,
			name_en = excluded.name_en,
			asset_type = excluded.asset_type,
			exchange = excluded.exchange,
			region = excluded.region,
			type = excluded.type,
			listing_date = excluded.listing_date,
			total_shares = excluded.total_shares,
			float_shares = excluded.float_shares,
			tick_size = excluded.tick_size,
			limit_up = excluded.limit_up,
			limit_down = excluded.limit_down,
			updated_at = CURRENT_TIMESTAMP
	`, inst.Code, inst.Symbol, inst.Name, nameEn, assetType, inst.Exchange, inst.Region, inst.Type,
		listingDate, totalShares, floatShares, tickSize, limitUp, limitDown)
	if err != nil {
		slog.Error("failed to save ETF", "code", inst.Code, "error", err)
	}
}

func (f *TickFlowFetcher) FetchETFList(ctx context.Context, force bool) error {
	if !force {
		lastFetched, _, _ := store.GetFetchMeta(f.db, "etf_list")
		if lastFetched != "" {
			last, err := time.Parse("2006-01-02 15:04:05", lastFetched)
			if err == nil && time.Since(last).Hours() < 168 {
				slog.Info("ETF list recently fetched, skipping", "last_fetched", lastFetched)
				return nil
			}
		}
		var count int
		err := f.db.QueryRow("SELECT COUNT(*) FROM etfs").Scan(&count)
		if err == nil && count > 0 {
			slog.Info("ETF list already exists, skipping", "count", count)
			return nil
		}
	}

	slog.Info("fetching ETF list from TickFlow")
	insts, err := f.fetchAllInstrumentDetails(ctx)
	if err != nil {
		return fmt.Errorf("fetch instruments: %w", err)
	}

	for _, inst := range insts {
		assetType := inferAssetType(inst.Name, inst.Code)
		f.saveETF(inst, assetType)
	}

	slog.Info("fetched ETF list", "count", len(insts))
	return nil
}

func (f *TickFlowFetcher) FetchQuotes(ctx context.Context) error {
	slog.Info("fetching quotes from TickFlow")

	body, err := f.doPost(ctx, tickFlowBaseURL+"/quotes", map[string]any{
		"universes": []string{"CN_ETF"},
	})
	if err != nil {
		return fmt.Errorf("fetch quotes: %w", err)
	}

	var resp quoteResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("parse quotes: %w", err)
	}

	tradeDate := time.Now().Format("2006-01-02")
	saved := 0
	for _, q := range resp.Data {
		code := extractCode(q.Symbol)
		if code == "" {
			continue
		}
		amplitude := 0.0
		changeAmt := 0.0
		changePct := 0.0
		turnover := 0.0
		if q.Ext != nil {
			amplitude = q.Ext.Amplitude
			changeAmt = q.Ext.ChangeAmount
			changePct = q.Ext.ChangePct
			turnover = q.Ext.TurnoverRate
		}

		_, err := f.db.Exec(`
			INSERT OR REPLACE INTO quotes (etf_code, trade_date, last_price, prev_close, open, high, low,
				change_pct, change_amt, amplitude, volume, amount, turnover, ts, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		`, code, tradeDate, q.LastPrice, q.PrevClose, q.Open, q.High, q.Low,
			changePct, changeAmt, amplitude, q.Volume, q.Amount, turnover, q.Timestamp)
		if err != nil {
			slog.Error("failed to upsert quote", "code", code, "error", err)
			continue
		}
		saved++
	}

	slog.Info("quotes fetched", "saved", saved)
	return nil
}

func extractCode(symbol string) string {
	parts := strings.Split(symbol, "_")
	return parts[len(parts)-1]
}

func (f *TickFlowFetcher) FetchKLines(ctx context.Context, symbol string, startTime int64) error {
	url := fmt.Sprintf("%s/klines?symbol=%s&period=1d&count=10000", tickFlowBaseURL, symbol)
	if startTime > 0 {
		url += fmt.Sprintf("&start_time=%d", startTime)
	}

	body, err := f.doGet(ctx, url)
	if err != nil {
		return fmt.Errorf("fetch klines for %s: %w", symbol, err)
	}

	var resp klinesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("parse klines for %s: %w", symbol, err)
	}

	code := extractCode(symbol)
	if code == "" || len(resp.Data.Klines) == 0 {
		return nil
	}

	tx, err := f.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO klines (etf_code, trade_date, open, high, low, close, volume, amount)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	inserted := 0
	for _, k := range resp.Data.Klines {
		tradeDate := msToDate(k.Timestamp)
		if tradeDate == "" {
			continue
		}
		_, err := stmt.Exec(code, tradeDate, k.Open, k.High, k.Low, k.Close, k.Volume, k.Amount)
		if err != nil {
			slog.Error("failed to insert kline", "code", code, "date", tradeDate, "error", err)
			continue
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit klines for %s: %w", symbol, err)
	}

	slog.Info("klines fetched", "symbol", symbol, "inserted", inserted)
	return nil
}

func (f *TickFlowFetcher) fetchKLinesBatch(ctx context.Context, symbols []string, startTime int64) error {
	url := fmt.Sprintf("%s/klines/batch?symbols=%s&period=1d&count=10000",
		tickFlowBaseURL, strings.Join(symbols, ","))
	if startTime > 0 {
		url += fmt.Sprintf("&start_time=%d", startTime)
	}

	body, err := f.doGet(ctx, url)
	if err != nil {
		return err
	}

	var resp klinesBatchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("parse batch klines: %w", err)
	}

	tx, err := f.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO klines (etf_code, trade_date, open, high, low, close, volume, amount)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for sym, kd := range resp.Data {
		code := extractCode(sym)
		if code == "" {
			continue
		}
		for i := range kd.Timestamp {
			tradeDate := msToDate(kd.Timestamp[i])
			if tradeDate == "" {
				continue
			}
			_, err := stmt.Exec(code, tradeDate, kd.Open[i], kd.High[i],
				kd.Low[i], kd.Close[i], kd.Volume[i], kd.Amount[i])
			if err != nil {
				slog.Error("failed to insert kline", "code", code, "date", tradeDate, "error", err)
			}
		}
	}

	return tx.Commit()
}

func (f *TickFlowFetcher) FetchAllKLines(ctx context.Context, incremental bool) (int, error) {
	symbols, err := store.GetAllETFSymbols(f.db)
	if err != nil {
		return 0, fmt.Errorf("get ETF symbols: %w", err)
	}
	if len(symbols) == 0 {
		slog.Warn("no ETF symbols found")
		return 0, nil
	}

	startTime := int64(0)
	if incremental {
		for _, sym := range symbols {
			code := extractCode(sym)
			lastDate := store.GetLastKlineDate(f.db, code)
			if lastDate != "" {
				t, err := time.Parse("2006-01-02", lastDate)
				if err == nil {
					st := t.AddDate(0, 0, 1).UnixMilli()
					if startTime == 0 || st < startTime {
						startTime = st
					}
				}
			}
		}
	}

	total := 0
	for i := 0; i < len(symbols); i += klinesBatchSize {
		end := i + klinesBatchSize
		if end > len(symbols) {
			end = len(symbols)
		}
		batch := symbols[i:end]

		select {
		case <-ctx.Done():
			return total, ctx.Err()
		default:
		}

		if err := f.fetchKLinesBatch(ctx, batch, startTime); err != nil {
			slog.Error("failed to fetch klines batch", "batch", fmt.Sprintf("%d-%d", i, end), "error", err)
			continue
		}
		total += len(batch)
	}

	slog.Info("all klines fetched", "count", total)
	return total, nil
}

func msToDate(ms int64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(ms).Format("2006-01-02")
}
