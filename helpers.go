package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type resErr struct {
		Error string `json:"error"`
	}

	errJson := resErr{Error: msg}
	res, err := json.Marshal(errJson)
	if err != nil {
		log.Printf("error encoding error message: %s", err)
		w.WriteHeader(501)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(res)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	res, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(res)
}

func cleanProfanity(body string) string {
    profane := map[string]struct{}{
        "kerfuffle": {},
        "sharbert":  {},
        "fornax":    {},
    }

    words := strings.Split(body, " ")
    for i, word := range words {
        if _, ok := profane[strings.ToLower(word)]; ok {
            words[i] = "****"
        }
    }
    return strings.Join(words, " ")
}

