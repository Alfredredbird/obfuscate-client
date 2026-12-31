package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Settings struct {
	General struct {
		Language        string `json:"language"`
		Theme           string `json:"theme"`
		CloseToTray     bool   `json:"closeToTray"`
		CheckForUpdates bool   `json:"checkForUpdates"`
	} `json:"general"`

	Minecraft struct {
		DefaultVersion  string `json:"defaultVersion"`
		DefaultInstance string `json:"defaultInstance"`
		GameDirectory   string `json:"gameDirectory"`
		JavaPath        string `json:"javaPath"`

		Memory struct {
			Minimum int `json:"minimum"`
			Maximum int `json:"maximum"`
		} `json:"memory"`
	} `json:"minecraft"`

	Privacy struct {
		Telemetry    bool `json:"telemetry"`
		CrashReports bool `json:"crashReports"`
		Analytics    bool `json:"analytics"`
	} `json:"privacy"`

	Network struct {
		UseProxy     bool   `json:"useProxy"`
		ProxyAddress string `json:"proxyAddress"`
		ProxyPort    int    `json:"proxyPort"`
	} `json:"network"`

	Appearance struct {
		ShowConsole bool `json:"showConsole"`
		CompactMode bool `json:"compactMode"`
	} `json:"appearance"`
}

func load_config() Settings {
	configFile, err := os.ReadFile("../config/config.json")
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	var settings Settings

	err = json.Unmarshal(configFile, &settings)
	if err != nil {
		log.Fatalf("Error parsing config file: %v", err)
	}
	fmt.Println("Loaded configuration:", settings)
	return settings
}
