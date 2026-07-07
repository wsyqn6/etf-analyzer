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
	Symbol      string  `json:"symbol"`
	Name        string  `json:"name"`
	NameEn      string  `json:"name_en"`
	AssetType   string  `json:"asset_type"`
	Exchange    string  `json:"exchange"`
	Region      string  `json:"region"`
	Type        string  `json:"type"`
	ListingDate string  `json:"listing_date"`
	TotalShares float64 `json:"total_shares"`
	FloatShares float64 `json:"float_shares"`
	TickSize    float64 `json:"tick_size"`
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
		SELECT e.id, e.code, COALESCE(e.symbol,''), e.name, COALESCE(e.name_en,''),
		       COALESCE(e.asset_type,''), COALESCE(e.exchange,''), COALESCE(e.region,''),
		       COALESCE(e.type,''), COALESCE(e.listing_date,''), COALESCE(e.total_shares,0),
		       COALESCE(e.float_shares,0), COALESCE(e.tick_size,0), COALESCE(p.close,0)
		FROM etfs e` + latestPriceSubquery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := rows.Scan(&e.ID, &e.Code, &e.Symbol, &e.Name, &e.NameEn, &e.AssetType, &e.Exchange, &e.Region, &e.Type, &e.ListingDate, &e.TotalShares, &e.FloatShares, &e.TickSize, &e.LatestPrice); err != nil {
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
		SELECT e.id, e.code, COALESCE(e.symbol,''), e.name, COALESCE(e.name_en,''),
		       COALESCE(e.asset_type,''), COALESCE(e.exchange,''), COALESCE(e.region,''),
		       COALESCE(e.type,''), COALESCE(e.listing_date,''), COALESCE(e.total_shares,0),
		       COALESCE(e.float_shares,0), COALESCE(e.tick_size,0), COALESCE(p.close,0)
		FROM etfs e`+latestPriceSubquery+`
		WHERE e.code = ?
	`, code).
		Scan(&e.ID, &e.Code, &e.Symbol, &e.Name, &e.NameEn, &e.AssetType, &e.Exchange, &e.Region, &e.Type, &e.ListingDate, &e.TotalShares, &e.FloatShares, &e.TickSize, &e.LatestPrice)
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


