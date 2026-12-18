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
		Email string `json:"email"`
	}

	parameters := param{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&parameters)
	if err != nil {
		respondWithError(w, 500, "error decoding login parameters")
		return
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

	type User struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}
	userAlt := User{
		ID:				user.ID,
		CreatedAt:		user.CreatedAt,
		UpdatedAt:		user.UpdatedAt,
		Email:			user.Email,
	}
	respondWithJSON(w, 200, userAlt)
}