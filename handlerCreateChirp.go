package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/database"
	"github.com/google/uuid"
)



func (c *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type param struct {
		Body	string `json:"body"`
		User_id	uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	reqParam := param{}
	err := decoder.Decode(&reqParam)
	if err != nil {
		respondWithError(w, 400, "error decoding response")
		return
	}

	if len(reqParam.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	t := time.Now()
	chirp := database.CreateChirpParams{
		ID: uuid.New(),
		CreatedAt: t,
		UpdatedAt: t,
		Body: cleanProfanity(reqParam.Body),
		UserID: reqParam.User_id,
	}

	ctx := r.Context()
	_, err = c.dbQueries.CreateChirp(ctx, chirp)
	if err != nil {
		respondWithError(w, 500, "error registering database")
		return
	}

	type Chirp struct {
		ID			uuid.UUID `json:"id"`
		CreatedAt	time.Time `json:"created_at"`
		UpdatedAt	time.Time `json:"updated_at"`
		Body		string `json:"body"`
		UserID		uuid.UUID `json:"user_id"`
	}
	chirpAlt := Chirp{
		ID:			chirp.ID,
		CreatedAt:	chirp.CreatedAt,
		UpdatedAt:	chirp.UpdatedAt,
		Body:		chirp.Body,
		UserID:		chirp.UserID,
	}
	respondWithJSON(w, 201, chirpAlt)
}
