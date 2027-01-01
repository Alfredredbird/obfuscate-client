package fabric

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const API = "https://meta.fabricmc.net"

const instancesDir = "../instances"

var client = &http.Client{
	Timeout: 2 * time.Minute,
}

type LoaderVersion struct {
	Loader struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	} `json:"loader"`
}

// GET available Fabric versions
func GetLoaderVersions(w http.ResponseWriter, r *http.Request) {
	mcVersion := r.URL.Query().Get("mcVersion")
	if mcVersion == "" {
		http.Error(w, "Minecraft version is required", http.StatusBadRequest)
		return
	}

	var versions []LoaderVersion
	if err := getJSON(API+"/v2/versions/loader/"+url.PathEscape(mcVersion), &versions); err != nil {
		http.Error(w, "Fabric API: "+err.Error(), http.StatusBadGateway)
		return
	}

	writeJSON(w, "Fabric versions retrieved successfully", versions)
}

type InstallRequest struct {
	Instance      string `json:"instance"` // folder name
	LoaderVersion string `json:"loaderVersion"`
}

type profile struct {
	MainClass string `json:"mainClass"`
	Arguments struct {
		JVM []string `json:"jvm"`
	} `json:"arguments"`
	Libraries []struct {
		Name string `json:"name"` // group:artifact:version
		URL  string `json:"url"`  // Maven repository
		SHA1 string `json:"sha1"`
	} `json:"libraries"`
}

// fabricLaunch is what the launcher reads from fabric.json.
type fabricLaunch struct {
	MainClass string   `json:"mainClass"`
	JVMArgs   []string `json:"jvmArgs"`
	Classpath []string `json:"classpath"` // relative to .minecraft
}

// Install Fabric
func InstallFabric(w http.ResponseWriter, r *http.Request) {
	var req InstallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if !filepath.IsLocal(req.Instance) || filepath.Clean(req.Instance) == "." || req.LoaderVersion == "" {
		http.Error(w, "Invalid instance or loader version", http.StatusBadRequest)
		return
	}

	if err := install(req); err != nil {
		http.Error(w, "Fabric install failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, "Fabric installed successfully", nil)
}

func install(req InstallRequest) error {
	instanceDir := filepath.Join(instancesDir, req.Instance)
	configPath := filepath.Join(instanceDir, "instance.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	// A map keeps fields we don't know about
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}
	mcVersion, _ := config["version"].(string)
	if !filepath.IsLocal(mcVersion) {
		return fmt.Errorf("instance has no valid version")
	}

	gameDir := filepath.Join(instanceDir, ".minecraft")
	versionDir := filepath.Join(gameDir, "versions", mcVersion)
	if _, err := os.Stat(filepath.Join(versionDir, "launch.json")); err != nil {
		return fmt.Errorf("download Minecraft %s for this instance first", mcVersion)
	}

	var p profile
	endpoint := fmt.Sprintf("%s/v2/versions/loader/%s/%s/profile/json",
		API, url.PathEscape(mcVersion), url.PathEscape(req.LoaderVersion))
	if err := getJSON(endpoint, &p); err != nil {
		return err
	}
	if p.MainClass == "" {
		return fmt.Errorf("invalid Fabric profile")
	}

	out := fabricLaunch{MainClass: p.MainClass, JVMArgs: p.Arguments.JVM}
	for _, lib := range p.Libraries {
		path, err := mavenPath(lib.Name)
		if err != nil {
			return err
		}
		libURL := strings.TrimSuffix(lib.URL, "/") + "/" + path
		rel := filepath.Join("libraries", filepath.FromSlash(path))
		if err := download(libURL, filepath.Join(gameDir, rel), lib.SHA1); err != nil {
			return fmt.Errorf("%s: %w", lib.Name, err)
		}
		out.Classpath = append(out.Classpath, rel)
	}

	if err := os.MkdirAll(filepath.Join(gameDir, "mods"), 0755); err != nil {
		return err
	}
	if err := saveJSON(filepath.Join(versionDir, "fabric.json"), out); err != nil {
		return err
	}

	// Last, so a failed install leaves the instance as vanilla
	config["loader"] = "fabric"
	return saveJSON(configPath, config)
}

// mavenPath turns group:artifact:version[:classifier] into a repository path.
func mavenPath(name string) (string, error) {
	parts := strings.Split(name, ":")
	if len(parts) < 3 || len(parts) > 4 {
		return "", fmt.Errorf("invalid library name %q", name)
	}
	file := parts[1] + "-" + parts[2]
	if len(parts) == 4 {
		file += "-" + parts[3]
	}
	path := strings.ReplaceAll(parts[0], ".", "/") + "/" + parts[1] + "/" + parts[2] + "/" + file + ".jar"
	if !filepath.IsLocal(path) {
		return "", fmt.Errorf("invalid library name %q", name)
	}
	return path, nil
}

func get(u string) ([]byte, error) {
	resp, err := client.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
	}
	return io.ReadAll(resp.Body)
}

func getJSON(u string, v any) error {
	data, err := get(u)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func download(u, dest, wantSHA1 string) error {
	// Some entries have no hash, but Maven publishes one next to the jar
	if wantSHA1 == "" {
		data, err := get(u + ".sha1")
		if err != nil {
			return err
		}
		wantSHA1 = strings.TrimSpace(string(data))
	}

	data, err := get(u)
	if err != nil {
		return err
	}
	sum := sha1.Sum(data)
	if hex.EncodeToString(sum[:]) != wantSHA1 {
		return fmt.Errorf("SHA-1 verification failed")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0644)
}

func saveJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func writeJSON(w http.ResponseWriter, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"success": true, "message": message, "data": data})
}
