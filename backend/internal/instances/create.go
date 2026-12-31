package instances

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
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

	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse incoming JSON
	var request CreateInstanceRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Do something with the data
	response := map[string]string{
		"message": "Instance created successfully",
		"name":    request.Name,
		"version": request.Version,
	}

	Create(request.Name, request.Version)

	// Return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
