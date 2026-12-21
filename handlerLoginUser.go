package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/emrebaba-ui/chirpy.git/internal/auth"
	"github.com/emrebaba-ui/chirpy.git/internal/database"
	"github.com/google/uuid"
)

func (c *apiConfig) handlerLoginUser(w http.ResponseWriter, r *http.Request) {
	// request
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

	// db call
	ctx := r.Context()
	user, err := c.dbQueries.GetUserByMail(ctx, parameters.Email)
	if err != nil {
		respondWithError(w, 404, "user not found")
		return
	}

	// authorization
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

	// token assignment
	tokenString, err := auth.MakeJWT(user.ID, c.tokenSecret, time.Second * time.Duration(parameters.Expire))
	if err != nil {
		respondWithError(w, 500, "error creating JWT")
		return
	}
	refreshToken := auth.MakeRefreshToken()
	t := time.Now().UTC()
	expTime := time.Hour * time.Duration(24 * 60) // 60 days
	revokedAtNull := sql.NullTime{
		Time: time.Time{},
		Valid: false,
	}
	arg := database.CreateRefreshTokenParams{
		Token:			refreshToken,
		CreatedAt:		t,
		UpdatedAt:		t,
		UserID:			user.ID,
		ExpiresAt:		t.Add(expTime),
		RevokedAt:		revokedAtNull,
	}
	storedRefreshToken, err := c.dbQueries.CreateRefreshToken(ctx, arg)
	if err != nil {
		log.Println("error storing refresh token: ", err)
	}

	// response
	type User struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		Red			 bool	   `json:"is_chirpy_red"`
	}
	userAlt := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     tokenString,
		RefreshToken: storedRefreshToken.Token,
		Red:	   user.IsChirpyRed,
	}

	respondWithJSON(w, 200, userAlt)
}
