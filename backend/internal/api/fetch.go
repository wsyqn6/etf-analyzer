package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/wsyqn6/etf-analyzer/internal/fetcher"
)

type FetchHandler struct {
	db *sql.DB
}

func NewFetchHandler(db *sql.DB) *FetchHandler {
	return &FetchHandler{db: db}
}

func (h *FetchHandler) FetchETFs(w http.ResponseWriter, r *http.Request) {
	f := fetcher.NewEastMoneyFetcher(h.db)
	err := f.FetchETFList()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "ETF data fetched"})
}
