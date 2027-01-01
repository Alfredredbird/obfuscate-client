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

	MainClass string `json:"mainClass"`

	Arguments struct {
		Game []json.RawMessage `json:"game"`
		JVM  []json.RawMessage `json:"jvm"`
	} `json:"arguments"`

	JavaVersion int `json:"javaVersion"`

	Memory struct {
		Minimum int `json:"minimum"`
		Maximum int `json:"maximum"`
	} `json:"memory"`
}

func Create(name string) error {
	path := "../instances/" + name

	return os.MkdirAll(path, 0755)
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
	if err := Create(request.Name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Download Minecraft and retrieve its metadata
	fmt.Println("Starting Minecraft download...")

	metadata, err := downloads.DownloadAll(request.Version, request.Name)
	if err != nil {
		log.Println("Minecraft download failed:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build instance metadata
	instance := Instance{
		ID:          metadata.ID,
		Name:        request.Name,
		Version:     request.Version,
		Loader:      "vanilla",
		Path:        "../instances/" + request.Name,
		MainClass:   metadata.MainClass,
		JavaVersion: metadata.JavaVersion.MajorVersion,
		Arguments:   metadata.Arguments,
	}

	// Set default memory
	instance.Memory.Minimum = 2048
	instance.Memory.Maximum = 4096

	// Save instance metadata
	if err := SaveMetadata(instance); err != nil {
		log.Println("Failed to save instance metadata:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  "Instance created successfully",
		"instance": instance,
	})
	fmt.Println("Instance created successfully!")
}
func SaveMetadata(instance Instance) error {

	data, err := json.MarshalIndent(instance, "", "    ")
	if err != nil {
		return err
	}

	path := "../instances/" + instance.Name + "/instance.json"

	return os.WriteFile(path, data, 0644)
}
