package fetcher

import (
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
)

type TencentFetcher struct {
	db     *sql.DB
	client *http.Client
}

func NewTencentFetcher(db *sql.DB) *TencentFetcher {
	return &TencentFetcher{
		db: db,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

var fundCodeRegex = regexp.MustCompile(`\["(\d+)","[^"]*","([^"]*)","([^"]*)","[^"]*"\]`)

func isETFCode(code string) bool {
	return strings.HasPrefix(code, "51") ||
		strings.HasPrefix(code, "56") ||
		strings.HasPrefix(code, "159") ||
		strings.HasPrefix(code, "16")
}

var etfFundTypes = map[string]string{
	"指数型-股票":    "股票",
	"指数型-海外股票":  "跨境",
	"指数型-固收":    "债券",
	"指数型-其他":    "其他",
	"QDII-普通股票": "跨境",
	"QDII-混合偏股": "跨境",
	"QDII-混合灵活": "跨境",
	"QDII-商品":   "跨境",
	"QDII-FOF":  "跨境",
	"商品":        "商品",
	"货币型-普通货币":  "货币",
}

func isETFType(fundType string) bool {
	_, ok := etfFundTypes[fundType]
	return ok
}

func (f *TencentFetcher) fetchUTF8(ctx context.Context, url string) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func tencentCode(code string) string {
	if strings.HasPrefix(code, "51") || strings.HasPrefix(code, "56") {
		return "sh" + code
	}
	return "sz" + code
}

func (f *TencentFetcher) saveETF(code, name, assetType string) {
	_, err := f.db.Exec(`
		INSERT OR REPLACE INTO etfs (code, name, asset_type, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, code, name, assetType)
	if err != nil {
		slog.Error("failed to save ETF", "code", code, "error", err)
	}
}

func (f *TencentFetcher) FetchETFList(ctx context.Context, force bool) error {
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

	slog.Info("fetching ETF list from fundcode_search.js")
	body, err := f.fetchUTF8(ctx, "https://fund.eastmoney.com/js/fundcode_search.js")
	if err != nil {
		return fmt.Errorf("fetch fund codes: %w", err)
	}

	matches := fundCodeRegex.FindAllStringSubmatch(string(body), -1)
	slog.Info("fund codes scanned", "total", len(matches))

	var count int
	for _, m := range matches {
		code := m[1]
		name := m[2]
		fundType := m[3]

		if !isETFCode(code) {
			continue
		}
		assetType, ok := etfFundTypes[fundType]
		if !ok {
			continue
		}

		f.saveETF(code, name, assetType)
		count++
	}

	slog.Info("fetched ETF list", "count", count)
	return nil
}

func (f *TencentFetcher) FetchKLine(ctx context.Context, code string, days int, incremental bool) error {
	if incremental {
		days = store.GetIncrementalDays(f.db, "prices", "trade_date", days)
	}
	tcode := tencentCode(code)
	url := fmt.Sprintf("https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,day,,,%d,qfq",
		tcode, days)

	body, err := f.fetchUTF8(ctx, url)
	if err != nil {
		return fmt.Errorf("fetch kline: %w", err)
	}

	var result struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse kline: %w", err)
	}

	codeRaw, ok := result.Data[tcode]
	if !ok {
		slog.Warn("no kline data in response", "code", code)
		return nil
	}

	var codeData struct {
		QfqDay [][]interface{} `json:"qfqday"`
	}
	if err := json.Unmarshal(codeRaw, &codeData); err != nil || codeData.QfqDay == nil {
		var dayData struct {
			Day [][]interface{} `json:"day"`
		}
		if err := json.Unmarshal(codeRaw, &dayData); err != nil || dayData.Day == nil {
			slog.Warn("no kline data found", "code", code)
			return nil
		}
		codeData.QfqDay = dayData.Day
	}

	for _, row := range codeData.QfqDay {
		f.saveKLine(code, row)
	}

	slog.Info("fetched K-line", "code", code, "count", len(codeData.QfqDay))
	return nil
}

func validateKLineData(tradeDate string, open, high, low, close float64, volume int64) bool {
	if tradeDate == "" || len(tradeDate) != 10 {
		return false
	}
	if close < 0 || open < 0 || high < 0 || low < 0 {
		return false
	}
	if high < low || high < open || high < close {
		return false
	}
	if volume < 0 {
		return false
	}
	return true
}

func (f *TencentFetcher) saveKLine(code string, row []interface{}) {
	if len(row) < 7 {
		return
	}

	tradeDate, _ := row[0].(string)
	open, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[1]), 64)
	close, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[2]), 64)
	high, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[3]), 64)
	low, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[4]), 64)
	volumeStr := fmt.Sprintf("%v", row[5])
	volumeFloat, _ := strconv.ParseFloat(volumeStr, 64)
	volume := int64(volumeFloat)

	turnoverStr := fmt.Sprintf("%v", row[6])
	turnover, _ := strconv.ParseFloat(turnoverStr, 64)

	if !validateKLineData(tradeDate, open, high, low, close, volume) {
		slog.Warn("invalid K-line data, skipping", "code", code, "date", tradeDate)
		return
	}

	_, err := f.db.Exec(`
		INSERT OR REPLACE INTO prices (etf_code, trade_date, open, high, low, close, volume, turnover, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, code, tradeDate, open, high, low, close, volume, turnover)
	if err != nil {
		slog.Error("failed to save K-line", "code", code, "date", tradeDate, "error", err)
	}
}

func indexTencentCode(code string) string {
	if strings.HasPrefix(code, "000") || strings.HasPrefix(code, "001") {
		return "sh" + code
	}
	if strings.HasPrefix(code, "399") {
		return "sz" + code
	}
	return "sh" + code
}

func (f *TencentFetcher) FetchIndexKLine(ctx context.Context, code string, days int, incremental bool) error {
	if incremental {
		days = store.GetIncrementalDays(f.db, "index_data", "trade_date", days)
	}
	tcode := indexTencentCode(code)
	url := fmt.Sprintf("https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,day,,,%d,qfq",
		tcode, days)

	body, err := f.fetchUTF8(ctx, url)
	if err != nil {
		return fmt.Errorf("fetch index kline: %w", err)
	}

	var result struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse index kline: %w", err)
	}

	codeRaw, ok := result.Data[tcode]
	if !ok {
		slog.Warn("no index kline data in response", "code", code)
		return nil
	}

	var codeData struct {
		QfqDay [][]interface{} `json:"qfqday"`
	}
	if err := json.Unmarshal(codeRaw, &codeData); err != nil || codeData.QfqDay == nil {
		var dayData struct {
			Day [][]interface{} `json:"day"`
		}
		if err := json.Unmarshal(codeRaw, &dayData); err != nil || dayData.Day == nil {
			slog.Warn("no index kline data found", "code", code)
			return nil
		}
		codeData.QfqDay = dayData.Day
	}

	for _, row := range codeData.QfqDay {
		f.saveIndexKLine(code, row)
	}

	slog.Info("fetched index K-line", "code", code, "count", len(codeData.QfqDay))
	return nil
}

func (f *TencentFetcher) saveIndexKLine(code string, row []interface{}) {
	if len(row) < 6 {
		return
	}

	tradeDate, _ := row[0].(string)
	open, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[1]), 64)
	close, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[2]), 64)
	high, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[3]), 64)
	low, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[4]), 64)

	var prevClose float64
	err := f.db.QueryRow("SELECT close FROM index_data WHERE code = ? AND trade_date < ? ORDER BY trade_date DESC LIMIT 1", code, tradeDate).Scan(&prevClose)
	if err != nil {
		prevClose = open
	}

	var returnRate float64
	if prevClose != 0 {
		returnRate = (close - prevClose) / prevClose * 100
	}

	_, err = f.db.Exec(`
		INSERT OR REPLACE INTO index_data (code, trade_date, open, high, low, close, return_rate, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, code, tradeDate, open, high, low, close, returnRate)
	if err != nil {
		slog.Error("failed to save index K-line", "code", code, "date", tradeDate, "error", err)
	}
}
