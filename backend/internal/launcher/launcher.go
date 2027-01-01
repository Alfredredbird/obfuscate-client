package launcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Instance struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Loader      string `json:"loader"`
	Path        string `json:"path"`
	MainClass   string `json:"mainClass"`
	JavaVersion int    `json:"javaVersion"`

	Memory struct {
		Minimum int `json:"minimum"`
		Maximum int `json:"maximum"`
	} `json:"memory"`
}

func Launcher(instanceDir string) error {
	fmt.Println("HI")
	// Find instance.json
	configPath := filepath.Join(instanceDir, "instance.json")
	fmt.Println("Config path:", configPath)
	// Read JSON
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read instance: %w", err)
	}

	// Parse JSON
	var instance Instance

	err = json.Unmarshal(data, &instance)
	if err != nil {
		return fmt.Errorf("failed to parse instance: %w", err)
	}
	fmt.Println("INstance shi")
	// Display instance information
	fmt.Println("Launching Minecraft...")
	fmt.Println("Instance:", instance.Name)
	fmt.Println("Version:", instance.Version)
	fmt.Println("Loader:", instance.Loader)

	// Absolute, because Java runs from inside this folder
	gameDir, err := filepath.Abs(filepath.Join(instanceDir, ".minecraft"))
	if err != nil {
		return err
	}

	// Written by the downloader
	data, err = os.ReadFile(filepath.Join(gameDir, "versions", instance.Version, "launch.json"))
	if err != nil {
		return fmt.Errorf("failed to read launch info (download the version again): %w", err)
	}
	var info struct {
		Classpath   []string `json:"classpath"`
		AssetIndex  string   `json:"assetIndex"`
		VersionType string   `json:"versionType"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return fmt.Errorf("failed to parse launch info: %w", err)
	}

	mainClass := instance.MainClass
	var loaderArgs []string
	if instance.Loader == "fabric" {
		data, err = os.ReadFile(filepath.Join(gameDir, "versions", instance.Version, "fabric.json"))
		if err != nil {
			return fmt.Errorf("failed to read Fabric info (install Fabric again): %w", err)
		}
		var fabric struct {
			MainClass string   `json:"mainClass"`
			JVMArgs   []string `json:"jvmArgs"`
			Classpath []string `json:"classpath"`
		}
		if err := json.Unmarshal(data, &fabric); err != nil {
			return fmt.Errorf("failed to parse Fabric info: %w", err)
		}
		mainClass, loaderArgs = fabric.MainClass, fabric.JVMArgs
		info.Classpath = append(fabric.Classpath, info.Classpath...)
	}

	classpath := make([]string, len(info.Classpath))
	for i, p := range info.Classpath {
		classpath[i] = filepath.Join(gameDir, p)
	}

	// JVM options go before the main class, game options after it
	args := []string{
		fmt.Sprintf("-Xms%dM", instance.Memory.Minimum),
		fmt.Sprintf("-Xmx%dM", instance.Memory.Maximum),
	}
	if runtime.GOOS == "darwin" {
		args = append(args, "-XstartOnFirstThread")
	}
	args = append(args, loaderArgs...)
	args = append(args,
		"-cp", strings.Join(classpath, string(os.PathListSeparator)),
		mainClass,

		"--version", instance.Version,
		"--versionType", info.VersionType,
		"--gameDir", gameDir,
		"--assetsDir", filepath.Join(gameDir, "assets"),
		"--assetIndex", info.AssetIndex,

		// Placeholder account for local testing.
		// Replace with values from Microsoft sign-in.
		"--username", "Player",
		"--uuid", "00000000000000000000000000000000",
		"--accessToken", "0",
	)

	// Start Java
	cmd := exec.Command("java", args...)

	// Set working directory
	cmd.Dir = gameDir

	// Forward console output
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Println("Starting Java...")

	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start Java: %w", err)
	}

	fmt.Println("Minecraft process started!")
	fmt.Println("PID:", cmd.Process.Pid)

	// Reap the process and log crashes without blocking the request
	go func() {
		if err := cmd.Wait(); err != nil {
			fmt.Println("Minecraft exited:", err)
		}
	}()

	return nil
}

type LaunchInstanceRequest struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Loader     string `json:"loader"`
	InstallDir string `json:"instance_location"`
}

func Launch(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request LaunchInstanceRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Println("Received launch request:", request.Name)

	// Show current working directory
	wd, err := os.Getwd()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println("Working directory:", wd)

	// Build instance path
	instancePath := filepath.Join("../instances", request.InstallDir)

	// Convert to absolute path
	instancePath, err = filepath.Abs(instancePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println("Instance directory:", instancePath)

	// Launch instance
	err = Launcher(instancePath)
	if err != nil {
		fmt.Println("LAUNCH ERROR:", err)
		http.Error(w, "Failed to launch: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JSON
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Instance launched successfully",
		"name":    request.Name,
	})
}
