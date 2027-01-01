package downloads

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const ManifestURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

func GetManifest() (*VersionManifest, error) {
	resp, err := http.Get(ManifestURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest returned HTTP %d", resp.StatusCode)
	}

	var manifest VersionManifest

	err = json.NewDecoder(resp.Body).Decode(&manifest)
	if err != nil {
		return nil, err
	}

	return &manifest, nil
}
