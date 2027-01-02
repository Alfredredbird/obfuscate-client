package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/alfredredbird/obfuscate-client/backend/internal/functions"
	"github.com/alfredredbird/obfuscate-client/backend/internal/instances"
	"github.com/alfredredbird/obfuscate-client/backend/internal/launcher"
	fabric "github.com/alfredredbird/obfuscate-client/backend/networking"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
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
	// Gets all instances
	mux.HandleFunc("GET /api/instances", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		data, err := instances.Load_Instances()

		if err != nil {
			http.Error(w, "Failed to load instances", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(Response{
			Success: true,
			Message: "Instances loaded successfully",
			Data:    data,
		})
	})
	// Create instance if posted too
	mux.HandleFunc("POST /api/instances/create", instances.CreateInstance)
	// Handles launching
	mux.HandleFunc("POST /api/instances/launch", launcher.Launch)
	// Deletes instance if posted too
	mux.HandleFunc("POST /api/instances/delete", instances.DeleteInstance)
	// Opens instance folder if posted too
	mux.HandleFunc("POST /api/instances/open", functions.OpenFolders)
	// Get available Fabric versions
	mux.HandleFunc("GET /api/fabric/versions", fabric.GetLoaderVersions)
	// Gets mods and metadata
	mux.HandleFunc("GET /api/instances/{name}/mods", functions.ListMods)
	// List mods for a specific instance
	mux.HandleFunc("GET /api/instances/{name}/mods/{mod}", functions.GetModImage)
	// Delete mod for a specific instance
	mux.HandleFunc("DELETE /api/instances/{name}/mods/delete/{checksum}", functions.DeleteModaApi)
	// Downloads mod from Modrinth and installs it to the instance
	mux.HandleFunc("POST /api/instances/{name}/mods/download", DownloadModrinthModToInstance)
	// for searching mods on modrinth
	mux.HandleFunc("GET /api/modrinth/search", SearchModrinthHandler)
	// Install Fabric
	mux.HandleFunc("POST /api/fabric/install", fabric.InstallFabric)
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
