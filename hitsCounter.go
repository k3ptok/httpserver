package main

import (
	"fmt"
	"net/http"
)

func (cfg *apiConfig) hitsCounter(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hits: %v", cfg.fileserverHits.Load())
}