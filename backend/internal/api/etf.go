package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ETF struct {
	ID            int     `json:"id"`
	Code          string  `json:"code"`
	Symbol        string  `json:"symbol"`
	Name          string  `json:"name"`
	NameEn        string  `json:"name_en"`
	AssetType     string  `json:"asset_type"`
	Exchange      string  `json:"exchange"`
	Region        string  `json:"region"`
	Type          string  `json:"type"`
	ListingDate   string  `json:"listing_date"`
	TotalShares   float64 `json:"total_shares"`
	FloatShares   float64 `json:"float_shares"`
	TickSize      float64 `json:"tick_size"`
	LatestPrice   float64 `json:"latest_price"`
	ChangePct     float64 `json:"change_pct"`
	WtdChg        float64 `json:"wtd_chg"`
	MtdChg        float64 `json:"mtd_chg"`
	YtdChg        float64 `json:"ytd_chg"`
	InceptionChg  float64 `json:"inception_chg"`
	Amplitude     float64 `json:"amplitude"`
	Volume        int64   `json:"volume"`
	Amount        float64 `json:"amount"`
	Turnover      float64 `json:"turnover"`
	High52w       float64 `json:"high_52w"`
	Low52w        float64 `json:"low_52w"`
	Ma5           float64 `json:"ma5"`
	Ma20          float64 `json:"ma20"`
	Ma60          float64 `json:"ma60"`
}

type ETFHandler struct {
	db *sql.DB
}

func NewETFHandler(db *sql.DB) *ETFHandler {
	return &ETFHandler{db: db}
}

const etfListQuery = `
	SELECT e.id, e.code, COALESCE(e.symbol,''), e.name, COALESCE(e.name_en,''),
	       COALESCE(e.asset_type,''), COALESCE(e.exchange,''), COALESCE(e.region,''),
	       COALESCE(e.type,''), COALESCE(e.listing_date,''), COALESCE(e.total_shares,0),
	       COALESCE(e.float_shares,0), COALESCE(e.tick_size,0),
	       COALESCE(q.last_price,0), COALESCE(q.change_pct,0),
	       CASE WHEN r.week_start_close > 0 THEN (q.last_price - r.week_start_close) / r.week_start_close ELSE 0 END,
	       CASE WHEN r.month_start_close > 0 THEN (q.last_price - r.month_start_close) / r.month_start_close ELSE 0 END,
	       CASE WHEN r.year_start_close > 0 THEN (q.last_price - r.year_start_close) / r.year_start_close ELSE 0 END,
	       CASE WHEN r.inception_close > 0 THEN (q.last_price - r.inception_close) / r.inception_close ELSE 0 END,
	       COALESCE(q.amplitude,0), COALESCE(q.volume,0), COALESCE(q.amount,0), COALESCE(q.turnover,0),
	       COALESCE(r.high_52w,0), COALESCE(r.low_52w,0),
	       COALESCE(r.ma5,0), COALESCE(r.ma20,0), COALESCE(r.ma60,0)
	FROM etfs e
	LEFT JOIN quotes q ON e.code = q.etf_code
	LEFT JOIN etf_refs r ON e.code = r.etf_code
`

func scanETF(rows interface{ Scan(...any) error }, e *ETF) error {
	return rows.Scan(&e.ID, &e.Code, &e.Symbol, &e.Name, &e.NameEn,
		&e.AssetType, &e.Exchange, &e.Region, &e.Type, &e.ListingDate,
		&e.TotalShares, &e.FloatShares, &e.TickSize,
		&e.LatestPrice, &e.ChangePct,
		&e.WtdChg, &e.MtdChg, &e.YtdChg, &e.InceptionChg,
		&e.Amplitude, &e.Volume, &e.Amount, &e.Turnover,
		&e.High52w, &e.Low52w, &e.Ma5, &e.Ma20, &e.Ma60)
}

func (h *ETFHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(etfListQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := scanETF(rows, &e); err != nil {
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
	err := h.db.QueryRow(etfListQuery+` WHERE e.code = ?`, code).
		Scan(&e.ID, &e.Code, &e.Symbol, &e.Name, &e.NameEn,
			&e.AssetType, &e.Exchange, &e.Region, &e.Type, &e.ListingDate,
			&e.TotalShares, &e.FloatShares, &e.TickSize,
			&e.LatestPrice, &e.ChangePct,
			&e.WtdChg, &e.MtdChg, &e.YtdChg, &e.InceptionChg,
			&e.Amplitude, &e.Volume, &e.Amount, &e.Turnover,
			&e.High52w, &e.Low52w, &e.Ma5, &e.Ma20, &e.Ma60)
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
