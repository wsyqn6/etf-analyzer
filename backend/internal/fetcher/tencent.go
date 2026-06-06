package fetcher

import (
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

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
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
	"指数型-股票":     "股票",
	"指数型-海外股票":   "跨境",
	"指数型-固收":     "债券",
	"指数型-其他":     "其他",
	"QDII-普通股票":   "跨境",
	"QDII-混合偏股":   "跨境",
	"QDII-混合灵活":   "跨境",
	"QDII-商品":     "跨境",
	"QDII-FOF":    "跨境",
	"商品":         "商品",
	"货币型-普通货币":   "货币",
}

func isETFType(fundType string) bool {
	_, ok := etfFundTypes[fundType]
	return ok
}

func (f *TencentFetcher) fetchUTF8(url string) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (f *TencentFetcher) fetchGBK(url string) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	reader := transform.NewReader(resp.Body, simplifiedchinese.GBK.NewDecoder())
	return io.ReadAll(reader)
}

func tencentCode(code string) string {
	if strings.HasPrefix(code, "51") || strings.HasPrefix(code, "56") {
		return "sh" + code
	}
	return "sz" + code
}

func (f *TencentFetcher) saveETF(code, name, assetType string) {
	var existingName string
	err := f.db.QueryRow("SELECT name FROM etfs WHERE code = ?", code).Scan(&existingName)
	if err == nil && existingName != "" {
		return
	}

	_, err = f.db.Exec(`
		INSERT OR REPLACE INTO etfs (code, name, asset_type, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, code, name, assetType)
	if err != nil {
		slog.Error("failed to save ETF", "code", code, "error", err)
	}
}

func parseTencentQuote(raw string) []string {
	start := strings.Index(raw, "\"")
	if start == -1 {
		return nil
	}
	raw = raw[start+1:]
	end := strings.LastIndex(raw, "\"")
	if end == -1 {
		return nil
	}
	raw = raw[:end]
	return strings.Split(raw, "~")
}

func (f *TencentFetcher) FetchETFList() error {
	slog.Info("fetching ETF list from fundcode_search.js")
	body, err := f.fetchUTF8("https://fund.eastmoney.com/js/fundcode_search.js")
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

func klinePeriod(days int) string {
	if days <= 100 {
		return "day"
	}
	return "day"
}

func (f *TencentFetcher) FetchKLine(code string, days int) error {
	tcode := tencentCode(code)
	url := fmt.Sprintf("https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,%s,,,%d,qfq",
		tcode, klinePeriod(days), days)

	body, err := f.fetchUTF8(url)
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

func (f *TencentFetcher) saveKLine(code string, row []interface{}) {
	if len(row) < 6 {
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

	turnover := float64(volume) * close * 100.0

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

func (f *TencentFetcher) FetchIndexKLine(code string, days int) error {
	tcode := indexTencentCode(code)
	url := fmt.Sprintf("https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,%s,,,%d,qfq",
		tcode, klinePeriod(days), days)

	body, err := f.fetchUTF8(url)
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

	returnRate := (close - open) / open * 100

	_, err := f.db.Exec(`
		INSERT OR REPLACE INTO index_data (code, trade_date, open, high, low, close, return_rate, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, code, tradeDate, open, high, low, close, returnRate)
	if err != nil {
		slog.Error("failed to save index K-line", "code", code, "date", tradeDate, "error", err)
	}
}

func (f *TencentFetcher) FetchQuote(code string) (map[string]string, error) {
	body, err := f.fetchGBK(fmt.Sprintf("https://qt.gtimg.cn/q=%s", tencentCode(code)))
	if err != nil {
		return nil, err
	}
	parts := parseTencentQuote(string(body))
	if parts == nil || len(parts) < 10 {
		return nil, fmt.Errorf("invalid quote for %s", code)
	}
	return map[string]string{
		"code":      code,
		"name":      parts[1],
		"price":     parts[3],
		"prevClose": parts[4],
		"open":      parts[5],
		"volume":    parts[6],
		"high":      parts[33],
		"low":       parts[34],
		"change":    parts[31],
		"changePct": parts[32],
	}, nil
}
