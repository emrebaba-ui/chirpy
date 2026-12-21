package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

func (c *apiConfig) handlerUpgradeUser(w http.ResponseWriter, r *http.Request) {
	// request
	type param struct {
		Event string `json:"event"`
		Data struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}
	parameters := param{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&parameters)
	if err != nil {
		respondWithError(w, 400, "error decoding request")
		return
	}

	// event check
	if parameters.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}
	
	// update
	ctx := r.Context()
	userID := parameters.Data.UserID
	_, err = c.dbQueries.UpgradeUser(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, 404, "update succeeded but userId does not match")
		return
	}
	if err != nil {
		respondWithError(w, 500, "db-error, upgrade failed")
		return
	}

	w.WriteHeader(204)
}
