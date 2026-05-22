package auth

import (
	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"time"
	"errors"
	"strings"
	"net/http"
	"crypto/rand"
	"encoding/hex"
)

func HashPassword(password string)(string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string)(bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return match, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	now := time.Now().UTC()

	tk := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:	"chirpy-access",
		IssuedAt:	jwt.NewNumericDate(now),
		ExpiresAt:	jwt.NewNumericDate(now.Add(expiresIn)),
		Subject:	userID.String(),

	})

	signed, err := tk.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return signed, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token)(interface{}, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func GetBearerToken(headers http.Header)(string, error) {
	req := headers.Get("Authorization")
	if len(req) == 0 {
		return "", errors.New("Token not found")
	}
	cleaned := strings.Fields(req)
	if len(cleaned) < 2 {
		return "", errors.New("Token not Found")
	}
	if cleaned[0] != "Bearer" {
		return "", errors.New("invalid token")
	}
	return cleaned[1], nil
}

func MakeRefreshToken() string {
	key := make([]byte, 32)
	_, err := rand.Read(key)
	if err != nil {
		return ""
	}
	encoded := hex.EncodeToString(key)
	return encoded
}

func GetAPIKey(headers http.Header) (string, error) {
	req := headers.Get("Authorization")
	if len(req) == 0 {
		return "", errors.New("KEY not found")
	}
	cleaned := strings.Fields(req)
	if len(cleaned) < 2 {
		return "", errors.New("KEY not Found")
	}
	if cleaned[0] != "ApiKey" {
		return "", errors.New("invalid token")
	}
	return cleaned[1], nil
}