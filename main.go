package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	mux := http.NewServeMux()
	server := http.Server{
		Addr:		":8080",
		Handler:	mux,
	}
	apiCfg := apiConfig{}


	fileServerHandler := http.StripPrefix("/app/", http.FileServer(http.Dir("./assets")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileServerHandler))

	mux.HandleFunc("/healthz", handlerReady)
	mux.HandleFunc("/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("/reset", apiCfg.handlerReset)


	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		log.Fatal("smt wrong")
	}
}