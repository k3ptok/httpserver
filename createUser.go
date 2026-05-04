package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
	"net/http"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type newUser struct {
		Email	string `json:"email"`	
	}

	decoder := json.NewDecoder(r.Body)

	new := newUser{}
	err := decoder.Decode(&new)
	if err != nil {
		respondWithError(w, 500, "Failed to decode new create user request")
		return
	}

	type validEmailResp struct {
		ID			uuid.UUID		`json:"id"`
		CreatedAt	time.Time	`json:"created_at"`
		UpdatedAt	time.Time	`json:"updated_at"`
		Email		string		`json:"email"`
	}

	user, err := cfg.db.CreateUser(r.Context(), new.Email)
	if err != nil {
		respondWithError(w, 500, "Failed to add user to Database")
		return
	}

	respBody := validEmailResp{
		ID:			user.ID,
		CreatedAt:	user.CreatedAt,
		UpdatedAt:	user.UpdatedAt,
		Email:		user.Email,
	}
	respondWithJSON(w, 201, respBody)
}