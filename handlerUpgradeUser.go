package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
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

	// api check
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, 401, "api key is needed")
		return
	}
	if apiKey != c.polkaKey {
		respondWithError(w, 401, "api key does not match")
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
