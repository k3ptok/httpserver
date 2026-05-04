package main

import (
	"net/http"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/k3ptok/httpserver/internal/database"
	"time"
)

func (cfg *apiConfig) chirpsCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
        Body string `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "failed to decode request")
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	cleaned := badWordFilter(params.Body)

	type Chirp struct {
    ID        uuid.UUID `json:"id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    Body      string    `json:"body"`
    UserID    uuid.UUID `json:"user_id"`
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
    Body:   cleaned,
    UserID: params.UserID,
	})
	if err != nil {
		respondWithError(w, 500, "failed to log chirp into the database")
		return
	}
	respondWithJSON(w, 201, Chirp{
		ID:			chirp.ID,
		CreatedAt:	chirp.CreatedAt,
		UpdatedAt:	chirp.UpdatedAt,
		Body:		chirp.Body,
		UserID:		chirp.UserID,
	})
	
}