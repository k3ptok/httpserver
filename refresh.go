package main

import (
	"github.com/k3ptok/httpserver/internal/auth"
	"time"
	"net/http"
)

func (cfg *apiConfig) refreshTokenLookup(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "failed to retrieve token on lookup")
		return
	}

	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, 401, "failed to find user with provided Refresh Token")
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, 500, "failed to mint new Access Token")
		return
	}

	type Resp struct {
		Token string `json:"token"`
	}

	respondWithJSON(w, 200, Resp{
		Token:	accessToken,
	})
}

func (cfg *apiConfig) revokeRefreshToken(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "failed to retrieve token on lookup")
		return
	}

	err = cfg.db.RevokeRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, 401, "failed to find user with provided Refresh Token")
		return
	}

	
	w.WriteHeader(204)
	
}