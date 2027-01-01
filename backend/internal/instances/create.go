package instances

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/alfredredbird/obfuscate-client/backend/internal/downloads"
)

type Instance struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Loader  string `json:"loader"`
	Path    string `json:"path"`

	Memory struct {
		Minimum int `json:"minimum"`
		Maximum int `json:"maximum"`
	} `json:"memory"`
}

func Create(name string, version string) {
	// Create a new directory for the instance
	fmt.Println("Creating instance:", name)
	err := os.Mkdir("../instances/"+name, 0755)

	if err != nil {
		log.Println("Error creating directory:", err)
	}
	// Create a JSON file with the instance details
	data := []byte(`{
    "name": "` + name + `",
    "version": "` + version + `"
	}`)

	json_error := os.WriteFile("../instances/"+name+"/instance.json", data, 0644)

	if json_error != nil {
		log.Fatal(json_error)
	}
}

// CreateInstanceRequest represents the expected JSON structure for creating an instance
// THIS IS FOR THE API. IT HOOKS INTO api.go

type CreateInstanceRequest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Loader  string `json:"loader"`
}

func CreateInstance(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request CreateInstanceRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate request
	if request.Name == "" || request.Version == "" {
		http.Error(w, "Name and version are required", http.StatusBadRequest)
		return
	}

	fmt.Println("Creating instance:", request.Name)
	fmt.Println("Minecraft version:", request.Version)

	// Create instance directory
	Create(request.Name, request.Version)

	// Download Minecraft
	fmt.Println("Starting Minecraft download...")

	err := downloads.DownloadAll(request.Version, request.Name)
	if err != nil {
		log.Println("Minecraft download failed:", err)

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println("Minecraft downloaded successfully!")

	response := map[string]interface{}{
		"success": true,
		"message": "Instance created successfully",
		"name":    request.Name,
		"version": request.Version,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
