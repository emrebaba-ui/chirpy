package auth_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
	"github.com/google/uuid"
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

func TestGetBearerToken(t *testing.T) {
	tokenString := "TOKEN_STRING"
	header := http.Header{}
	header.Add("Authorization", "Bearer "+tokenString)

	tokenGot, err := auth.GetBearerToken(header)
	if err != nil {
		t.Fatalf("error getting token: %v", err)
	}

	if tokenGot != "TOKEN_STRING" {
		t.Errorf("expected: %s, got: %s", tokenString, tokenGot)
	}
}

func TestGetNoBearerToken(t *testing.T) {
	header := http.Header{}
	header.Add("random key", "random value")

	tokenGot, err := auth.GetBearerToken(header)
	if err == nil {
		t.Fatalf("false positive, token got: %s", tokenGot)
	}

	if tokenGot != "" {
		t.Errorf("expected: \"\", got: %v", tokenGot)
	}
}
