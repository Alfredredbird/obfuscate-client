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
	"sync"
	"time"
)

const (
	resourcesURL = "https://resources.download.minecraft.net"
	assetWorkers = 16
)

var assetClient = &http.Client{Timeout: 5 * time.Minute}

type AssetObject struct {
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

type AssetIndex struct {
	Objects        map[string]AssetObject `json:"objects"`
	Virtual        bool                   `json:"virtual"`          // legacy versions
	MapToResources bool                   `json:"map_to_resources"` // very old versions
}

// DownloadAssets downloads the asset index and every object it lists.
// gameDir is the instance's .minecraft folder.
func DownloadAssets(metadata *VersionMetadata, gameDir string) error {
	info := metadata.AssetIndex
	if info.URL == "" || !filepath.IsLocal(info.ID) {
		return fmt.Errorf("asset index info missing or invalid")
	}

	assetsDir := filepath.Join(gameDir, "assets")
	indexPath := filepath.Join(assetsDir, "indexes", info.ID+".json")
	if err := downloadVerified(info.URL, indexPath, info.SHA1); err != nil {
		return fmt.Errorf("asset index: %w", err)
	}

	data, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	var index AssetIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return fmt.Errorf("parsing asset index: %w", err)
	}

	// Several names can share one hash, so download each hash only once.
	unique := make(map[string]bool)
	for name, obj := range index.Objects {
		if len(obj.Hash) != 40 || !filepath.IsLocal(obj.Hash) || !filepath.IsLocal(name) {
			return fmt.Errorf("invalid asset entry %q", name)
		}
		unique[obj.Hash] = true
	}

	fmt.Printf("Downloading %d assets...\n", len(unique))

	jobs := make(chan string)
	var wg sync.WaitGroup
	var once sync.Once
	var firstErr error

	for i := 0; i < assetWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for hash := range jobs {
				url := resourcesURL + "/" + hash[:2] + "/" + hash
				if err := downloadVerified(url, objectPath(assetsDir, hash), hash); err != nil {
					once.Do(func() { firstErr = fmt.Errorf("asset %s: %w", hash, err) })
				}
			}
		}()
	}
	for hash := range unique {
		jobs <- hash
	}
	close(jobs)
	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	// Old versions look assets up by name instead of by hash.
	var namedDir string
	switch {
	case index.MapToResources:
		namedDir = filepath.Join(gameDir, "resources")
	case index.Virtual:
		namedDir = filepath.Join(assetsDir, "virtual", info.ID)
	default:
		return nil
	}
	for name, obj := range index.Objects {
		if err := copyFile(objectPath(assetsDir, obj.Hash), filepath.Join(namedDir, filepath.FromSlash(name))); err != nil {
			return fmt.Errorf("copying %s: %w", name, err)
		}
	}
	return nil
}

func objectPath(assetsDir, hash string) string {
	return filepath.Join(assetsDir, "objects", hash[:2], hash)
}

func fileSHA1(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// downloadVerified skips files that are already correct, so reruns resume.
func downloadVerified(url, dest, wantSHA1 string) error {
	if got, err := fileSHA1(dest); err == nil && got == wantSHA1 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}

	resp, err := assetClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), "*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // does nothing after a successful rename

	h := sha1.New()
	_, err = io.Copy(io.MultiWriter(tmp, h), resp.Body)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != wantSHA1 {
		return fmt.Errorf("SHA-1 verification failed")
	}
	return os.Rename(tmp.Name(), dest)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}
