package main

import (
	"net/http"
	"encoding/json"
	"log"
	"strings"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	body := errorResponse{Error: msg}

	dat, err := json.Marshal(body)
	if err != nil {
		log.Fatalf("respondWithError failed to marshal: %s", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("respondWithJSON failed to marshal: %s", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}

func badWordFilter(body string) string {
	splitBody := strings.Split(body, " ")
	for i, word := range splitBody {
		lowered := strings.ToLower(word)
		if lowered == "kerfuffle" {
			splitBody[i] = "****"
		}
		if lowered == "sharbert" {
			splitBody[i] = "****"
		}
		if lowered == "fornax" {
			splitBody[i] = "****"
		}
	}

	joined := strings.Join(splitBody, " ")
	return joined
}

//func (cfg *apiConfig) validate_chirp(w http.ResponseWriter, r *http.Request) {
	//type parameters struct {
        //Body string `json:"body"`
	//}

	//decoder := json.NewDecoder(r.Body)
	//params := parameters{}
	//err := decoder.Decode(&params)
	//if err != nil {
		//log.Printf("Error decoding parameters: %s", err)
		//w.WriteHeader(500)
		//return
	//}

	//type validResp struct {
		//CleanedBody string `json:"cleaned_body"`
	//}

	//if len(params.Body) > 140 {
		//respondWithError(w, 400, "Chirp is too long")
		//return
	//}  
	//respBody := validResp{CleanedBody: badWordFilter(params.Body)}
	//respondWithJSON(w, 200, respBody)
	

	
//}//