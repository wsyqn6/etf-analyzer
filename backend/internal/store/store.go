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
		name TEXT NOT NULL,
		index_code TEXT,
		index_name TEXT,
		fee_ratio REAL,
		management_fee REAL,
		custody_fee REAL,
		scale REAL,
		listed_date TEXT,
		issuer TEXT,
		asset_type TEXT,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS prices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		etf_code TEXT NOT NULL,
		trade_date TEXT NOT NULL,
		open REAL,
		high REAL,
		low REAL,
		close REAL,
		volume INTEGER,
		turnover REAL,
		nav REAL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(etf_code, trade_date)
	);

	CREATE TABLE IF NOT EXISTS index_data (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL,
		name TEXT,
		trade_date TEXT NOT NULL,
		open REAL,
		high REAL,
		low REAL,
		close REAL,
		return_rate REAL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(code, trade_date)
	);

	CREATE TABLE IF NOT EXISTS fetch_meta (
		data_type TEXT PRIMARY KEY,
		last_fetched TEXT,
		record_count INTEGER,
		status TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_etfs_code ON etfs(code);
	CREATE INDEX IF NOT EXISTS idx_prices_etf_date ON prices(etf_code, trade_date);
	CREATE INDEX IF NOT EXISTS idx_index_code_date ON index_data(code, trade_date);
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

func GetAllIndexCodes(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT DISTINCT index_code FROM etfs WHERE index_code IS NOT NULL AND index_code != '' ORDER BY index_code")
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

func UpdateFetchMeta(db *sql.DB, dataType, status string) {
	_, err := db.Exec(`
		INSERT OR REPLACE INTO fetch_meta (data_type, last_fetched, status)
		VALUES (?, CURRENT_TIMESTAMP, ?)
	`, dataType, status)
	if err != nil {
		slog.Error("failed to update fetch_meta", "type", dataType, "error", err)
	}
}

func UpdateFetchMetaWithCount(db *sql.DB, dataType, status string, count int) {
	_, err := db.Exec(`
		INSERT OR REPLACE INTO fetch_meta (data_type, last_fetched, record_count, status)
		VALUES (?, CURRENT_TIMESTAMP, ?, ?)
	`, dataType, count, status)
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

func GetIncrementalDays(db *sql.DB, tableName, dateColumn string, defaultDays int) int {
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
