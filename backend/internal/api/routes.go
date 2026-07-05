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

func RegisterRoutes(r *chi.Mux, db *sql.DB) {
	r.Use(corsMiddleware)
	r.Get("/health", healthHandler)

	etfHandler := NewETFHandler(db)
	r.Get("/api/etfs", etfHandler.List)
	r.Get("/api/etfs/{code}", etfHandler.Get)
	r.Get("/api/etfs/index/{indexCode}", etfHandler.ByIndex)

	priceHandler := NewPriceHandler(db)
	r.Get("/api/prices/{code}", priceHandler.Get)
	r.Get("/api/prices/{code}/compare", priceHandler.Compare)

	fetchHandler := NewFetchHandler(db)
	r.Post("/api/fetch/etfs", fetchHandler.FetchETFs)
	r.Post("/api/fetch/prices", fetchHandler.FetchPrices)
	r.Post("/api/fetch/prices/{code}", fetchHandler.FetchPrices)
	r.Post("/api/fetch/index", fetchHandler.FetchIndex)
	r.Post("/api/fetch/index/{code}", fetchHandler.FetchIndex)
	r.Post("/api/fetch/details", fetchHandler.FetchETFDetails)
	r.Post("/api/fetch/details/{code}", fetchHandler.FetchETFDetails)
	r.Post("/api/fetch/nav", fetchHandler.FetchNAV)
	r.Post("/api/fetch/nav/{code}", fetchHandler.FetchNAV)
	r.Get("/api/fetch/meta", fetchHandler.GetFetchMeta)
	r.Get("/api/fetch/meta/{type}", fetchHandler.GetFetchMeta)
}
