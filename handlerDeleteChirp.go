package main

import (
	"net/http"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
	"github.com/google/uuid"
)

func (c *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, 404, "chirp id not found")
		return
	}

	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "no authorization for this action")
		return
	}

	userID, err := auth.ValidateJWT(accessToken, c.tokenSecret)
	if err != nil {
		respondWithError(w, 403, "access token is denied")
		return
	}

	ctx := r.Context()
	chirp, err := c.dbQueries.GetOneChirp(ctx, chirpID)
	if err != nil {
		respondWithError(w, 404, "chirp not found")
		return
	}
	if chirp.UserID != userID {
		respondWithError(w, 403, "chirp-owner and request-owner does not match")
		return
	}

	err = c.dbQueries.DeleteChirp(ctx, chirp.ID)
	if err != nil {
		respondWithError(w, 500, "error deleting chirp")
		return
	}

	w.WriteHeader(204)
}