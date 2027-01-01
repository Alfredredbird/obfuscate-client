package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/alfredredbird/obfuscate-client/backend/internal/api"
	"github.com/alfredredbird/obfuscate-client/backend/internal/config"
	"github.com/alfredredbird/obfuscate-client/backend/internal/functions"
	"github.com/alfredredbird/obfuscate-client/backend/internal/instances"
)

func health_check() {
	directories := []string{"../apps", "../backend", "../build", "../docs", "../instances", "../config"}
	for _, dir := range directories {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			log.Fatalf("Directory does not exist: %s", dir)
		}
	}

}

func load_config() config.Settings {
	configFile, err := os.ReadFile("../config/config.json")
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	var settings config.Settings

	err = json.Unmarshal(configFile, &settings)
	if err != nil {
		log.Fatalf("Error parsing config file: %v", err)
	}
	fmt.Println("Loaded configuration:", settings)
	return settings
}

func main() {

	// Perform health check
	health_check()
	// Load configuration
	load_config()
	// Load instances
	instances.Load_Instances()
	// Create a new instance (TESTING ONLY. U SHOULD BE ABLE TO MAKE INSTANCES FROM THE FRONTEND)
	// instances.Create("Survival", "1.21.11")

	fmt.Println("================================")
	fmt.Println("         OBFUSCATE")
	fmt.Println("   Minecraft Java Launcher")
	fmt.Println("================================")

	log.Println("Backend initialized successfully")
	// gets the mods metadata for the instance
	functions.GetMods("lol")
	// Delete the instance (TESTING ONLY. U SHOULD BE ABLE TO DELETE INSTANCES FROM THE FRONTEND)
	// instances.Delete("Survival")
	//starts api server
	api.StartServer()
}
