package cmd

import (
	"testing"

	"github.com/Zybyte85/mypm/internal/manifest"
)

// Check that it finds removed packages that were in the last sync
func TestFindRemovedPkgs(t *testing.T) {
	current := []manifest.Package{
		{Name: "git", Version: "latest", IsAUR: false},
		{Name: "vim", Version: "latest", IsAUR: false},
	}
	lastSync := []manifest.Package{
		{Name: "git", Version: "latest", IsAUR: false},
		{Name: "vim", Version: "latest", IsAUR: false},
		{Name: "cowsay", Version: "3.8.2", IsAUR: false},
		{Name: "htop", Version: "latest", IsAUR: false},
	}

	got := findRemovedPkgs(current, lastSync)

	want := []string{"cowsay", "htop"}
	if len(got) != len(want) {
		t.Fatalf("findRemovedPkgs returned %d packages, want %d", len(got), len(want))
	}

	for i, w := range want {
		if got[i] != w {
			t.Errorf("removed package %d = %q, want %q", i, got[i], w)
		}
	}
}

// Check that result is empty when nothing was changed
func TestFindRemovedPkgsNoChanges(t *testing.T) {
	current := []manifest.Package{
		{Name: "git", Version: "latest", IsAUR: false},
		{Name: "vim", Version: "latest", IsAUR: false},
	}
	lastSync := []manifest.Package{
		{Name: "git", Version: "latest", IsAUR: false},
		{Name: "vim", Version: "latest", IsAUR: false},
	}

	got := findRemovedPkgs(current, lastSync)

	if len(got) != 0 {
		t.Errorf("findRemovedPkgs returned %d packages, want 0", len(got))
	}
}

// Check that nothing is removed if there is no previous sync
func TestFindRemovedPkgsEmptyLastSync(t *testing.T) {
	current := []manifest.Package{
		{Name: "git", Version: "latest", IsAUR: false},
	}

	got := findRemovedPkgs(current, nil)

	if len(got) != 0 {
		t.Errorf("findRemovedPkgs returned %d packages, want 0", len(got))
	}
}
