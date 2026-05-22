package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
	"net/http"
	"github.com/k3ptok/httpserver/internal/database"
	"github.com/k3ptok/httpserver/internal/auth"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type newUser struct {
		Password	string	`json:"password"`	
		Email		string 	`json:"email"`	
	}

	decoder := json.NewDecoder(r.Body)

	new := newUser{}
	err := decoder.Decode(&new)
	if err != nil {
		respondWithError(w, 500, "Failed to decode new create user request")
		return
	}

	hashed, err := auth.HashPassword(new.Password)
	if err != nil {
		respondWithError(w, 400, "failed to hash password on account creation")
		return
	}

	type validEmailResp struct {
		ID			uuid.UUID	`json:"id"`
		CreatedAt	time.Time	`json:"created_at"`
		UpdatedAt	time.Time	`json:"updated_at"`
		Email		string		`json:"email"`
		IsChirpyRed	bool		`json:"is_chirpy_red"`
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:			new.Email,
		HashedPassword:	hashed,
	})
	if err != nil {
		respondWithError(w, 500, "Failed to add user to Database")
		return
	}

	respBody := validEmailResp{
		ID:				user.ID,
		CreatedAt:		user.CreatedAt,
		UpdatedAt:		user.UpdatedAt,
		Email:			user.Email,
		IsChirpyRed:	user.IsChirpyRed,	
	}
	respondWithJSON(w, 201, respBody)
}

func (cfg *apiConfig) userLogin(w http.ResponseWriter, r *http.Request) {
	type user struct {
		Email		string	`json:"email"`
		Password	string	`json:"password"`
	}

	decoder := json.NewDecoder(r.Body)

	req := user{}
	err := decoder.Decode(&req)
	if err != nil {
		respondWithError(w, 500, "failed to decode login request")
		return
	}

	foundUser, err := cfg.db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		respondWithError(w, 401, "incorrect email or password")
		return
	}
	loginResp, err := auth.CheckPasswordHash(req.Password, foundUser.HashedPassword)
	if err != nil {
		respondWithError(w, 401, "incorrect password or email")
		return
	}
	if !loginResp {
		respondWithError(w, 401, "incorrect email or password")
		return
	}

	token, err := auth.MakeJWT(foundUser.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, 500, "userLogin: token generation failed")
		return
	}
	tempToken := auth.MakeRefreshToken()
	refToken, err := cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:	tempToken,
		UserID:	foundUser.ID,
		ExpiresAt:	time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, 500, "failed to create failed to create refresh token on login attempt")
		return
	}


	type validLogin struct {
		ID				uuid.UUID	`json:"id"`
		CreatedAt		time.Time	`json:"created_at"`
		UpdatedAt		time.Time	`json:"updated_at"`
		Email			string		`json:"email"`
		Token			string		`json:"token"`
		RefreshToken 	string		`json:"refresh_token"`
		IsChirpyRed		bool		`json:"is_chirpy_red"`
	}

	valid := validLogin{
		ID:				foundUser.ID,
		CreatedAt:		foundUser.CreatedAt,
		UpdatedAt:		foundUser.UpdatedAt,
		Email:			foundUser.Email,
		Token:			token,
		RefreshToken:	refToken.Token,
		IsChirpyRed:	foundUser.IsChirpyRed,
	}
	respondWithJSON(w, 200, valid)
}

func (cfg *apiConfig) updateUserCredentials(w http.ResponseWriter, r *http.Request) {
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

	type userUpdate struct {
		Email		string	`json:"email"`
		Password	string	`json:"password"`
	}

	decoder := json.NewDecoder(r.Body)

	req := userUpdate{}
	err = decoder.Decode(&req)
	if err != nil {
		respondWithError(w, 500, "failed to decode request")
		return
	}

	newHash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, 500, "failed to hash new password")
	}
	user, err := cfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
		Email:			req.Email,
		HashedPassword:	newHash,
		ID:				userID,
	})
	if err != nil {
		respondWithError(w, 500, "failed to update database records")
		return
	}

	type userResponse struct {
		ID				uuid.UUID	`json:"id"`
		CreatedAt		time.Time	`json:"created_at"`
		UpdatedAt		time.Time	`json:"updated_at"`
		Email			string		`json:"email"`
		IsChirpyRed		bool		`json:"is_chirpy_red"`
	}
	userResp := userResponse{
		ID:				user.ID,
		CreatedAt:		user.CreatedAt,
		UpdatedAt:		user.UpdatedAt,
		Email:			req.Email,
		IsChirpyRed:	user.IsChirpyRed,
	}
	respondWithJSON(w, 200, userResp)

}