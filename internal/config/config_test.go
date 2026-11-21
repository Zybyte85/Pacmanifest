package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetConfigPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("could not get user home directory: %v", err)
	}

	got, err := GetConfigPath()
	if err != nil {
		t.Fatalf("GetConfigPath returned an error: %v", err)
	}

	want := filepath.Join(home, ".pacmanifest")
	if got != want {
		t.Errorf("GetConfigPath() = %q, want %q", got, want)
	}

	// Also verify the path ends with ".pacmanifest" so we don't accidentally
	// return something completely wrong
	if !strings.HasSuffix(got, ".pacmanifest") {
		t.Errorf("GetConfigPath() = %q, does not end with .pacmanifest", got)
	}
}
