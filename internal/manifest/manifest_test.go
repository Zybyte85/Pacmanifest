package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Package
	}{
		{
			name:  "plain package, latest version",
			input: "git",
			want: Package{
				Name:    "git",
				Version: "latest",
				IsAUR:   false,
			},
		},
		{
			name:  "AUR package, latest version",
			input: "aur:spotify",
			want: Package{
				Name:    "spotify",
				Version: "latest",
				IsAUR:   true,
			},
		},
		{
			name:  "pinned version",
			input: "cowsay=3.8.2",
			want: Package{
				Name:    "cowsay",
				Version: "3.8.2",
				IsAUR:   false,
			},
		},
		{
			name:  "AUR package with pinned version",
			input: "aur:foo=1.2.3",
			want: Package{
				Name:    "foo",
				Version: "1.2.3",
				IsAUR:   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseInput(tt.input)

			// Compare each field individually so the error message tells us
			// exactly which field mismatched
			if got.Name != tt.want.Name {
				t.Errorf("ParseInput(%q).Name = %q, want %q", tt.input, got.Name, tt.want.Name)
			}
			if got.Version != tt.want.Version {
				t.Errorf("ParseInput(%q).Version = %q, want %q", tt.input, got.Version, tt.want.Version)
			}
			if got.IsAUR != tt.want.IsAUR {
				t.Errorf("ParseInput(%q).IsAUR = %v, want %v", tt.input, got.IsAUR, tt.want.IsAUR)
			}
		})
	}
}

// PackageString turns a package into a manifest
// line (the inverse of ParseInput)
func TestPackageString(t *testing.T) {
	tests := []struct {
		name string
		pkg  Package
		want string
	}{
		{
			name: "plain package",
			pkg:  Package{Name: "git", Version: "latest", IsAUR: false},
			want: "git",
		},
		{
			name: "AUR package",
			pkg:  Package{Name: "spotify", Version: "latest", IsAUR: true},
			want: "aur:spotify",
		},
		{
			name: "pinned version",
			pkg:  Package{Name: "cowsay", Version: "3.8.2", IsAUR: false},
			want: "cowsay=3.8.2",
		},
		{
			name: "AUR with pinned version",
			pkg:  Package{Name: "foo", Version: "1.2.3", IsAUR: true},
			want: "aur:foo=1.2.3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pkg.String()
			if got != tt.want {
				t.Errorf("Package.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseManifest(t *testing.T) {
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

	pkgs, err := ParseManifest(manifestPath)
	if err != nil {
		t.Fatalf("ParseManifest returned an error: %v", err)
	}

	if len(pkgs) != 3 {
		t.Fatalf("ParseManifest returned %d packages, want 3", len(pkgs))
	}

	// Verify each package was parsed correctly
	expected := []Package{
		{Name: "git", Version: "latest", IsAUR: false},
		{Name: "spotify", Version: "latest", IsAUR: true},
		{Name: "cowsay", Version: "3.8.2", IsAUR: false},
	}
	for i, want := range expected {
		if pkgs[i] != want {
			t.Errorf("package %d = %+v, want %+v", i, pkgs[i], want)
		}
	}
}

// Test an empty manifest file
func TestParseManifestEmpty(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.pkgs")

	// An empty file
	if err := os.WriteFile(manifestPath, []byte(""), 0o644); err != nil {
		t.Fatalf("could not write test manifest: %v", err)
	}

	pkgs, err := ParseManifest(manifestPath)
	if err != nil {
		t.Fatalf("ParseManifest returned an error: %v", err)
	}

	if len(pkgs) != 0 {
		t.Errorf("ParseManifest returned %d packages, want 0", len(pkgs))
	}
}

// Checks that ParseManifest returns an error when
// the file does not exist
func TestParseManifestMissing(t *testing.T) {
	_, err := ParseManifest(filepath.Join(t.TempDir(), "does-not-exist.pkgs"))
	if err == nil {
		t.Error("ParseManifest on missing file returned nil error, want an error")
	}
}

// Check AddPackage works and it can be read back
func TestAddPackage(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.pkgs")

	// Add two packages one at a time
	pkg1 := Package{Name: "git", Version: "latest", IsAUR: false}
	if err := AddPackage(pkg1, manifestPath); err != nil {
		t.Fatalf("AddPackage returned an error: %v", err)
	}

	pkg2 := Package{Name: "aur:spotify", Version: "latest", IsAUR: true}
	if err := AddPackage(pkg2, manifestPath); err != nil {
		t.Fatalf("AddPackage returned an error: %v", err)
	}

	// Read the file back and verify both packages are there
	pkgs, err := ParseManifest(manifestPath)
	if err != nil {
		t.Fatalf("ParseManifest returned an error: %v", err)
	}

	if len(pkgs) != 2 {
		t.Fatalf("expected 2 packages after adding, got %d", len(pkgs))
	}

	if pkgs[0] != pkg1 {
		t.Errorf("first package = %+v, want %+v", pkgs[0], pkg1)
	}
	if pkgs[1] != pkg2 {
		t.Errorf("second package = %+v, want %+v", pkgs[1], pkg2)
	}
}

// Check that ParseInput and String mirror each other
func TestParseInputAndStringAreInverses(t *testing.T) {
	inputs := []string{
		"git",
		"vim",
		"aur:spotify",
		"aur:yay",
		"cowsay=3.8.2",
		"firefox=128.0",
		"aur:google-chrome=131.0.0",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			pkg := ParseInput(input)
			got := pkg.String()
			if got != input {
				t.Errorf("ParseInput(%q).String() = %q, want %q (round-trip failed)", input, got, input)
			}
		})
	}
}
