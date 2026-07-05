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
)

type EastMoneyFetcher struct {
	db     *sql.DB
	client *http.Client
}

func NewEastMoneyFetcher(db *sql.DB) *EastMoneyFetcher {
	return &EastMoneyFetcher{
		db: db,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (f *EastMoneyFetcher) fetchHTML(ctx context.Context, url string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://fund.eastmoney.com/")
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

func extractValue(html, key string) string {
	pattern := regexp.MustCompile(`<th>` + regexp.QuoteMeta(key) + `</th>\s*<td[^>]*>([\s\S]*?)</td>`)
	matches := pattern.FindStringSubmatch(html)
	if len(matches) >= 2 {
		val := strings.TrimSpace(matches[1])
		val = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(val, "")
		val = strings.ReplaceAll(val, "&nbsp;", "")
		return strings.TrimSpace(val)
	}
	return ""
}

func extractFloatValue(html, key string) float64 {
	value := extractValue(html, key)
	if value == "" {
		return 0
	}
	parts := strings.Split(value, "%")
	if len(parts) > 0 {
		val, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		if err == nil {
			return val / 100
		}
	}
	return 0
}

func extractScaleValue(html string) float64 {
	value := extractValue(html, "净资产规模")
	if value == "" {
		return 0
	}
	value = strings.ReplaceAll(value, ",", "")
	pattern := regexp.MustCompile(`([\d.]+)亿元`)
	matches := pattern.FindStringSubmatch(value)
	if len(matches) >= 2 {
		val, err := strconv.ParseFloat(matches[1], 64)
		if err == nil {
			return val
		}
	}
	return 0
}

func extractIssuer(html string) string {
	return extractValue(html, "基金管理人")
}

func extractListedDate(html string) string {
	value := extractValue(html, "成立日期/规模")
	if value == "" {
		return ""
	}
	pattern := regexp.MustCompile(`(\d{4}年\d{2}月\d{2}日)`)
	matches := pattern.FindStringSubmatch(value)
	if len(matches) >= 2 {
		return strings.ReplaceAll(strings.ReplaceAll(matches[1], "年", "-"), "月", "-")[:10]
	}
	return ""
}

func (f *EastMoneyFetcher) FetchETFDetail(ctx context.Context, code string) error {
	url := fmt.Sprintf("https://fundf10.eastmoney.com/jbgk_%s.html", code)
	body, err := f.fetchHTML(ctx, url)
	if err != nil {
		return fmt.Errorf("fetch ETF detail: %w", err)
	}

	managementFee := extractFloatValue(body, "管理费率")
	custodyFee := extractFloatValue(body, "托管费率")
	indexName := extractValue(body, "跟踪标的")
	issuer := extractIssuer(body)
	listedDate := extractListedDate(body)
	scale := extractScaleValue(body)

	feeRatio := managementFee + custodyFee

	if indexName == "" && managementFee == 0 && custodyFee == 0 && issuer == "" {
		slog.Warn("no detail data found", "code", code)
		return nil
	}

	_, err = f.db.Exec(`
		UPDATE etfs SET 
			index_name = ?, 
			fee_ratio = ?, 
			management_fee = ?, 
			custody_fee = ?, 
			issuer = ?, 
			listed_date = ?, 
			scale = ?, 
			updated_at = CURRENT_TIMESTAMP
		WHERE code = ?
	`, indexName, feeRatio, managementFee, custodyFee, issuer, listedDate, scale, code)

	if err != nil {
		slog.Error("failed to update ETF detail", "code", code, "error", err)
		return err
	}

	slog.Info("fetched ETF detail", "code", code, "index", indexName, "fee", feeRatio, "issuer", issuer)
	return nil
}

func (f *EastMoneyFetcher) FetchAllETFDetails(ctx context.Context, force bool) error {
	if !force {
		lastFetched, _, _ := store.GetFetchMeta(f.db, "details")
		if lastFetched != "" {
			last, err := time.Parse("2006-01-02 15:04:05", lastFetched)
			if err == nil && time.Since(last).Hours() < 720 {
				slog.Info("ETF details recently fetched, skipping", "last_fetched", lastFetched)
				return nil
			}
		}

		var count int
		err := f.db.QueryRow("SELECT COUNT(*) FROM etfs WHERE index_name IS NOT NULL AND index_name != ''").Scan(&count)
		if err == nil && count > 0 {
			slog.Info("ETF details already exist, fetching only missing", "complete_count", count)
			rows, err := f.db.Query("SELECT code FROM etfs WHERE index_name IS NULL OR index_name = ''")
			if err != nil {
				return fmt.Errorf("get ETF codes with missing details: %w", err)
			}
			defer rows.Close()

			var codes []string
			for rows.Next() {
				var code string
				if err := rows.Scan(&code); err != nil {
					continue
				}
				codes = append(codes, code)
			}

			if len(codes) == 0 {
				slog.Info("no ETFs need details, skipping")
				return nil
			}

			return f.fetchETFDetailsBatch(ctx, codes)
		}
	}

	rows, err := f.db.Query("SELECT code FROM etfs")
	if err != nil {
		return fmt.Errorf("get ETF codes: %w", err)
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			continue
		}
		codes = append(codes, code)
	}

	return f.fetchETFDetailsBatch(ctx, codes)
}

func (f *EastMoneyFetcher) fetchETFDetailsBatch(ctx context.Context, codes []string) error {
	var success, failed int
	for i, code := range codes {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := f.FetchETFDetail(ctx, code); err != nil {
			slog.Error("failed to fetch ETF detail", "code", code, "error", err)
			failed++
		} else {
			success++
		}

		time.Sleep(300 * time.Millisecond)
		if (i+1)%20 == 0 {
			time.Sleep(2 * time.Second)
		}
	}

	slog.Info("fetched ETF details batch", "success", success, "failed", failed, "total", len(codes))
	return nil
}

var etfIndexCodeMap = map[string]string{
	"沪深300指数":     "000300",
	"上证50指数":      "000016",
	"中证500指数":     "000905",
	"创业板指":        "399006",
	"科创50指数":      "000688",
	"上证180指数":     "000010",
	"沪深300价值指数":   "000919",
	"沪深300成长指数":   "000920",
	"中证100指数":     "000903",
	"中证200指数":     "000904",
	"中证700指数":     "000907",
	"中证800指数":     "000906",
	"中证1000指数":    "000852",
	"上证A股指数":      "000002",
	"上证B股指数":      "000003",
	"深证成指":        "399001",
	"深证综指":        "399106",
	"中小板指":        "399005",
	"上证红利指数":      "000015",
	"上证50AH优选指数":  "000150",
	"沪深300金融地产指数": "000914",
	"沪深300医药卫生指数": "000913",
	"沪深300消费指数":   "000912",
	"沪深300能源指数":   "000918",
	"沪深300原材料指数":  "000916",
	"沪深300工业指数":   "000915",
	"沪深300信息技术指数": "000917",
	"中证消费指数":      "000932",
	"中证医药指数":      "000933",
	"中证金融指数":      "000934",
	"中证环保产业指数":    "000827",
	"中证新能源指数":     "000941",
	"中证新能源汽车指数":   "399976",
	"中证军工指数":      "399967",
	"中证传媒指数":      "399971",
	"中证互联网指数":     "399974",
	"中证养老产业指数":    "000964",
	"中证健康产业指数":    "000978",
	"中证高端制造指数":    "000825",
	"中证一带一路指数":    "399991",
	"中证TMT指数":     "000998",
	"中证计算机指数":     "930651",
	"中证电子指数":      "930652",
	"中证通信指数":      "930653",
	"中证半导体指数":     "H30184",
	"中证芯片产业指数":    "990001",
	"中证白酒指数":      "931106",
	"中证食品饮料指数":    "000807",
	"中证银行指数":      "399986",
	"中证证券指数":      "H30034",
	"中证保险指数":      "H30036",
	"中证煤炭指数":      "H30082",
	"中证钢铁指数":      "H30083",
	"中证有色金属指数":    "H30081",
	"中证建材指数":      "H30084",
	"中证建筑指数":      "H30085",
	"中证电力指数":      "H30086",
	"中证交通运输指数":    "H30087",
	"中证仓储物流指数":    "930717",
	"中证快递主题指数":    "930713",
	"中证旅游主题指数":    "930633",
	"中证医疗指数":      "930725",
	"中证创新药指数":     "931152",
	"中证光伏产业指数":    "931151",
	"中证风电产业指数":    "931626",
	"中证储能指数":      "931779",
	"中证电池指数":      "931719",
	"中证智能汽车指数":    "931008",
	"中证工程机械指数":    "930919",
	"中证工业机械指数":    "930924",
	"中证机器人指数":     "930947",
	"中证人工智能指数":    "931071",
	"中证动漫游戏指数":    "930901",
	"中证云计算指数":     "931246",
	"中证大数据指数":     "930679",
	"中证物联网指数":     "930738",
	"中证区块链指数":     "930997",
	"中证5G通信指数":    "930899",
	"中证数据中心指数":    "931312",
	"中证半导体材料设备指数": "931750",
	"中证消费电子指数":    "931167",
	"中证新能源材料指数":   "931851",
	"中证电池材料指数":    "931718",
	"中证稀土产业指数":    "H30188",
	"中证稀有金属指数":    "H30189",
	"中证港股通创新药指数":  "931225",
	"中证港股通消费指数":   "931223",
	"中证港股通科技指数":   "931224",
	"中证港股通金融指数":   "931226",
	"中证港股通医药卫生指数": "931227",
	"中证香港100指数":   "H11001",
	"恒生指数":        "HSI",
	"恒生科技指数":      "HSTECH",
	"恒生中国企业指数":    "HSCEI",
	"纳斯达克综合指数":    "IXIC",
	"标普500指数":     "SPX",
	"道琼斯工业平均指数":   "DJI",
	"日经225指数":     "N225",
	"德国DAX指数":     "DAX",
	"法国CAC40指数":   "CAC",
	"富时100指数":     "FTSE",
	"韩国KOSPI指数":   "KOSPI",
	"台湾加权指数":      "TWII",
	"中证黄金产业指数":    "930732",
	"上海金交所黄金现货指数": "AU9999",
	"COMEX黄金指数":   "GC",
	"COMEX白银指数":   "SI",
	"WTI原油指数":     "CL",
	"布伦特原油指数":     "BRN",
	"中证铁矿石指数":     "930792",
	"中证螺纹钢指数":     "930795",
	"中证煤炭价格指数":    "930796",
	"中证原油指数":      "930906",
	"中证天然气指数":     "930907",
	"中证有色金属价格指数":  "930794",
	"中证债券综合指数":    "H11001",
	"中证金融债指数":     "H11002",
	"中证企业债指数":     "H11003",
	"中证短融指数":      "H11004",
	"中证中票指数":      "H11005",
	"中证同业存单AAA指数": "930802",
	"中证银行间AAA指数":  "930801",
	"中证高股息指数":     "930805",
	"中证红利低波指数":    "930806",
	"中证沪深300红利指数": "000922",
	"中证500低波指数":   "930807",
	"中证1000低波指数":  "930808",
	"中证质量指数":      "930809",
	"中证动量指数":      "930810",
	"中证波动率指数":     "930811",
	"中证夏普比率指数":    "930812",
	"中证最大回撤指数":    "930813",
	"中证CRO指数":     "931463",
	"中证创新医疗器械指数":  "931899",
	"中证体外诊断指数":    "931909",
	"中证医美指数":      "931665",
	"中证眼科医疗指数":    "931663",
	"中证牙科医疗指数":    "931664",
	"中证康复医疗指数":    "931666",
	"中证互联网金融指数":   "930698",
	"中证金融科技指数":    "930986",
	"中证跨境电商指数":    "931041",
	"中证网红经济指数":    "931042",
	"中证新零售指数":     "931043",
	"中证移动支付指数":    "931044",
	"中证跨境物流指数":    "931045",
	"中证工业互联网指数":   "930839",
	"中证智慧农业指数":    "931046",
	"中证绿色电力指数":    "931036",
	"中证清洁能源指数":    "931037",
	"中证低碳经济指数":    "931038",
	"中证碳中和指数":     "931755",
	"中证碳减排指数":     "931756",
	"中证林业碳汇指数":    "931757",
	"中证电力改革指数":    "930968",
	"中证油气改革指数":    "930969",
	"中证央企结构调整指数":  "000862",
	"中证民企发展指数":    "000958",
	"中证专精特新指数":    "931643",
	"中证北交所50指数":   "899050",
	"中证创新层指数":     "899051",
	"中证基础层指数":     "899052",
}

func (f *EastMoneyFetcher) UpdateIndexCodes() error {
	tx, err := f.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.Query("SELECT id, index_name FROM etfs WHERE index_name IS NOT NULL AND index_name != ''")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var indexName string
		if err := rows.Scan(&id, &indexName); err != nil {
			continue
		}

		indexCode, ok := etfIndexCodeMap[indexName]
		if !ok {
			continue
		}

		_, err = tx.Exec("UPDATE etfs SET index_code = ? WHERE id = ?", indexCode, id)
		if err != nil {
			slog.Error("failed to update index code", "id", id, "error", err)
		}
	}

	return tx.Commit()
}

func (f *EastMoneyFetcher) FetchNAV(ctx context.Context, code string, startDate, endDate string) error {
	url := fmt.Sprintf("https://api.fund.eastmoney.com/f10/lsjz?fundCode=%s&pageIndex=1&pageSize=50&startDate=%s&endDate=%s", code, startDate, endDate)

	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://fund.eastmoney.com/")

	resp, err := f.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch NAV: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read NAV response: %w", err)
	}

	var result struct {
		Data struct {
			LSJZList []struct {
				Fsrq string `json:"FSRQ"`
				Dwjz string `json:"DWJZ"`
			} `json:"LSJZList"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse NAV: %w", err)
	}

	var count int
	for _, item := range result.Data.LSJZList {
		nav, err := strconv.ParseFloat(item.Dwjz, 64)
		if err != nil || nav <= 0 {
			continue
		}

		_, err = f.db.Exec(`
			UPDATE prices SET nav = ?, updated_at = CURRENT_TIMESTAMP
			WHERE etf_code = ? AND trade_date = ?
		`, nav, code, item.Fsrq)
		if err != nil {
			slog.Error("failed to update NAV", "code", code, "date", item.Fsrq, "error", err)
			continue
		}
		count++
	}

	slog.Info("fetched NAV", "code", code, "count", count)
	return nil
}

func (f *EastMoneyFetcher) FetchAllNAV(ctx context.Context, incremental bool) error {
	var startDate string
	if incremental {
		var lastDate string
		err := f.db.QueryRow("SELECT MAX(trade_date) FROM prices WHERE nav IS NULL").Scan(&lastDate)
		if err != nil || lastDate == "" {
			err = f.db.QueryRow("SELECT MAX(trade_date) FROM prices").Scan(&lastDate)
			if err != nil || lastDate == "" {
				startDate = time.Now().AddDate(0, 0, -60).Format("2006-01-02")
			} else {
				startDate = lastDate
			}
		} else {
			startDate = lastDate
		}
	} else {
		startDate = time.Now().AddDate(0, 0, -60).Format("2006-01-02")
	}

	endDate := time.Now().Format("2006-01-02")

	rows, err := f.db.Query("SELECT code FROM etfs")
	if err != nil {
		return fmt.Errorf("get ETF codes: %w", err)
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			continue
		}
		codes = append(codes, code)
	}

	var success, failed int
	for i, code := range codes {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := f.FetchNAV(ctx, code, startDate, endDate); err != nil {
			slog.Error("failed to fetch NAV", "code", code, "error", err)
			failed++
		} else {
			success++
		}

		time.Sleep(200 * time.Millisecond)
		if (i+1)%20 == 0 {
			time.Sleep(1 * time.Second)
		}
	}

	slog.Info("fetched all NAV", "success", success, "failed", failed)
	return nil
}
