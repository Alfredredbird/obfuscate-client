package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

type ModrinthSearchResponse struct {
	Hits []ModrinthMod `json:"hits"`
}

type ModrinthMod struct {
	ID          string `json:"project_id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Downloads   int    `json:"downloads"`
	IconURL     string `json:"icon_url"`
}

func SearchModrinthByName(name string) ([]ModrinthMod, error) {
	params := url.Values{}

	// Only search by name if one was provided.
	if name != "" {
		params.Set("query", name)
	}

	params.Set("facets", `[["project_type:mod"]]`)
	params.Set("limit", "20")
	params.Set("index", "downloads")

	resp, err := http.Get(
		"https://api.modrinth.com/v2/search?" + params.Encode(),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("modrinth returned HTTP %d", resp.StatusCode)
	}

	var result ModrinthSearchResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Hits, nil
}

// hanldes the download
type ModrinthVersion struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	VersionNumber string   `json:"version_number"`
	GameVersions  []string `json:"game_versions"`
	Loaders       []string `json:"loaders"`
	Files         []struct {
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Primary  bool   `json:"primary"`
	} `json:"files"`
}

func GetModrinthVersions(projectID, mcVersion, loader string) ([]ModrinthVersion, error) {
	params := url.Values{}

	gameVersions, _ := json.Marshal([]string{mcVersion})
	loaders, _ := json.Marshal([]string{loader})

	params.Set("game_versions", string(gameVersions))
	params.Set("loaders", string(loaders))

	resp, err := http.Get(
		"https://api.modrinth.com/v2/project/" +
			url.PathEscape(projectID) + "/version?" + params.Encode(),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("modrinth returned HTTP %d", resp.StatusCode)
	}

	var versions []ModrinthVersion

	if err := json.NewDecoder(resp.Body).Decode(&versions); err != nil {
		return nil, err
	}

	return versions, nil
}

func DownloadModrinthMod(projectID, instanceName, mcVersion, loader string) error {
	versions, err := GetModrinthVersions(projectID, mcVersion, loader)
	if err != nil {
		return err
	}

	if len(versions) == 0 {
		return fmt.Errorf("no compatible mod versions found")
	}

	version := versions[0]

	if len(version.Files) == 0 {
		return fmt.Errorf("no downloadable files found")
	}

	// Find primary JAR.
	file := version.Files[0]

	for _, f := range version.Files {
		if f.Primary {
			file = f
			break
		}
	}

	// Build instance mods directory.
	modsDir := filepath.Join(
		"../instances",
		instanceName,
		".minecraft",
		"mods",
	)

	if err := os.MkdirAll(modsDir, 0755); err != nil {
		return err
	}

	// Download file.
	resp, err := http.Get(file.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}

	filePath := filepath.Join(modsDir, filepath.Base(file.Filename))

	out, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

type DownloadModrinthModToInstanceRequest struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Loader   string `json:"loader"`
	Instance string `json:"instance_location"`
}

func DownloadModrinthModToInstance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request DownloadModrinthModToInstanceRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.ID == "" || request.Version == "" ||
		request.Loader == "" || request.Instance == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Prevent directory traversal.
	if filepath.Base(request.Instance) != request.Instance {
		http.Error(w, "Invalid instance location", http.StatusBadRequest)
		return
	}

	// Download mod.
	err := DownloadModrinthMod(
		request.ID,
		request.Instance,
		request.Version,
		request.Loader,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"message":  "Mod downloaded successfully",
		"id":       request.ID,
		"version":  request.Version,
		"instance": request.Instance,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Search with the api

func SearchModrinthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("q")

	mods, err := SearchModrinthByName(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"success": true,
		"count":   len(mods),
		"mods":    mods,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
