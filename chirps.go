package main

import (
	"net/http"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/k3ptok/httpserver/internal/database"
	"github.com/k3ptok/httpserver/internal/auth"
	"time"
	"sort"
)

func (cfg *apiConfig) chirpsCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
        Body string `json:"body"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Unauthorized")
		return
	}
	
	authorizedID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, 401, "Unauthorized")
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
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
    UserID: authorizedID,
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
//Retrieve all chirps in the database//
func (cfg *apiConfig) chirpsAll(w http.ResponseWriter, r *http.Request) {
	type Chirp struct {
    	ID        uuid.UUID `json:"id"`
    	CreatedAt time.Time `json:"created_at"`
    	UpdatedAt time.Time `json:"updated_at"`
    	Body      string    `json:"body"`
    	UserID    uuid.UUID `json:"user_id"`
	}

	s := r.URL.Query().Get("author_id")
	if s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			respondWithError(w, 400, "failed to parse ID")
			return
		}
		chirps, err := cfg.db.GetAllChirpsByID(r.Context(), id)
		if err != nil {
			respondWithError(w, 500, "failed to retrieve chirps")
			return
		}

		var chirpSlice []Chirp

		for _,i := range chirps {
			chirpSlice = append(chirpSlice, Chirp{
			ID:			i.ID,
			CreatedAt:	i.CreatedAt,
			UpdatedAt:	i.UpdatedAt,
			Body:		i.Body,
			UserID:		i.UserID,
		})
		}
		respondWithJSON(w, 200, chirpSlice)
		return
	}

	chirps, err := cfg.db.AllChirps(r.Context())
		if err != nil {
			respondWithError(w, 500, "failed to retrieve chirps")
			return
		}

	blagh := r.URL.Query().Get("sort")
	if blagh == "asc" || blagh == "" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
		})
	}
	if blagh == "desc" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	}

		var chirpSlice []Chirp

		for _, i := range chirps {
			chirpSlice = append(chirpSlice, Chirp{
				ID:			i.ID,
				CreatedAt:	i.CreatedAt,
				UpdatedAt:	i.UpdatedAt,
				Body:		i.Body,
				UserID:		i.UserID,
			})
		}


		respondWithJSON(w, 200, chirpSlice)
		return
	}






//get one chirp by id//
func (cfg *apiConfig) chirpGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("chirpID")

	chirpID, err := uuid.Parse(id)
	if err != nil {
		respondWithError(w, 400, "failed to parse id string in chirpGet")
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 404, "chirp does not exist")
		return
	}

	type Chirp struct {
    	ID        uuid.UUID `json:"id"`
    	CreatedAt time.Time `json:"created_at"`
    	UpdatedAt time.Time `json:"updated_at"`
    	Body      string    `json:"body"`
    	UserID    uuid.UUID `json:"user_id"`
	}

	respondWithJSON(w, 200, Chirp{
		ID:			chirp.ID,
		CreatedAt:	chirp.CreatedAt,
		UpdatedAt:	chirp.UpdatedAt,
		Body:		chirp.Body,
		UserID:		chirp.UserID,
	})
}

func (cfg *apiConfig) chirpDelete(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "token is malformed or missing")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, 401, "Unauthorized")
		return
	}

	id := r.PathValue("chirpID")

	chirpID, err := uuid.Parse(id)
	if err != nil {
		respondWithError(w, 400, "failed to parse chirp ID")
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 404, "chirp does not exist")
		return
	}

	if chirp.UserID != userID {
		respondWithError(w, 403, "Unathorized")
		return
	}
	err = cfg.db.DeleteChirp(r.Context(), chirp.ID)
	if err != nil {
		respondWithError(w, 404, "Chirp does not exist")
		return
	}
	
	w.WriteHeader(204)

}