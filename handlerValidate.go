package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func handlerValidate(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Body string `json:"body"`
	}

	type res struct {
		Body string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	request := req{}
	err := decoder.Decode(&request)
	if err != nil {
		log.Printf("error decoding request: %s", err)
		respondWithError(w, 500, "Something went wrong")
		return
	}

	if len(request.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	payload := res{Body: cleanProfanity(request.Body)}
	respondWithJSON(w, 200, payload)
	
}

