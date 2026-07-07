package store

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

func InitDB(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS etfs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT UNIQUE NOT NULL,
		symbol TEXT,
		name TEXT NOT NULL,
		name_en TEXT,
		asset_type TEXT,
		exchange TEXT,
		region TEXT,
		type TEXT,
		listing_date TEXT,
		total_shares REAL,
		float_shares REAL,
		tick_size REAL,
		limit_up REAL,
		limit_down REAL,
		tracking_index TEXT,
		management_fee REAL,
		custodian_fee REAL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS quotes (
		etf_code    TEXT PRIMARY KEY,
		trade_date  TEXT,
		last_price  REAL,
		prev_close  REAL,
		open        REAL,
		high        REAL,
		low         REAL,
		change_pct  REAL,
		change_amt  REAL,
		amplitude   REAL,
		volume      INTEGER,
		amount      REAL,
		turnover    REAL,
		ts          INTEGER,
		updated_at  TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS klines (
		etf_code   TEXT NOT NULL,
		trade_date TEXT NOT NULL,
		open       REAL,
		high       REAL,
		low        REAL,
		close      REAL,
		volume     INTEGER,
		amount     REAL,
		UNIQUE(etf_code, trade_date)
	);

	CREATE TABLE IF NOT EXISTS etf_refs (
		etf_code         TEXT PRIMARY KEY,
		week_start_close REAL,
		month_start_close REAL,
		year_start_close REAL,
		inception_close  REAL,
		high_52w         REAL,
		low_52w          REAL,
		ma5              REAL,
		ma20             REAL,
		ma60             REAL,
		updated_at       TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS fetch_meta (
		data_type TEXT PRIMARY KEY,
		last_fetched TEXT,
		record_count INTEGER,
		status TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_etfs_code ON etfs(code);
	CREATE INDEX IF NOT EXISTS idx_klines_etf_date ON klines(etf_code, trade_date);
	`

	_, err := db.Exec(schema)
	if err != nil {
		slog.Error("failed to create tables", "error", err)
		return err
	}

	slog.Info("db initialized")
	return nil
}

func GetAllETFCodes(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT code FROM etfs ORDER BY code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

func GetAllETFSymbols(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT symbol FROM etfs WHERE symbol IS NOT NULL AND symbol != '' ORDER BY code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		symbols = append(symbols, s)
	}
	return symbols, rows.Err()
}

func UpsertETFFundData(db *sql.DB, code, trackingIndex string, managementFee, custodianFee float64) error {
	_, err := db.Exec(`
		UPDATE etfs SET tracking_index = ?, management_fee = ?, custodian_fee = ?, updated_at = CURRENT_TIMESTAMP
		WHERE code = ?
	`, trackingIndex, managementFee, custodianFee, code)
	if err != nil {
		slog.Error("failed to upsert etf fund data", "code", code, "error", err)
	}
	return err
}

func UpdateFetchMeta(db *sql.DB, dataType, status string) {
	_, err := db.Exec(`
		INSERT OR REPLACE INTO fetch_meta (data_type, last_fetched, status)
		VALUES (?, CURRENT_TIMESTAMP, ?)
	`, dataType, status)
	if err != nil {
		slog.Error("failed to update fetch_meta", "type", dataType, "error", err)
	}
}

func GetFetchMeta(db *sql.DB, dataType string) (string, int, string) {
	var lastFetched string
	var recordCount int
	var status string
	err := db.QueryRow("SELECT last_fetched, record_count, status FROM fetch_meta WHERE data_type = ?", dataType).
		Scan(&lastFetched, &recordCount, &status)
	if err != nil {
		return "", 0, ""
	}
	return lastFetched, recordCount, status
}

func GetLastKlineDate(db *sql.DB, etfCode string) string {
	var d string
	err := db.QueryRow("SELECT MAX(trade_date) FROM klines WHERE etf_code = ?", etfCode).Scan(&d)
	if err != nil {
		return ""
	}
	return d
}

func RefreshETFRefs(db *sql.DB) {
	slog.Info("refreshing ETF reference prices")
	rows, err := db.Query("SELECT code, listing_date FROM etfs")
	if err != nil {
		slog.Error("failed to query etfs for refs", "error", err)
		return
	}
	defer rows.Close()

	now := time.Now()
	weekStart := mondayOf(now)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())

	type ref struct {
		code        string
		listingDate string
	}
	var refs []ref
	for rows.Next() {
		var r ref
		if err := rows.Scan(&r.code, &r.listingDate); err != nil {
			continue
		}
		refs = append(refs, r)
	}

	refCloses := make(map[string]map[string]float64)
	getClose := func(code, dateStr string) float64 {
		if m, ok := refCloses[code]; ok {
			if v, ok2 := m[dateStr]; ok2 {
				return v
			}
		}
		return 0
	}

	for _, r := range refs {
		dates := []string{
			weekStart.Format("2006-01-02"),
			monthStart.Format("2006-01-02"),
			yearStart.Format("2006-01-02"),
		}
		if r.listingDate != "" {
			dates = append(dates, r.listingDate)
		}

		vals := make(map[string]float64)
		for _, d := range dates {
			var c float64
			db.QueryRow("SELECT close FROM klines WHERE etf_code = ? AND trade_date = ?", r.code, d).Scan(&c)
			if c > 0 {
				vals[d] = c
			}
		}
		if len(vals) > 0 {
			refCloses[r.code] = vals
		}
	}

	for _, r := range refs {
		weekClose := getClose(r.code, weekStart.Format("2006-01-02"))
		monthClose := getClose(r.code, monthStart.Format("2006-01-02"))
		yearClose := getClose(r.code, yearStart.Format("2006-01-02"))
		inceptionClose := 0.0
		if r.listingDate != "" {
			inceptionClose = getClose(r.code, r.listingDate)
		}

		var high52w, low52w float64
		db.QueryRow(`
			SELECT MAX(high), MIN(low) FROM klines 
			WHERE etf_code = ? AND trade_date >= date('now', '-1 year')
		`, r.code).Scan(&high52w, &low52w)

		var ma5, ma20, ma60 float64
		db.QueryRow(`
			SELECT AVG(close) FROM (SELECT close FROM klines WHERE etf_code = ? ORDER BY trade_date DESC LIMIT 5)
		`, r.code).Scan(&ma5)
		db.QueryRow(`
			SELECT AVG(close) FROM (SELECT close FROM klines WHERE etf_code = ? ORDER BY trade_date DESC LIMIT 20)
		`, r.code).Scan(&ma20)
		db.QueryRow(`
			SELECT AVG(close) FROM (SELECT close FROM klines WHERE etf_code = ? ORDER BY trade_date DESC LIMIT 60)
		`, r.code).Scan(&ma60)

		_, err := db.Exec(`
			INSERT OR REPLACE INTO etf_refs (etf_code, week_start_close, month_start_close, year_start_close,
				inception_close, high_52w, low_52w, ma5, ma20, ma60, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		`, r.code, weekClose, monthClose, yearClose, inceptionClose, high52w, low52w, ma5, ma20, ma60)
		if err != nil {
			slog.Error("failed to update etf_refs", "code", r.code, "error", err)
		}
	}
	slog.Info("ETF refs refreshed", "count", len(refs))
}

func mondayOf(t time.Time) time.Time {
	offset := int(time.Monday - t.Weekday())
	if offset > 0 {
		offset = -6
	}
	return time.Date(t.Year(), t.Month(), t.Day()+offset, 0, 0, 0, 0, t.Location())
}

func GetIncrementalDays(db *sql.DB, tableName, dateColumn string, defaultDays int) int {
	if tableName == "klines" {
		tableName = "klines"
	}
	var lastDate string
	err := db.QueryRow(fmt.Sprintf("SELECT MAX(%s) FROM %s", dateColumn, tableName)).Scan(&lastDate)
	if err != nil || lastDate == "" {
		return defaultDays
	}

	last, err := time.Parse("2006-01-02", lastDate)
	if err != nil {
		return defaultDays
	}

	now := time.Now()
	if now.Hour() < 15 {
		now = now.AddDate(0, 0, -1)
	}

	days := int(now.Sub(last).Hours() / 24)
	if days <= 0 {
		return 1
	}
	return days + 2
}
