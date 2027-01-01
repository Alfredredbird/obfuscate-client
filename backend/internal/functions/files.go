package functions

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"runtime"
)

type FoldersStruct struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Loader  string `json:"loader"`
}

func OpenFolder(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "linux":
		cmd = exec.Command("xdg-open", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		return nil
	}

	return cmd.Start()
}

// api
func OpenFolders(w http.ResponseWriter, r *http.Request) {

	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse incoming JSON
	var request FoldersStruct

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	OpenFolder("../instances/" + request.Name)
	// Do something with the data
	response := map[string]string{
		"message": "Opened Folder Successfully",
		"name":    request.Name,
		"version": request.Version,
	}

	// Return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// WriteJSON writes the given data to a JSON file at the specified path.
func WriteJSON(path string, data any) error {
	jsonData, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, jsonData, 0644)
}
