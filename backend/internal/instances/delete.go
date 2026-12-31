package instances

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func Delete(name string) error {
	dir := filepath.Join("../instances", name)

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("instance does not exist: %s", name)
	}

	err := os.RemoveAll(dir)
	if err != nil {
		return err
	}

	fmt.Println("Deleted instance:", name)
	return nil
}

type DeleteInstanceRequest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Loader  string `json:"loader"`
}

func DeleteInstance(w http.ResponseWriter, r *http.Request) {

	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse incoming JSON
	var request DeleteInstanceRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Do something with the data
	response := map[string]string{
		"message": "Instance deleted successfully",
		"name":    request.Name,
		"version": request.Version,
	}

	Delete(request.Name)

	// Return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
