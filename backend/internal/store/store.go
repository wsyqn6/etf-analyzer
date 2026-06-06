package store

import (
	"database/sql"
	"log/slog"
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
		creation_amount REAL,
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
		UNIQUE(etf_code, trade_date)
	);

	CREATE TABLE IF NOT EXISTS index_data (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL,
		name TEXT NOT NULL,
		trade_date TEXT NOT NULL,
		close REAL,
		return_rate REAL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(code, trade_date)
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
