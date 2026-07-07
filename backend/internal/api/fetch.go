package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/wsyqn6/etf-analyzer/internal/fetcher"
	"github.com/wsyqn6/etf-analyzer/internal/store"
)

type FetchHandler struct {
	db     *sql.DB
	apiKey string
}

func NewFetchHandler(db *sql.DB, apiKey string) *FetchHandler {
	return &FetchHandler{db: db, apiKey: apiKey}
}

func (h *FetchHandler) FetchETFs(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("force") == "true"
	f := fetcher.NewTickFlowFetcher(h.db, h.apiKey)
	err := f.FetchETFList(r.Context(), force)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	store.UpdateFetchMeta(h.db, "etf_list", "success")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *FetchHandler) FetchQuotes(w http.ResponseWriter, r *http.Request) {
	f := fetcher.NewTickFlowFetcher(h.db, h.apiKey)
	if err := f.FetchQuotes(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	store.UpdateFetchMeta(h.db, "quotes", "success")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *FetchHandler) FetchKLines(w http.ResponseWriter, r *http.Request) {
	incrementalStr := r.URL.Query().Get("incremental")
	incremental := true
	if incrementalStr == "" {
		incremental = true
	} else {
		var err error
		incremental, err = strconv.ParseBool(incrementalStr)
		if err != nil {
			incremental = true
		}
	}

	f := fetcher.NewTickFlowFetcher(h.db, h.apiKey)
	count, err := f.FetchAllKLines(r.Context(), incremental)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	store.UpdateFetchMeta(h.db, "klines", "success")
	store.RefreshETFRefs(h.db)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"count":  count,
	})
}

func (h *FetchHandler) GetFetchMeta(w http.ResponseWriter, r *http.Request) {
	dataType := chi.URLParam(r, "type")
	if dataType == "" {
		rows, err := h.db.Query("SELECT data_type, last_fetched, record_count, status FROM fetch_meta")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var metaList []map[string]interface{}
		for rows.Next() {
			var dataType, lastFetched, status string
			var recordCount int
			if err := rows.Scan(&dataType, &lastFetched, &recordCount, &status); err != nil {
				continue
			}
			metaList = append(metaList, map[string]interface{}{
				"data_type":    dataType,
				"last_fetched": lastFetched,
				"record_count": recordCount,
				"status":       status,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metaList)
		return
	}

	lastFetched, recordCount, status := store.GetFetchMeta(h.db, dataType)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data_type":    dataType,
		"last_fetched": lastFetched,
		"record_count": recordCount,
		"status":       status,
	})
}
