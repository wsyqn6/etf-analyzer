package fetcher

import (
	"context"
	"database/sql"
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

type EastMoneyFetcher struct {
	db      *sql.DB
	client  *http.Client
	limiter *rate.Limiter
}

func NewEastMoneyFetcher(db *sql.DB) *EastMoneyFetcher {
	return &EastMoneyFetcher{
		db:     db,
		client: &http.Client{Timeout: 30 * time.Second},
		limiter: rate.NewLimiter(rate.Every(1*time.Second), 1),
	}
}

var (
	mgmtFeeRe  = regexp.MustCompile(`管理费率[^<]*</td>[^<]*<td[^>]*>([\d.]+)%`)
	custFeeRe  = regexp.MustCompile(`托管费率[^<]*</td>[^<]*<td[^>]*>([\d.]+)%`)
	trackingRe = regexp.MustCompile(`跟踪标的[：:]\s*([^<\n]{2,40})`)
)

func (f *EastMoneyFetcher) fetchHTML(ctx context.Context, url string) (string, error) {
	if err := f.limiter.Wait(ctx); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := f.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (f *EastMoneyFetcher) fetchFees(ctx context.Context, code string) (mgmtFee, custFee float64, err error) {
	url := fmt.Sprintf("https://fund.eastmoney.com/f10/jjfl_%s.html", code)
	html, err := f.fetchHTML(ctx, url)
	if err != nil {
		return 0, 0, fmt.Errorf("fetch jjfl: %w", err)
	}

	if m := mgmtFeeRe.FindStringSubmatch(html); len(m) >= 2 {
		mgmtFee, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := custFeeRe.FindStringSubmatch(html); len(m) >= 2 {
		custFee, _ = strconv.ParseFloat(m[1], 64)
	}
	return mgmtFee, custFee, nil
}

func (f *EastMoneyFetcher) fetchTrackingIndex(ctx context.Context, code string) (string, error) {
	url := fmt.Sprintf("https://fund.eastmoney.com/%s.html", code)
	html, err := f.fetchHTML(ctx, url)
	if err != nil {
		return "", fmt.Errorf("fetch fund page: %w", err)
	}

	if m := trackingRe.FindStringSubmatch(html); len(m) >= 2 {
		return strings.TrimSpace(m[1]), nil
	}
	return "", nil
}

func (f *EastMoneyFetcher) FetchFundData(ctx context.Context, code string) error {
	mgmtFee, custFee, err := f.fetchFees(ctx, code)
	if err != nil {
		return err
	}

	trackingIndex, err := f.fetchTrackingIndex(ctx, code)
	if err != nil {
		return err
	}

	slog.Info("fund data",
		"code", code,
		"mgmt_fee", mgmtFee,
		"cust_fee", custFee,
		"tracking", trackingIndex)
	return store.UpsertETFFundData(f.db, code, trackingIndex, mgmtFee, custFee)
}
