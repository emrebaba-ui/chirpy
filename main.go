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


	assetsHandler := http.StripPrefix("/app", http.FileServer(http.Dir("./")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(assetsHandler))
	// appHandler := http.StripPrefix("/app/assets", http.FileServer(http.Dir("./assets/")))
	// mux.Handle("/app/assets/", apiCfg.middlewareMetricsInc(appHandler))

	mux.HandleFunc("GET /api/healthz", handlerReady)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)


	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		log.Fatal("smt wrong")
	}
}