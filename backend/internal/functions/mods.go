package functions

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/alfredredbird/obfuscate-client/backend/internal/security"
)

type ModStruct struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Authors     []string          `json:"authors"`
	Environment string            `json:"environment"`
	Depends     map[string]string `json:"depends"`
	Loader      string            `json:"loader"`
	Path        string            `json:"path"`
	Checksum    string            `json:"checksum"`
}

func GetMods(instanceName string) ([]ModStruct, error) {
	var directoryList []ModStruct

	directory := "../instances/" + instanceName + "/.minecraft/mods"
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".jar" {
			continue
		}

		path := filepath.Join(directory, entry.Name())

		mod := ModStruct{
			ID:      entry.Name(),
			Name:    entry.Name(),
			Version: "Unknown",
			Loader:  "Unknown",
			Path:    path,
		}
		sha256, err := security.GetSHA256Checksum(path)
		fmt.Println(sha256)

		r, err := zip.OpenReader(path)
		if err != nil {
			return nil, fmt.Errorf("opening %s: %w", entry.Name(), err)
		}

		found := false

		for _, file := range r.File {
			if file.Name != "fabric.mod.json" {
				continue
			}

			reader, err := file.Open()
			if err != nil {
				r.Close()
				return nil, err
			}

			var metadata ModStruct

			err = json.NewDecoder(reader).Decode(&metadata)
			reader.Close()

			if err != nil {
				r.Close()
				return nil, fmt.Errorf("reading %s: %w", entry.Name(), err)
			}

			mod.ID = metadata.ID
			mod.Name = metadata.Name
			mod.Version = metadata.Version
			mod.Description = metadata.Description
			mod.Authors = metadata.Authors
			mod.Environment = metadata.Environment
			mod.Depends = metadata.Depends
			mod.Loader = "fabric"
			mod.Checksum = sha256
			// print the mod metadata
			fmt.Println(mod)

			path := "../instances/" + instanceName + "/.minecraft/mods/mod_cache"

			if _, err := os.Stat(path); os.IsNotExist(err) {
				if err := os.MkdirAll(path, 0755); err != nil {
					fmt.Println("Error creating mod_cache directory:", err)
					return nil, err
				}
			}

			WriteJSON("../instances/"+instanceName+"/.minecraft/mods/mod_cache/"+mod.Checksum+".json", mod)
			found = true
			break
		}

		r.Close()

		if !found {
			fmt.Println("No Fabric metadata:", entry.Name())
		}

		directoryList = append(directoryList, mod)
	}

	return directoryList, nil
}

func ListMods(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract instance name from URL
	instanceName := strings.TrimPrefix(r.URL.Path, "/api/instances/")
	instanceName = strings.TrimSuffix(instanceName, "/mods")

	// Prevent directory traversal
	if instanceName == "" || instanceName == "." || instanceName == ".." ||
		strings.ContainsAny(instanceName, `/\`) {
		http.Error(w, "Invalid instance name", http.StatusBadRequest)
		return
	}

	// Get mod metadata
	mods, err := GetMods(instanceName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"mods":    mods,
	})
}
