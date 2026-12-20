package main

import (
	"net/http"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
)

func (c *apiConfig) handlerRefreshToken(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "no authorization value")
		return
	}

	ctx := r.Context()
	dbToken, err := c.dbQueries.GetToken(ctx, bearerToken)
	if err != nil {
		respondWithError(w, 401, "refresh token is not exit")
		return
	}
	expired := dbToken.ExpiresAt.Compare(time.Now().UTC())
	if expired == -1 || dbToken.RevokedAt.Valid {
		respondWithError(w, 401, "refresh token has been expired/revoked")
		return
	}

	freshAccessToken, err := auth.MakeJWT(dbToken.UserID, c.tokenSecret, time.Hour)
	if err != nil {
		respondWithError(w, 500, "fresh access token cannot be created")
		return
	}

	type response struct {
		Token string `json:"token"`
	}
	res := response{Token: freshAccessToken}
	respondWithJSON(w, 200, res)
}

func (c *apiConfig) handlerRevokeToken(w http.ResponseWriter, r *http.Request) {
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "no authorization value")
		return
	}

	ctx := r.Context()
	err = c.dbQueries.RevokeToken(ctx, bearerToken)
	if err != nil {
		respondWithError(w, 500, "cannot reach database - tokens")
		return
	}

	w.WriteHeader(204)
}