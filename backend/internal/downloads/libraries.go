package downloads

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Library struct {
	Downloads struct {
		Artifact *struct {
			Path string `json:"path"`
			SHA1 string `json:"sha1"`
			URL  string `json:"url"`
		} `json:"artifact"`
	} `json:"downloads"`
	Rules []struct {
		Action string `json:"action"`
		OS     *struct {
			Name string `json:"name"`
		} `json:"os"`
	} `json:"rules"`
}

// allowed applies Mojang's OS rules: the last matching rule wins.
func (l Library) allowed() bool {
	if len(l.Rules) == 0 {
		return true
	}
	osName := runtime.GOOS
	if osName == "darwin" {
		osName = "osx"
	}
	ok := false
	for _, r := range l.Rules {
		if r.OS == nil || r.OS.Name == osName {
			ok = r.Action == "allow"
		}
	}
	return ok
}

// LaunchInfo is saved next to client.jar for the launcher to read.
type LaunchInfo struct {
	Classpath   []string `json:"classpath"` // relative to .minecraft
	AssetIndex  string   `json:"assetIndex"`
	VersionType string   `json:"versionType"`
}

// DownloadLibraries gets every library for this OS and writes launch.json.
func DownloadLibraries(metadata *VersionMetadata, gameDir string) error {
	info := LaunchInfo{AssetIndex: metadata.AssetIndex.ID, VersionType: metadata.Type}

	for _, lib := range metadata.Libraries {
		a := lib.Downloads.Artifact
		if a == nil || !lib.allowed() {
			continue
		}
		rel := filepath.Join("libraries", filepath.FromSlash(a.Path))
		if !filepath.IsLocal(rel) {
			return fmt.Errorf("invalid library path %q", a.Path)
		}
		if err := downloadVerified(a.URL, filepath.Join(gameDir, rel), a.SHA1); err != nil {
			return fmt.Errorf("library %s: %w", a.Path, err)
		}
		info.Classpath = append(info.Classpath, rel)
	}

	versionDir := filepath.Join("versions", metadata.ID)
	info.Classpath = append(info.Classpath, filepath.Join(versionDir, "client.jar"))

	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(gameDir, versionDir, "launch.json"), data, 0644)
}
