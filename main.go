package main

import (
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
		fileserverHits atomic.Int32
	}

func main() {
	mux := http.NewServeMux()

	server := &http.Server {
		Addr:			":8080",
		Handler:		mux,
	}

	apiCFG := &apiConfig{}

	dir := http.Dir(".")

	fileHandler := http.FileServer(dir)

	mux.Handle("/app/", apiCFG.middlewareMetricsInc(http.StripPrefix("/app", fileHandler)))

	// define and register handlers in one shot//
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	// register pre-defined methods to mux//
	mux.HandleFunc("/metrics", apiCFG.hitsCounter)
	mux.HandleFunc("/reset", apiCFG.resetHits)



	server.ListenAndServe()
}