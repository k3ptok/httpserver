package auth

import (
	"testing"
	"github.com/google/uuid"
	"time"
)

func TestJwt(t *testing.T) {
	id := uuid.New()

	secret := "pickles"

	token, err := MakeJWT(id, secret, 100 * time.Hour)
	if err != nil {
		t.Errorf("%s", err)
	}

	user_id, err := ValidateJWT(token, secret)
	if err != nil {
		t.Errorf("%s", err)
	}
	if user_id != id {
		t.Errorf("fail")
	}
}