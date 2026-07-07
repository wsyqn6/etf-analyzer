package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type KLine struct {
	ETFCode   string  `json:"etf_code"`
	TradeDate string  `json:"trade_date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
	Amount    float64 `json:"amount"`
}

type KLineHandler struct {
	db *sql.DB
}

func NewKLineHandler(db *sql.DB) *KLineHandler {
	return &KLineHandler{db: db}
}

func (h *KLineHandler) Get(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	limit := r.URL.Query().Get("limit")

	if limit == "" {
		limit = "120"
	}

	rows, err := h.db.Query(`
		SELECT etf_code, trade_date, open, high, low, close, volume, amount
		FROM klines WHERE etf_code = ? ORDER BY trade_date DESC LIMIT `+limit, code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var klines []KLine
	for rows.Next() {
		var k KLine
		if err := rows.Scan(&k.ETFCode, &k.TradeDate, &k.Open, &k.High, &k.Low, &k.Close, &k.Volume, &k.Amount); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		klines = append(klines, k)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(klines)
}
