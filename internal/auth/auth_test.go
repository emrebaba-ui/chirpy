package auth_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
)



func TestSuccessJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secretkey"

	tokenString, err := auth.MakeJWT(userID, tokenSecret, time.Minute)
	if err != nil {
		t.Fatalf("error creating token: %v", err)
	}

	parsedID, err := auth.ValidateJWT(tokenString, tokenSecret)
	if err != nil {
		t.Fatalf("error matching tokens: %v", err)
	}

	if parsedID != userID {
		t.Errorf("expected %v, had %v", userID, parsedID)
	}
}

func TestFailJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "secretkey"
	wrongSecret := "wrongkey"

	tokenString, err := auth.MakeJWT(userID, tokenSecret, time.Minute)
	if err != nil {
		t.Fatalf("error creating token: %v", err)
	}

	parsedID, err := auth.ValidateJWT(tokenString, wrongSecret)
	if err == nil {
		t.Errorf("same user IDs for different keys: %v, %v", userID, parsedID)
	}
}

func TestExpiredToken(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "geheimer schlüssel"

	tokenString, err := auth.MakeJWT(userID, tokenSecret, -time.Minute)
	if err != nil {
		t.Fatalf("error creating token with neg exp: %v", err)
	}

	_, err = auth.ValidateJWT(tokenString, tokenSecret)
	if err == nil {
		t.Errorf("no error for an expired token")
	}
}