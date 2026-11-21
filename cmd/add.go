// Package cmd
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Zybyte85/mypm/internal/config"
	"github.com/Zybyte85/mypm/internal/manifest"
	"github.com/spf13/cobra"
)

var addSync bool

// addCmd represents the install command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Adds the specified package to the manifest",
	Args:  cobra.MinimumNArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return add(args[0])
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// installCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// installCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	addCmd.Flags().BoolVarP(&addSync, "sync", "s", false, "Sync the manifest after adding")
}

func add(input string) error {
	pkg := manifest.ParseInput(input)

	configPath, err := config.GetConfigPath()
	if err != nil {
		return err
	}

	pkgs, err := manifest.ParseManifest(filepath.Join(configPath, "manifest.pkgs"))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		// Manifest doesn't exist yet
		pkgs = []manifest.Package{}
	}

	if i := slices.IndexFunc(pkgs, func(p manifest.Package) bool {
		return p.Name == pkg.Name
	}); i != -1 {
		return fmt.Errorf("package %q is already in the manifest (as %q)", pkg.Name, pkgs[i])
	}

	manifestPath := filepath.Join(configPath, "manifest.pkgs")

	err = manifest.AddPackage(pkg, manifestPath)
	if err != nil {
		return fmt.Errorf("could not add '%s' to manifest: %v", pkg.Name, err)
	}

	fmt.Printf("Added '%s' to manifest. Run 'pacmanifest sync' to install.\n", pkg.Name)

	if addSync {
		if err := Sync(); err != nil {
			return err
		}
	}

	return nil
}
