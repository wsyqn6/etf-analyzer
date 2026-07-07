package api

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func RegisterRoutes(r *chi.Mux, db *sql.DB, apiKey string) {
	r.Use(corsMiddleware)
	r.Get("/health", healthHandler)

	etfHandler := NewETFHandler(db)
	r.Get("/api/etfs", etfHandler.List)
	r.Get("/api/etfs/{code}", etfHandler.Get)

	klineHandler := NewKLineHandler(db)
	r.Get("/api/klines/{code}", klineHandler.Get)

	fetchHandler := NewFetchHandler(db, apiKey)
	r.Post("/api/fetch/etfs", fetchHandler.FetchETFs)
	r.Post("/api/fetch/quotes", fetchHandler.FetchQuotes)
	r.Post("/api/fetch/klines", fetchHandler.FetchKLines)
	r.Get("/api/fetch/meta", fetchHandler.GetFetchMeta)
	r.Get("/api/fetch/meta/{type}", fetchHandler.GetFetchMeta)
}
