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
}

type ETFHandler struct {
	db *sql.DB
}

func NewETFHandler(db *sql.DB) *ETFHandler {
	return &ETFHandler{db: db}
}

func (h *ETFHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query("SELECT id, code, name, COALESCE(index_code,''), COALESCE(index_name,''), COALESCE(fee_ratio,0), COALESCE(management_fee,0), COALESCE(custody_fee,0), COALESCE(creation_amount,0), COALESCE(listed_date,''), COALESCE(issuer,''), COALESCE(asset_type,'') FROM etfs")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.IndexCode, &e.IndexName, &e.FeeRatio, &e.ManagementFee, &e.CustodyFee, &e.CreationAmount, &e.ListedDate, &e.Issuer, &e.AssetType); err != nil {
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
	err := h.db.QueryRow("SELECT id, code, name, COALESCE(index_code,''), COALESCE(index_name,''), COALESCE(fee_ratio,0), COALESCE(management_fee,0), COALESCE(custody_fee,0), COALESCE(creation_amount,0), COALESCE(listed_date,''), COALESCE(issuer,''), COALESCE(asset_type,'') FROM etfs WHERE code = ?", code).
		Scan(&e.ID, &e.Code, &e.Name, &e.IndexCode, &e.IndexName, &e.FeeRatio, &e.ManagementFee, &e.CustodyFee, &e.CreationAmount, &e.ListedDate, &e.Issuer, &e.AssetType)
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
	rows, err := h.db.Query("SELECT id, code, name, COALESCE(index_code,''), COALESCE(index_name,''), COALESCE(fee_ratio,0), COALESCE(management_fee,0), COALESCE(custody_fee,0), COALESCE(creation_amount,0), COALESCE(listed_date,''), COALESCE(issuer,''), COALESCE(asset_type,'') FROM etfs WHERE index_code = ?", indexCode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var etfs []ETF
	for rows.Next() {
		var e ETF
		if err := rows.Scan(&e.ID, &e.Code, &e.Name, &e.IndexCode, &e.IndexName, &e.FeeRatio, &e.ManagementFee, &e.CustodyFee, &e.CreationAmount, &e.ListedDate, &e.Issuer, &e.AssetType); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		etfs = append(etfs, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(etfs)
}