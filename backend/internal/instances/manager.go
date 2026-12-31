package instances

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func Load_Instances() ([]Instance, error) {

	var instancesList []Instance

	instancesDir := "../instances"

	entries, err := os.ReadDir(instancesDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {

		if !entry.IsDir() {
			continue
		}

		instancePath := filepath.Join(instancesDir, entry.Name())

		configPath := filepath.Join(instancePath, "instance.json")

		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to read instance %s: %w",
				entry.Name(),
				err,
			)
		}

		var instance Instance

		err = json.Unmarshal(data, &instance)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to parse instance %s: %w",
				entry.Name(),
				err,
			)
		}

		instance.Path = instancePath

		instancesList = append(instancesList, instance)
	}

	return instancesList, nil
}
