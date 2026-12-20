package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
	"github.com/google/uuid"
)

func (c *apiConfig) handlerLoginUser(w http.ResponseWriter, r *http.Request) {
	type param struct {
		Password string `json:"password"`
		Email    string `json:"email"`
		Expire   int    `json:"expires_in_seconds"`
	}

	parameters := param{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&parameters)
	if err != nil {
		respondWithError(w, 500, "error decoding login parameters")
		return
	}

	if parameters.Expire == 0 || parameters.Expire > 3600 {
		parameters.Expire = 3600
	}

	ctx := r.Context()
	user, err := c.dbQueries.GetUserByMail(ctx, parameters.Email)
	if err != nil {
		respondWithError(w, 404, "user not found")
		return
	}

	match := false
	if user.HashedPassword.Valid == false {
		match = true
		log.Println("user has no pass, auth is granted")
	} else {
		match, err = auth.CheckPasswordHash(parameters.Password, user.HashedPassword.String)
		if err != nil {
			respondWithError(w, 500, "error checking password")
			return
		}
	}

	if !match {
		respondWithError(w, 401, "password is invalid, auth is denied")
		return
	}

	tokenString, err := auth.MakeJWT(user.ID, c.tokenSecret, time.Second*time.Duration(parameters.Expire))
	if err != nil {
		respondWithError(w, 500, "error creating JWT")
	}

	type User struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		Token     string    `json:"token"`
	}
	userAlt := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     tokenString,
	}

	respondWithJSON(w, 200, userAlt)
}
