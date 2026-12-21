package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
	"github.com/emrebaba-ui/chirpy.git/internal/database"
	"github.com/google/uuid"
)

func (c *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type reqPar struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	ctx := r.Context()

	decoder := json.NewDecoder(r.Body)
	request := reqPar{}
	err := decoder.Decode(&request)
	if err != nil {
		respondWithError(w, 400, "error decoding response")
		return
	}

	hash, err := auth.HashPassword(request.Password)
	success := true
	if err != nil {
		success = false
	}
	hashAlt := sql.NullString{
		String: hash,
		Valid:  success,
	}

	param := database.CreateUserParams{}
	param.ID = uuid.New()
	param.CreatedAt = time.Now()
	param.UpdatedAt = param.CreatedAt
	param.Email = request.Email
	param.HashedPassword = hashAlt

	user, err := c.dbQueries.CreateUser(ctx, param)
	if err != nil {
		respondWithError(w, 500, "error registering db")
		return
	}

	type User struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		Red		  bool		`json:"is_chirpy_red"`
	}
	userAlt := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Red:	   user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusCreated, userAlt)
}
