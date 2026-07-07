package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ETF struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	AssetType   string  `json:"asset_type"`
	Exchange    string  `json:"exchange"`
	LatestPrice float64 `json:"latest_price"`
}

type ETFHandler struct {
	db *sql.DB
}

func NewETFHandler(db *sql.DB) *ETFHandler {
	return &ETFHandler{db: db}
}

const latestPriceSubquery = `
	LEFT JOIN (
		SELECT etf_code, close FROM prices 
		WHERE (etf_code, trade_date) IN (
			SELECT etf_code, MAX(trade_date) FROM prices GROUP BY etf_code
		)
	) p ON e.code = p.etf_code
`

func (h *ETFHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`
		SELECT e.id, e.code, e.name, COALESCE(e.asset_type,''), COALESCE(e.exchange,''), COALESCE(p.close,0)
		FROM etfs e` + latestPriceSubquery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.AssetType, &e.Exchange, &e.LatestPrice); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		etfs = append(etfs, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(etfs)
}

func (h *ETFHandler) Get(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	var e ETF
	err := h.db.QueryRow(`
		SELECT e.id, e.code, e.name, COALESCE(e.asset_type,''), COALESCE(e.exchange,''), COALESCE(p.close,0)
		FROM etfs e`+latestPriceSubquery+`
		WHERE e.code = ?
	`, code).
		Scan(&e.ID, &e.Code, &e.Name, &e.AssetType, &e.Exchange, &e.LatestPrice)
	if err == sql.ErrNoRows {
		http.Error(w, "ETF not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(e)
}


