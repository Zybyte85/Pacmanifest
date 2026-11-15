package config

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not get user home directory: %w", err)
	}
	return filepath.Join(home, ".pacmanifest"), nil
}
