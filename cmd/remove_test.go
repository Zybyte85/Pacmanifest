package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.pkgs")

	// Sample test file with comments and different package types
	content := `# My packages
git

# AUR package
aur:spotify

# Pinned version
cowsay=3.8.2
`

	if err := os.WriteFile(manifestPath, []byte(content), 0o644); err != nil {
		t.Fatalf("could not write test manifest: %v", err)
	}

	// Normal package
	err := remove("git", manifestPath)
	if err != nil {
		t.Fatalf("remove returned an error: %v", err)
	}

	// AUR package
	err = remove("spotify", manifestPath)
	if err != nil {
		t.Fatalf("remove returned an error: %v", err)
	}

	// Pinned version
	err = remove("cowsay", manifestPath)
	if err != nil {
		t.Fatalf("remove returned an error: %v", err)
	}

	// Missing package
	err = remove("firefox", manifestPath)
	if err == nil {
		t.Fatalf("expected an error when removing a missing package, got nil")
	}
}
