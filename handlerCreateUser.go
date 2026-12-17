package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/database"
	"github.com/google/uuid"
)

func (c apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type User struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	type reqPar struct {
		Email string `json:"email"`
	}

	ctx := r.Context()

	decoder := json.NewDecoder(r.Body)
	request := reqPar{}
	err := decoder.Decode(&request)
	if err != nil {
		respondWithError(w, 400, "error decoding response")
		return
	}
	param := database.CreateUserParams{}
	param.ID = uuid.New()
	param.CreatedAt = time.Now()
	param.UpdatedAt = param.CreatedAt
	param.Email = request.Email

	user, err := c.dbQueries.CreateUser(ctx, param)
	if err != nil {
		respondWithError(w, 500, "error registering db")
		return
	}

	userAlt := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	respondWithJSON(w, http.StatusCreated, userAlt)
}
