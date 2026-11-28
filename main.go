package main

import (
	"encoding/json"
	"log"
	"net/http"
)

const PORT = "8080"

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"success": true})
	})

	log.Println("listening on :" + PORT)
	log.Println("Created by: Adi Wahyudi")
	log.Fatal(http.ListenAndServe(":"+PORT, mux))

}
