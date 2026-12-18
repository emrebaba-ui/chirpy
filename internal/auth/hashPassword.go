package auth

import (
	"log"

	"github.com/alexedwards/argon2id"
)



func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		log.Println("error creating hash for ", password[:len(password)/2], "...")
		return "", err
	}
	return hash, nil	
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		log.Println("error checking hash")
	}
	return match, err
}