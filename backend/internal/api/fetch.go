package api

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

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
	force := r.URL.Query().Get("force") == "true"
	f := fetcher.NewTencentFetcher(h.db)
	err := f.FetchETFList(r.Context(), force)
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
	incremental := r.URL.Query().Get("incremental") == "true"
	f := fetcher.NewTencentFetcher(h.db)

	if code != "" {
		err := f.FetchKLine(r.Context(), code, 365, incremental)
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
			if err := f.FetchKLine(r.Context(), etf, 365, incremental); err != nil {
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
	incremental := r.URL.Query().Get("incremental") == "true"
	f := fetcher.NewTencentFetcher(h.db)

	if code != "" {
		err := f.FetchIndexKLine(r.Context(), code, 365, incremental)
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
			if err := f.FetchIndexKLine(r.Context(), idx, 365, incremental); err != nil {
				slog.Error("failed to fetch index K-line", "code", idx, "error", err)
				continue
			}
		}
		store.UpdateFetchMeta(h.db, "indexes", "success")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *FetchHandler) FetchETFDetails(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	force := r.URL.Query().Get("force") == "true"
	f := fetcher.NewEastMoneyFetcher(h.db)

	if code != "" {
		err := f.FetchETFDetail(r.Context(), code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store.UpdateFetchMeta(h.db, "detail_"+code, "success")
	} else {
		err := f.FetchAllETFDetails(r.Context(), force)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		f.UpdateIndexCodes()
		store.UpdateFetchMeta(h.db, "details", "success")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *FetchHandler) FetchNAV(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	incremental := r.URL.Query().Get("incremental") == "true"
	f := fetcher.NewEastMoneyFetcher(h.db)

	if code != "" {
		startDate := r.URL.Query().Get("startDate")
		endDate := r.URL.Query().Get("endDate")
		if startDate == "" {
			startDate = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
		}
		if endDate == "" {
			endDate = time.Now().Format("2006-01-02")
		}
		err := f.FetchNAV(r.Context(), code, startDate, endDate)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store.UpdateFetchMeta(h.db, "nav_"+code, "success")
	} else {
		err := f.FetchAllNAV(r.Context(), incremental)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store.UpdateFetchMeta(h.db, "nav", "success")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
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
