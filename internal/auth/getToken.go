package auth

import (
	"fmt"
	"net/http"
)

func GetBearerToken(headers http.Header) (string, error) {
	value := headers.Get("Authorization")
	if value == "" {
		return "", fmt.Errorf("no values associated with the key")
	}
	tokenString := value[7:]
	return tokenString, nil
}
