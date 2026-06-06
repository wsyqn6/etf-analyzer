package api

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wsyqn6/etf-analyzer/internal/fetcher"
	"github.com/wsyqn6/etf-analyzer/internal/store"
)

type FetchHandler struct {
	db *sql.DB
}

func NewFetchHandler(db *sql.DB) *FetchHandler {
	return &FetchHandler{db: db}
}

func (h *FetchHandler) FetchETFs(w http.ResponseWriter, r *http.Request) {
	f := fetcher.NewTencentFetcher(h.db)
	err := f.FetchETFList()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	store.UpdateFetchMeta(h.db, "etf_list", "success")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *FetchHandler) FetchPrices(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	f := fetcher.NewTencentFetcher(h.db)

	if code != "" {
		err := f.FetchKLine(code, 365)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store.UpdateFetchMeta(h.db, "price_"+code, "success")
	} else {
		etfs, err := store.GetAllETFCodes(h.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, etf := range etfs {
			if err := f.FetchKLine(etf, 365); err != nil {
				slog.Error("failed to fetch K-line", "code", etf, "error", err)
				continue
			}
		}
		store.UpdateFetchMeta(h.db, "prices", "success")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *FetchHandler) FetchIndex(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	f := fetcher.NewTencentFetcher(h.db)

	if code != "" {
		err := f.FetchIndexKLine(code, 365)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store.UpdateFetchMeta(h.db, "index_"+code, "success")
	} else {
		indexes, err := store.GetAllIndexCodes(h.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, idx := range indexes {
			if err := f.FetchIndexKLine(idx, 365); err != nil {
				slog.Error("failed to fetch index K-line", "code", idx, "error", err)
				continue
			}
		}
		store.UpdateFetchMeta(h.db, "indexes", "success")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}


