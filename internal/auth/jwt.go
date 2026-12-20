package auth

import (
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	t := time.Now().UTC()
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.RegisteredClaims{
			Issuer:    "chirpy-access",
			IssuedAt:  jwt.NewNumericDate(t),
			ExpiresAt: jwt.NewNumericDate(t.Add(expiresIn)),
			Subject:   userID.String(),
		},
	)

	tokenString, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		log.Println("error getting signed string")
		return "", err
	}

	return tokenString, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.MapClaims{}
	keyFunc := func(t *jwt.Token) (interface{}, error) {
		return []byte(tokenSecret), nil
	}
	t, err := jwt.ParseWithClaims(tokenString, claims, keyFunc)
	if err != nil {
		log.Println("validate JWT: token is invalid or has expired")
		return [16]byte{}, err
	}

	user, err := t.Claims.GetSubject()
	if err != nil {
		log.Println("validate JWT: user info retrieval was failed")
		return [16]byte{}, err
	}

	userID, err := uuid.Parse(user)
	if err != nil {
		log.Println("validate JWT: error parsing username")
		return [16]byte{}, err
	}

	return userID, nil
}
