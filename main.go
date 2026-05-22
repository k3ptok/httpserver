package main

import (
	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
	"github.com/k3ptok/httpserver/internal/database"
	"net/http"
	"sync/atomic"
	"database/sql"
	"os"
	"log"
)

type apiConfig struct {
		fileserverHits 		atomic.Int32
		db					*database.Queries
		platform 			string
		secret				string
		polka			string
	}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("DB failed to open: %s", err)
	}
	platformCheck := os.Getenv("PLATFORM")

	secretString := os.Getenv("SECRET")

	pKey := os.Getenv("POLKA_KEY")

	// Generate Database for program//
	dbQueries := database.New(db)

	mux := http.NewServeMux()

	server := &http.Server {
		Addr:			":8080",
		Handler:		mux,
	}

	cfg := &apiConfig{
		fileserverHits: atomic.Int32{},
		db: 			dbQueries,
		platform:		platformCheck,
		secret:			secretString,
		polka:			pKey,
	}

	dir := http.Dir(".")

	fileHandler := http.FileServer(dir)

	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", fileHandler)))

	// define and register endpoint without a handler function//
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	// register handler function to mux//
	mux.HandleFunc("GET /admin/metrics", cfg.hitsCounter)
	mux.HandleFunc("POST /admin/reset", cfg.resetEverything)
	mux.HandleFunc("POST /api/chirps", cfg.chirpsCreate)
	mux.HandleFunc("POST /api/users", cfg.createUser)
	mux.HandleFunc("GET /api/chirps", cfg.chirpsAll)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.chirpGet)
	mux.HandleFunc("POST /api/login", cfg.userLogin)
	mux.HandleFunc("POST /api/refresh", cfg.refreshTokenLookup)
	mux.HandleFunc("POST /api/revoke", cfg.revokeRefreshToken)
	mux.HandleFunc("PUT /api/users", cfg.updateUserCredentials)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.chirpDelete)
	mux.HandleFunc("POST /api/polka/webhooks", cfg.userUpgradeToChirpyRed)


	server.ListenAndServe()
}