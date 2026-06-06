package fetcher

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type EastMoneyFetcher struct {
	db *sql.DB
}

func NewEastMoneyFetcher(db *sql.DB) *EastMoneyFetcher {
	return &EastMoneyFetcher{db: db}
}

type ETFData struct {
	Code          string      `json:"f12"`
	Name          string      `json:"f14"`
	IndexCode     string      `json:"f205"`
	IndexName     string      `json:"f204"`
	FeeRatio      string      `json:"f116"`
	ManagementFee string      `json:"f117"`
	CustodyFee    string      `json:"f118"`
	ListedDate    string      `json:"f222"`
	Issuer        interface{} `json:"f255"`
}

func (f *EastMoneyFetcher) FetchETFList() error {
	url := "https://push2.eastmoney.com/api/qt/clist/get?pn=1&pz=500&po=1&np=1&ut=bd1d9ddb04089700cf9c27f6f7426281&fltt=2&invt=2&fid=f3&fs=m:0+t:5+f:!50&fields=f12,f14,f204,f205,f116,f117,f118,f222,f255"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Referer", "https://www.eastmoney.com/")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result struct {
		Data struct {
			Data []ETFData `json:"diff"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	for _, item := range result.Data.Data {
		f.saveETF(item)
	}

	slog.Info("fetched ETFs", "count", len(result.Data.Data))
	return nil
}

func (f *EastMoneyFetcher) saveETF(data ETFData) {
	feeRatio, _ := strconv.ParseFloat(data.FeeRatio, 64)
	managementFee, _ := strconv.ParseFloat(data.ManagementFee, 64)
	custodyFee, _ := strconv.ParseFloat(data.CustodyFee, 64)

	issuer := ""
	switch v := data.Issuer.(type) {
	case string:
		issuer = v
	case float64:
		issuer = strconv.FormatFloat(v, 'f', -1, 64)
	}

	_, err := f.db.Exec(`
		INSERT OR REPLACE INTO etfs (code, name, index_code, index_name, fee_ratio, management_fee, custody_fee, listed_date, issuer)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, data.Code, data.Name, data.IndexCode, data.IndexName, feeRatio, managementFee, custodyFee, data.ListedDate, issuer)

	if err != nil {
		slog.Error("failed to save ETF", "code", data.Code, "error", err)
	}
}

func (f *EastMoneyFetcher) FetchPrice(code string) error {
	url := fmt.Sprintf("https://push2.eastmoney.com/api/qt/ulist.np/get?secids=1.%s&fields=f57,f58,f116,f117,f118,f152,f168,f169,f170,f171,f172,f173,f174,f175,f176,f177,f178,f179,f180,f181,f182,f183,f184,f185,f186,f187,f188,f189,f190,f191,f192,f193,f194,f195,f196,f197,f198,f199,f200,f201,f202,f203,f204,f205,f206,f207,f208,f209,f210,f211,f212,f213,f214,f215,f216,f217,f218,f219,f220,f221,f222,f223,f224,f225,f226,f227,f228,f229,f230,f231,f232,f233,f234,f235,f236,f237,f238,f239,f240,f241,f242,f243,f244,f245,f246,f247,f248,f249,f250,f251,f252,f253,f254,f255,f256,f257,f258,f259,f260,f261,f262,f263,f264,f265,f266,f267,f268,f269,f270,f271,f272,f273,f274,f275,f276,f277,f278,f279,f280,f281,f282,f283,f284,f285,f286,f287,f288,f289,f290,f291,f292,f293,f294,f295,f296,f297,f298,f299,f300", code)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result struct {
		Data struct {
			Data []struct {
				TradeDate string `json:"f58"`
				Open      string `json:"f116"`
				High      string `json:"f117"`
				Low       string `json:"f118"`
				Close     string `json:"f152"`
				Volume    string `json:"f168"`
				Turnover  string `json:"f169"`
				NAV       string `json:"f252"`
			} `json:"diff"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	for _, item := range result.Data.Data {
		f.savePrice(code, item)
	}

	return nil
}

func (f *EastMoneyFetcher) savePrice(code string, item struct {
	TradeDate string `json:"f58"`
	Open      string `json:"f116"`
	High      string `json:"f117"`
	Low       string `json:"f118"`
	Close     string `json:"f152"`
	Volume    string `json:"f168"`
	Turnover  string `json:"f169"`
	NAV       string `json:"f252"`
}) {
	open, _ := strconv.ParseFloat(item.Open, 64)
	high, _ := strconv.ParseFloat(item.High, 64)
	low, _ := strconv.ParseFloat(item.Low, 64)
	close, _ := strconv.ParseFloat(item.Close, 64)
	volume, _ := strconv.ParseInt(item.Volume, 10, 64)
	turnover, _ := strconv.ParseFloat(item.Turnover, 64)
	nav, _ := strconv.ParseFloat(item.NAV, 64)

	_, err := f.db.Exec(`
		INSERT OR REPLACE INTO prices (etf_code, trade_date, open, high, low, close, volume, turnover, nav)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, code, item.TradeDate, open, high, low, close, volume, turnover, nav)

	if err != nil {
		slog.Error("failed to save price", "code", code, "error", err)
	}
}
