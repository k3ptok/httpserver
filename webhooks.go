package main

import (
	"net/http"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/k3ptok/httpserver/internal/auth"
)

func (cfg *apiConfig) userUpgradeToChirpyRed(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Event	string	`json:"event"`
		Data	struct	{
			UserID	uuid.UUID	`json:"user_id"`
		}
	}

	key, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, 401, "error retreiving api key")
		return
	}
	if key != cfg.polka {
		respondWithError(w, 401, "Unauthorized")
		return
	}


	decoder := json.NewDecoder(r.Body)
	webReq := req{}
	err = decoder.Decode(&webReq)
	if err != nil {
		respondWithError(w, 400, "failed to decode request")
		return
	}

	if webReq.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}
	rows, err := cfg.db.UpgradeUserToChirpyRed(r.Context(), webReq.Data.UserID)
	if err != nil {
    	// actual DB problem — connection, syntax, etc.
    	respondWithError(w, 500, "database error")
    	return
	}
	if rows == 0 {
    	// query ran fine, but no user matched that ID
    	respondWithError(w, 404, "user not found")
    	return
	}
	// success — fall through to 204
	w.WriteHeader(204)
}