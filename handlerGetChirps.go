package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (c *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	chirps, err := c.dbQueries.GetChirps(ctx)
	if err != nil {
		respondWithError(w, 404, "error accessing db")
		return
	}

	type Chirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	refurbishedSlice := make([]Chirp, len(chirps))
	for i, chirp := range chirps {
		refurbishedSlice[i].ID = chirp.ID
		refurbishedSlice[i].CreatedAt = chirp.CreatedAt
		refurbishedSlice[i].UpdatedAt = chirp.UpdatedAt
		refurbishedSlice[i].Body = chirp.Body
		refurbishedSlice[i].UserID = chirp.UserID
	}

	respondWithJSON(w, 200, refurbishedSlice)
}

func (c *apiConfig) handlerGetOneChirp(w http.ResponseWriter, r *http.Request) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, 404, "Not Found - Parse")
		return
	}

	ctx := r.Context()
	chirp, err := c.dbQueries.GetOneChirp(ctx, chirpID)
	if err != nil {
		respondWithError(w, 404, "Not Found")
		return
	}

	type Chirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}
	chirpAlt := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	respondWithJSON(w, 200, chirpAlt)
}
