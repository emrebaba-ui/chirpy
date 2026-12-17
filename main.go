package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/emrebaba-ui/chirpy.git/internal/database"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits	atomic.Int32
	dbQueries		*database.Queries
}

func main() {
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error connecting database: %w", err)
	}
	dbQueries := database.New(db)

	mux := http.NewServeMux()
	server := http.Server{
		Addr:		":8080",
		Handler:	mux,
	}
	apiCfg := apiConfig{dbQueries: dbQueries}


	assetsHandler := http.StripPrefix("/app", http.FileServer(http.Dir("./")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(assetsHandler))
	// appHandler := http.StripPrefix("/app/assets", http.FileServer(http.Dir("./assets/")))
	// mux.Handle("/app/assets/", apiCfg.middlewareMetricsInc(appHandler))

	mux.HandleFunc("GET /api/healthz", handlerReady)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidate)

	err = server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		log.Fatal("smt wrong")
	}
}