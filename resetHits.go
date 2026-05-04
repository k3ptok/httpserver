package main

import (
	"net/http"
)

func (cfg *apiConfig) resetEverything(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, 403, "Forbidden Action: Invalid User")
		return
	}
	err := cfg.db.Reset(r.Context())
	if err != nil {
		respondWithError(w, 500, "Failed to reset server data")
	}
	cfg.fileserverHits.Store(0)
}