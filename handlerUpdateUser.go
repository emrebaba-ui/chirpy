package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
	"github.com/emrebaba-ui/chirpy.git/internal/database"
)

func (c *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	// token check
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "authorization is missing")
		return
	}
	userID, err := auth.ValidateJWT(accessToken, c.tokenSecret)
	if err != nil {
		respondWithError(w, 401, "access token is expired or missing")
		return
	}
	
	// request
	type param struct{
		Password string `json:"password"`
		Email string `json:"email"`
	}
	req := param{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&req)
	if err != nil {
		respondWithError(w, 400, "error decoding request")
		return
	}

	// update
	hashPass, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, 500, "error hashing password")
		return
	}
	newHashedPass := sql.NullString{
		String: hashPass,
		Valid: true,
	}
	args := database.UpdateUserParams{
		ID: userID,
		Email: req.Email,
		HashedPassword: newHashedPass,
	}
	ctx := r.Context()
	err = c.dbQueries.UpdateUser(ctx, args)
	if err != nil {
		respondWithError(w, 500, "db error: failed user update")
		return
	}
	
	// response
	type response struct{
		Email string `json:"email"`
	}
	res := response{
		Email: args.Email,
	}
	respondWithJSON(w, 200, res)
}