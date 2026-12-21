package auth

import (
	"fmt"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	value := headers.Get("Authorization")
	token, ok := strings.CutPrefix(value, "Bearer ")
	if !ok {
		return "", fmt.Errorf("no authorization value")
	}
	return strings.TrimSpace(token), nil
}

func GetAPIKey(headers http.Header) (string, error) {
	value := headers.Get("Authorization")
	apiKEY, ok := strings.CutPrefix(value, "ApiKey ")
	if !ok {
		return "", fmt.Errorf("no authorization value")
	}
	return strings.TrimSpace(apiKEY), nil
}
