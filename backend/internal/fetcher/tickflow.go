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
	"strings"
	"time"

	"github.com/wsyqn6/etf-analyzer/internal/store"
)

const (
	tickFlowBaseURL = "https://api.tickflow.org/v1"
	batchSize       = 1000
)

type TickFlowFetcher struct {
	db     *sql.DB
	client *http.Client
	apiKey string
}

func NewTickFlowFetcher(db *sql.DB, apiKey string) *TickFlowFetcher {
	return &TickFlowFetcher{
		db:     db,
		client: &http.Client{Timeout: 60 * time.Second},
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
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tickflow GET %s: %s body=%s", url, resp.Status, string(body))
	}

	return body, nil
}

func (f *TickFlowFetcher) doPost(ctx context.Context, url string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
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
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tickflow POST %s: %s body=%s", url, resp.Status, string(body))
	}

	return body, nil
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
		INSERT OR REPLACE INTO etfs (code, symbol, name, name_en, asset_type, exchange, region, type,
			listing_date, total_shares, float_shares, tick_size, limit_up, limit_down, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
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
