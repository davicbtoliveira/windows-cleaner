package main

import (
	"os"
	"os/user"
	"fmt"
	"path/filepath"
)

func main() {
	u, err := user.Current()
	if err != nil {
		fmt.Errorf("Error to reach current User: %s\n", err)
	}

	homeDir := u.HomeDir
	appData := fmt.Sprintf("%s/AppData/Local/Temp", homeDir)
	tempDirs := []string{appData, "/mnt/c/Windows/Temp/", "/mnt/c/Windows/Prefetch/"}

	for _, dir := range tempDirs {
		files, err := os.ReadDir(dir)
		if err != nil {
			fmt.Errorf("ERROR: cannot read the given directory: %w", err)
		}

		for _, file := range files {
			fullPath := filepath.Join(dir, file.Name())

			err := os.RemoveAll(fullPath)
			if err != nil {
				fmt.Printf("Skipped (In Use/No Permission): %s\n", file.Name())
			} else {
				fmt.Printf("Deleted: %s\n", file.Name())
			}
		}
	}

	fmt.Printf("All tempfiles cleared")
}

