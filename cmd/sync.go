/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/Zybyte85/mypm/internal/config"
	"github.com/Zybyte85/mypm/internal/manifest"
	"github.com/spf13/cobra"
)

var aurHelper string
var noConfirm bool
var force bool

// syncCmd represents the sync command
var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Reads the manifest and applies changes",
	Run: func(cmd *cobra.Command, args []string) {
		Sync()
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// syncCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// syncCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	syncCmd.Flags().StringVarP(&aurHelper, "aur-helper", "a", "yay", "AUR helper to use")
	syncCmd.Flags().BoolVarP(&force, "force", "f", false, "Re-apply the manifest even if nothing changed since the last sync")
	syncCmd.Flags().BoolVar(&noConfirm, "noconfirm", false, "Do not ask for confirmation before applying changes")
}

func Sync() {
	manifestPath := filepath.Join(config.GetConfigPath(), "manifest.pkgs")
	lastSyncPath := filepath.Join(config.GetConfigPath(), "last_sync.pkgs")

	// Check if the mainfest exists
	_, err := os.Stat(manifestPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("manifest does not exist: create one manually or run 'pacmanifest add <package>'")
		return
	} else if err != nil {
		fmt.Printf("error checking path: %v\n", err)
		return
	}

	addedPkgs, err := manifest.ParseManifest(manifestPath)
	if err != nil {
		fmt.Println(err)
		return
	}

	// If sync file is missing, it usually means this is a fresh install
	var lastSyncPkgs []manifest.Package
	if _, err := os.Stat(lastSyncPath); errors.Is(err, os.ErrNotExist) {
		lastSyncPkgs = []manifest.Package{}
	} else if err != nil {
		fmt.Printf("error checking path: %v\n", err)
		return
	} else {
		lastSyncPkgs, err = manifest.ParseManifest(lastSyncPath)
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	// If nothing changed since last sync don't prompt
	if !force && slices.Equal(addedPkgs, lastSyncPkgs) {
		fmt.Println("Manifest already is up to date.")
		return
	}

	removedPkgs := findRemovedPkgs(addedPkgs, lastSyncPkgs)

	if !confirmPromptDiff(addedPkgs, removedPkgs, noConfirm) {
		fmt.Println("Aborted.")
		return
	}

	// Refresh databases
	if err := syncRepos(); err != nil {
		fmt.Println(err)
		return
	}

	if len(removedPkgs) > 0 {
		err := uninstallPackages(removedPkgs)
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	if len(addedPkgs) > 0 {
		err = installFromManifest() // pass parsed packages
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	// Only record the new state once everything succeeded
	if err := manifest.SaveManifestVersion(addedPkgs); err != nil {
		fmt.Printf("Warning: could not save manifest: %v\n", err)
	}

}

func confirmPromptDiff(addedPkgs []manifest.Package, removedPkgs []string, noConfirm bool) bool {
	fmt.Println("The following changes will be applied:")
	for _, pkg := range addedPkgs {
		fmt.Printf("  + %s", pkg.Name)
		if pkg.Version != "latest" {
			fmt.Printf(" (%s)", pkg.Version)
		}
		fmt.Println()
	}
	for _, pkg := range removedPkgs {
		fmt.Println("  -", pkg)
	}

	if noConfirm {
		return true
	}

	var confirm string
	fmt.Print("Do you want to continue? [Y/n]: ")
	fmt.Scanln(&confirm)

	confirm = strings.TrimSpace(strings.ToLower(confirm))

	// Default to "y" if no input is provided
	return confirm == "" || confirm == "y" || confirm == "yes"
}

func installFromManifest() error {
	var pacmanPkgs []string
	var aurPkgs []string
	var archivePkgs []manifest.Package

	manifestPath := filepath.Join(config.GetConfigPath(), "manifest.pkgs")
	pkgs, err := manifest.ParseManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("could not parse manifest: %v", err)
	}
	for _, pkg := range pkgs {
		var latestVersion string

		if pkg.Version != "latest" {
			latestVersion, err = seeLatestVersionOfPackage(pkg.Name)

			if err != nil {
				return fmt.Errorf("could not see latest version of package %s: %v", pkg.Name, err)
			}
		}

		if pkg.IsAUR {
			// If the package is an AUR package, use the AUR helper to install
			aurPkgs = append(aurPkgs, pkg.Name)

		} else if pkg.Version == "latest" || pkg.Version == latestVersion {
			// Not AUR, and latest version, so install normally
			pacmanPkgs = append(pacmanPkgs, pkg.Name)
		} else {
			// Not AUR, and specific version, so install from archive
			archivePkgs = append(archivePkgs, pkg)
		}
	}
	if err := runInstallCommand(pacmanPkgs, "pacman", []string{"-S", "--noconfirm", "--needed"}, true); err != nil {
		return err
	}
	if err := runInstallCommand(aurPkgs, aurHelper, []string{"-S", "--noconfirm", "--needed"}, false); err != nil {
		return err
	}
	if err := archiveInstall(archivePkgs); err != nil {
		return err
	}

	return nil
}

func seeLatestVersionOfPackage(pkgName string) (string, error) {
	cmd := exec.Command("pacman", "-Si", pkgName)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("Failed to get latest package version: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	_, versionStr, _ := strings.Cut(lines[2], ": ")
	// Split the version string to remove the release number
	latestVersion, _, _ := strings.Cut(versionStr, "-")

	return string(latestVersion), nil
}

func runInstallCommand(pkgs []string, command string, args []string, sudo bool) error {
	if len(pkgs) == 0 {
		// Nothing to install
		return nil
	}

	// Build the argument list for the package manager
	args = append(args, pkgs...)

	var cmd *exec.Cmd
	if sudo {
		cmd = exec.Command("sudo", append([]string{command}, args...)...)
	} else {
		cmd = exec.Command(command, args...)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Running: %s\n", strings.Join(cmd.Args, " "))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("could not install %s with %s: %w", strings.Join(pkgs, ", "), command, err)
	}
	return nil
}

func archiveInstall(pkgs []manifest.Package) error {
	if len(pkgs) == 0 {
		// Nothing to install
		return nil
	}

	var architectureStr string
	switch runtime.GOARCH {
	case "amd64":
		architectureStr = "x86_64"
	case "arm64":
		architectureStr = "aarch64"
	default:
		architectureStr = "x86_64" // Fallback to x86_64
	}

	var filePaths []string
	cachePath := filepath.Join(config.GetConfigPath(), "cache")

	for _, pkg := range pkgs {
		// Fetch archive list to find package release number
		fmt.Printf("Downloading %s from archive\n", pkg.Name)
		baseUrl := fmt.Sprintf("https://archive.archlinux.org/packages/%s/%s", pkg.Name[:1], pkg.Name)

		resp, err := http.Get(baseUrl)
		if err != nil {
			return fmt.Errorf("Error fetching directory for %s: %v", pkg.Name, err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("Package %s not found on archive (Status: %s)", pkg.Name, resp.Status)
		}

		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("Error reading response body for %s: %v", pkg.Name, err)
		}
		htmlContent := string(bodyBytes)

		pattern := fmt.Sprintf(`%s-%s-([a-zA-Z0-9.]+)-(?:%s|any)\.pkg\.tar\.zst`,
			regexp.QuoteMeta(pkg.Name),
			regexp.QuoteMeta(pkg.Version),
			architectureStr,
		)
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(htmlContent)

		if len(matches) < 2 {
			fmt.Printf("Could not find a matching archive file for %s version %s\n", pkg.Name, pkg.Version)
			continue
		}

		// pkgrel := matches[1]
		exactFileName := matches[0]

		filePath := filepath.Join(cachePath, exactFileName)
		filePaths = append(filePaths, filePath)

		downloadUrl := fmt.Sprintf("%s/%s", baseUrl, exactFileName)

		err = os.MkdirAll(cachePath, 0o755)
		if err != nil {
			return fmt.Errorf("Error creating cache directory: %v", err)
		}

		if err := downloadFile(downloadUrl, filePath); err != nil {
			return err
		}
	}

	if err := runInstallCommand(filePaths, "pacman", []string{"-U", "--noconfirm", "--needed"}, true); err != nil {
		return err
	}

	for _, filePath := range filePaths {
		os.Remove(filePath)
	}

	return nil
}

func uninstallPackages(pkgs []string) error {
	return runInstallCommand(pkgs, "pacman", []string{"-Rns", "--noconfirm"}, true)
}

func findRemovedPkgs(currentPkgs, lastSyncPkgs []manifest.Package) []string {
	var removedPkgs []string

	// Find differences between currentPkgs and lastSyncPkgs
	mb := make(map[string]struct{})
	for _, pkg := range currentPkgs {
		mb[pkg.Name] = struct{}{}
	}
	for _, pkg := range lastSyncPkgs {
		if _, found := mb[pkg.Name]; !found {
			removedPkgs = append(removedPkgs, pkg.Name)
		}
	}

	return removedPkgs
}

func downloadFile(url, dest string) error {
	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("Error creating file: %v", err)
	}
	defer out.Close()

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error downloading file: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Failed to download file (Status: %d)", resp.StatusCode)
	}

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("Error saving file: %v", err)
	}

	return nil
}

func syncRepos() error {
	cmd := exec.Command("sudo", "pacman", "-Sy")

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("could not sync repositories: %v", err)
	}

	return nil
}
