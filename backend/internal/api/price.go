package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Price struct {
	ID        int     `json:"id"`
	ETFCode   string  `json:"etf_code"`
	TradeDate string  `json:"trade_date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
	Turnover  float64 `json:"turnover"`
	NAV       float64 `json:"nav"`
}

type PriceHandler struct {
	db *sql.DB
}

func NewPriceHandler(db *sql.DB) *PriceHandler {
	return &PriceHandler{db: db}
}

func (h *PriceHandler) Get(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	rows, err := h.db.Query("SELECT id, etf_code, trade_date, open, high, low, close, volume, turnover, COALESCE(nav,0) FROM prices WHERE etf_code = ? ORDER BY trade_date DESC LIMIT 100", code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var prices []Price
	for rows.Next() {
		var p Price
		if err := rows.Scan(&p.ID, &p.ETFCode, &p.TradeDate, &p.Open, &p.High, &p.Low, &p.Close, &p.Volume, &p.Turnover, &p.NAV); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		prices = append(prices, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prices)
}

func (h *PriceHandler) Compare(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	rows, err := h.db.Query(`
		SELECT p.etf_code, p.trade_date, p.close, i.close as index_close
		FROM prices p
		LEFT JOIN etfs e ON p.etf_code = e.code
		LEFT JOIN index_data i ON e.index_code = i.code AND p.trade_date = i.trade_date
		WHERE p.etf_code = ?
		ORDER BY p.trade_date DESC LIMIT 100
	`, code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type CompareItem struct {
		ETFCode    string  `json:"etf_code"`
		TradeDate  string  `json:"trade_date"`
		ETFClose   float64 `json:"etf_close"`
		IndexClose float64 `json:"index_close"`
	}

	var items []CompareItem
	for rows.Next() {
		var item CompareItem
		var idxClose sql.NullFloat64
		if err := rows.Scan(&item.ETFCode, &item.TradeDate, &item.ETFClose, &idxClose); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if idxClose.Valid {
			item.IndexClose = idxClose.Float64
		}
		items = append(items, item)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}