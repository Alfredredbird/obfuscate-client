package functions

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type ModImageMetadata struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func GetModImages(instanceName string, modName string) ([]byte, string, error) {
	directory := filepath.Join(
		"..",
		"instances",
		instanceName,
		".minecraft",
		"mods",
	)

	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, "", err
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".jar" {
			continue
		}

		path := filepath.Join(directory, entry.Name())

		r, err := zip.OpenReader(path)
		if err != nil {
			continue
		}

		var metadata ModImageMetadata
		var icon []byte

		// Find Fabric metadata
		for _, file := range r.File {
			if file.Name != "fabric.mod.json" {
				continue
			}

			reader, err := file.Open()
			if err != nil {
				break
			}

			err = json.NewDecoder(reader).Decode(&metadata)
			reader.Close()

			if err != nil {
				break
			}

			// Check whether this is the requested mod
			if metadata.ID != modName && metadata.Name != modName {
				break
			}

			if metadata.Icon == "" {
				break
			}

			// Find the icon inside the JAR
			for _, iconFile := range r.File {
				if iconFile.Name != metadata.Icon {
					continue
				}

				iconReader, err := iconFile.Open()
				if err != nil {
					break
				}

				icon, err = io.ReadAll(iconReader)
				iconReader.Close()

				break
			}

			break
		}

		r.Close()

		if len(icon) > 0 {
			contentType := http.DetectContentType(icon)
			return icon, contentType, nil
		}
	}

	return nil, "", fmt.Errorf("icon not found for mod: %s", modName)
}

func GetModImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	instanceName := r.PathValue("name")
	modName := r.PathValue("mod")

	imageData, contentType, err := GetModImages(instanceName, modName)
	if err != nil {
		http.Error(w, "Mod image not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")

	w.WriteHeader(http.StatusOK)
	w.Write(imageData)
}
