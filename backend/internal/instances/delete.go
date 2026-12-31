package instances

import (
	"fmt"
	"os"
	"path/filepath"
)

func Delete(name string) error {
	dir := filepath.Join("../instances", name)

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("instance does not exist: %s", name)
	}

	err := os.RemoveAll(dir)
	if err != nil {
		return err
	}

	fmt.Println("Deleted instance:", name)
	return nil
}
