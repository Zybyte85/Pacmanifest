package manifest

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zybyte85/mypm/internal/config"
)

type Package struct {
	Name    string
	Version string
	IsAUR   bool
}

// String returns the package in manifest line format, e.g. "aur:foo=1.2.3".
func (p Package) String() string {
	pkgLine := p.Name
	if p.IsAUR {
		pkgLine = "aur:" + pkgLine
	}
	if p.Version != "latest" {
		pkgLine += "=" + p.Version
	}
	return pkgLine
}

func AddPackage(pkg Package) error {
	configPath, err := config.GetConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(configPath, 0o755); err != nil {
		return fmt.Errorf("could not create config directory: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(configPath, "manifest.pkgs"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("could not open manifest: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(pkg.String() + "\n"); err != nil {
		return fmt.Errorf("could not write to manifest: %w", err)
	}

	return nil
}

func ParseInput(input string) Package {
	pkg := Package{}

	if strings.HasPrefix(input, "aur:") {
		pkg.IsAUR = true
		input = strings.TrimPrefix(input, "aur:")
	}

	var found bool
	pkg.Name, pkg.Version, found = strings.Cut(input, "=")

	if !found {
		pkg.Version = "latest"
	}

	return pkg
}

func ParseManifest(manifestPath string) ([]Package, error) {
	pkgs := []Package{}

	f, err := os.Open(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("could not open manifest: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Text() == "" || strings.HasPrefix(scanner.Text(), "#") {
			continue
		}
		pkgs = append(pkgs, ParseInput(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("could not read manifest: %w", err)
	}

	return pkgs, nil
}

func SaveManifestVersion(pkgs []Package) error {
	var sb strings.Builder

	for _, pkg := range pkgs {
		sb.WriteString(pkg.String())
		sb.WriteByte('\n')
	}

	configPath, err := config.GetConfigPath()
	if err != nil {
		return err
	}

	err = os.WriteFile(filepath.Join(configPath, "last_sync.pkgs"), []byte(sb.String()), 0644)
	if err != nil {
		return fmt.Errorf("could not write sync file: %w", err)
	}

	return nil
}
