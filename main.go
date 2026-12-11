package main

import (
	"fmt"
	"log"
	"net/http"


)

func main() {
	router := http.NewServeMux()
	server := http.Server{
		Addr:		":8080",
		Handler:	router,
	}

	router.Handle("/", http.FileServer(http.Dir(".")))

	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		log.Fatal("smt wrong")
	}
}