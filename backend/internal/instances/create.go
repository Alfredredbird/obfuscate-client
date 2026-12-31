package instances

import (
	"fmt"
	"log"
	"os"
)

func Create(name string, version string) {
	// Create a new directory for the instance
	fmt.Println("Creating instance:", name)
	err := os.Mkdir("../instances/"+name, 0755)

	if err != nil {
		log.Println("Error creating directory:", err)
	}
	// Create a JSON file with the instance details
	data := []byte(`{
    "name": "` + name + `",
    "version": "` + version + `"
	}`)

	json_error := os.WriteFile("../instances/"+name+"/instance.json", data, 0644)

	if json_error != nil {
		log.Fatal(json_error)
	}
}
