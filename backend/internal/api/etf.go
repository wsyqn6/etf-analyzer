package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ETF struct {
	ID             int     `json:"id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	IndexCode      string  `json:"index_code"`
	IndexName      string  `json:"index_name"`
	FeeRatio       float64 `json:"fee_ratio"`
	ManagementFee  float64 `json:"management_fee"`
	CustodyFee     float64 `json:"custody_fee"`
	CreationAmount float64 `json:"creation_amount"`
	ListedDate     string  `json:"listed_date"`
	Issuer         string  `json:"issuer"`
	AssetType      string  `json:"asset_type"`
	LatestPrice    float64 `json:"latest_price"`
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
		SELECT e.id, e.code, e.name, COALESCE(e.index_code,''), COALESCE(e.index_name,''), 
		       COALESCE(e.fee_ratio,0), COALESCE(e.management_fee,0), COALESCE(e.custody_fee,0), 
		       COALESCE(e.creation_amount,0), COALESCE(e.listed_date,''), COALESCE(e.issuer,''), 
		       COALESCE(e.asset_type,''), COALESCE(p.close,0)
		FROM etfs e` + latestPriceSubquery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.IndexCode, &e.IndexName, &e.FeeRatio, &e.ManagementFee, &e.CustodyFee, &e.CreationAmount, &e.ListedDate, &e.Issuer, &e.AssetType, &e.LatestPrice); err != nil {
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
		SELECT e.id, e.code, e.name, COALESCE(e.index_code,''), COALESCE(e.index_name,''), 
		       COALESCE(e.fee_ratio,0), COALESCE(e.management_fee,0), COALESCE(e.custody_fee,0), 
		       COALESCE(e.creation_amount,0), COALESCE(e.listed_date,''), COALESCE(e.issuer,''), 
		       COALESCE(e.asset_type,''), COALESCE(p.close,0)
		FROM etfs e`+latestPriceSubquery+`
		WHERE e.code = ?
	`, code).
		Scan(&e.ID, &e.Code, &e.Name, &e.IndexCode, &e.IndexName, &e.FeeRatio, &e.ManagementFee, &e.CustodyFee, &e.CreationAmount, &e.ListedDate, &e.Issuer, &e.AssetType, &e.LatestPrice)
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

func (h *ETFHandler) ByIndex(w http.ResponseWriter, r *http.Request) {
	indexCode := chi.URLParam(r, "indexCode")
	rows, err := h.db.Query(`
		SELECT e.id, e.code, e.name, COALESCE(e.index_code,''), COALESCE(e.index_name,''), 
		       COALESCE(e.fee_ratio,0), COALESCE(e.management_fee,0), COALESCE(e.custody_fee,0), 
		       COALESCE(e.creation_amount,0), COALESCE(e.listed_date,''), COALESCE(e.issuer,''), 
		       COALESCE(e.asset_type,''), COALESCE(p.close,0)
		FROM etfs e`+latestPriceSubquery+`
		WHERE e.index_code = ?
	`, indexCode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.IndexCode, &e.IndexName, &e.FeeRatio, &e.ManagementFee, &e.CustodyFee, &e.CreationAmount, &e.ListedDate, &e.Issuer, &e.AssetType, &e.LatestPrice); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		etfs = append(etfs, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(etfs)
}
