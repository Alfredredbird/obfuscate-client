package downloads

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type VersionManifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`

	Versions []Version `json:"versions"`
}

type Version struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	ReleaseTime string `json:"releaseTime"`
}

type VersionMetadata struct {
	ID        string    `json:"id"`
	MainClass string    `json:"mainClass"`
	Type      string    `json:"type"`
	Libraries []Library `json:"libraries"`

	Arguments struct {
		Game []json.RawMessage `json:"game"`
		JVM  []json.RawMessage `json:"jvm"`
	} `json:"arguments"`

	JavaVersion struct {
		MajorVersion int `json:"majorVersion"`
	} `json:"javaVersion"`

	AssetIndex struct {
		ID   string `json:"id"`
		SHA1 string `json:"sha1"`
		URL  string `json:"url"`
	} `json:"assetIndex"`

	Downloads struct {
		Client struct {
			SHA1 string `json:"sha1"`
			URL  string `json:"url"`
			Size int64  `json:"size"`
		} `json:"client"`
	} `json:"downloads"`
}

// GetVersion retrieves the version metadata for a specific version ID from the manifest.
func GetVersion(versionID string) (*Version, error) {
	manifest, err := GetManifest()
	if err != nil {
		return nil, err
	}

	for _, version := range manifest.Versions {
		if version.ID == versionID {
			return &version, nil
		}
	}

	return nil, fmt.Errorf("version %s not found", versionID)
}

// gets where the jar is stored
func GetVersionMetadata(versionURL string) (*VersionMetadata, error) {
	resp, err := http.Get(versionURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("metadata returned HTTP %d", resp.StatusCode)
	}

	var metadata VersionMetadata

	err = json.NewDecoder(resp.Body).Decode(&metadata)
	if err != nil {
		return nil, err
	}
	fmt.Println("Retrieved version metadata for:", metadata.ID)
	return &metadata, nil
}

// downloads the client
func DownloadClient(metadata *VersionMetadata, outputDir string) error {
	client := metadata.Downloads.Client

	if client.URL == "" {
		return fmt.Errorf("client download URL missing")
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	resp, err := http.Get(client.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}

	tempPath := filepath.Join(outputDir, "client.jar.tmp")
	finalPath := filepath.Join(outputDir, "client.jar")

	file, err := os.Create(tempPath)
	if err != nil {
		return err
	}

	hash := sha1.New()

	_, err = io.Copy(io.MultiWriter(file, hash), resp.Body)
	file.Close()

	if err != nil {
		os.Remove(tempPath)
		return err
	}

	actualHash := hex.EncodeToString(hash.Sum(nil))

	if actualHash != client.SHA1 {
		os.Remove(tempPath)
		return fmt.Errorf("SHA-1 verification failed")
	}

	return os.Rename(tempPath, finalPath)
}

// for the api
func DownloadInstance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		VersionID  string `json:"version_id"`
		InstallDir string `json:"instance_location"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	wd, _ := os.Getwd()
	fmt.Println("Working directory:", wd)

	_, err := DownloadAll(req.VersionID, req.InstallDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	response := map[string]interface{}{
		"success": true,
		"message": "Client, assets and libraries downloaded successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

// Puts all the steps together to download the version and store it in the instance folder
func DownloadAll(versionID string, dirname string) (*VersionMetadata, error) {

	// dirname comes from the API request, so don't let it escape ../instances
	if !filepath.IsLocal(dirname) || filepath.Clean(dirname) == "." {
		return nil, fmt.Errorf("invalid instance name %q", dirname)
	}

	fmt.Println("Fetching Minecraft manifest...")

	version, err := GetVersion(versionID)
	if err != nil {
		return nil, fmt.Errorf("finding version: %w", err)
	}

	fmt.Println("Found version:", version.ID)

	fmt.Println("Fetching version metadata...")

	metadata, err := GetVersionMetadata(version.URL)
	if err != nil {
		return nil, fmt.Errorf("fetching metadata: %w", err)
	}

	gameDir := filepath.Join("..", "instances", dirname, ".minecraft")
	outputDir := filepath.Join(gameDir, "versions", versionID)

	fmt.Println("Download destination:", outputDir)
	fmt.Println("Downloading client JAR...")

	if err := DownloadClient(metadata, outputDir); err != nil {
		return nil, fmt.Errorf("downloading client: %w", err)
	}

	if err := DownloadAssets(metadata, gameDir); err != nil {
		return nil, fmt.Errorf("downloading assets: %w", err)
	}

	if err := DownloadLibraries(metadata, gameDir); err != nil {
		return nil, fmt.Errorf("downloading libraries: %w", err)
	}

	fmt.Println("Minecraft downloaded successfully!")

	return metadata, nil
}
