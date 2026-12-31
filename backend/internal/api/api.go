package api

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func RegisterRoutes(mux *http.ServeMux) {

	// Health check
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(Response{
			Success: true,
			Message: "OBFUSCATE API is running",
		})
	})

	// API information
	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(Response{
			Success: true,
			Message: "OBFUSCATE Backend v0.1.0",
		})
	})
}

func StartServer() {
	mux := http.NewServeMux()

	RegisterRoutes(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("OBFUSCATE API running on :8080")

	err := server.ListenAndServe()

	if err != nil {
		log.Fatal(err)
	}
}
