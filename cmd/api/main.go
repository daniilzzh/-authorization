package main

import (
	"context"
	"encoding/json"
	"log"
	"myapp/internal/auth"
	"myapp/internal/config"
	"myapp/internal/middleware"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on real environment variables")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("App config invalid: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to create db pool: %v", err)
	}
	defer pool.Close()

	authRepo := auth.NewRepository(pool)
	authService := auth.NewService(authRepo, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	authHandler := auth.NewHandler(authService)

	router := mux.NewRouter()

	router.HandleFunc("/healthz", HealthHandler).Methods("GET")
	router.HandleFunc("/readyz", ReadyHandler(pool)).Methods("GET")

	apiRouter := router.PathPrefix("/api").Subrouter()
	authHandler.RegisterRoutes(apiRouter, middleware.Auth(authService))

	log.Fatal(http.ListenAndServe(":8080", router))
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
	}); err != nil {
		log.Printf("Health status is failed")
	}
}

func ReadyHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application/json")

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "database is unavailable",
			})
			log.Printf("Ready status is failed")
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ready",
		})
	}
}
