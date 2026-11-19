/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zybyte85/mypm/internal/config"
	"github.com/Zybyte85/mypm/internal/manifest"
	"github.com/spf13/cobra"
)

var removeSync bool

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Removes the specified package from the manifest",

	RunE: func(cmd *cobra.Command, args []string) error {
		return remove(args[0])
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// removeCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// removeCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	addCmd.Flags().BoolVarP(&removeSync, "sync", "s", false, "Sync the manifest after adding")
}

func remove(input string) error {
	pkg := manifest.ParseInput(input)

	configPath, err := config.GetConfigPath()
	if err != nil {
		return err
	}

	manifestPath := filepath.Join(configPath, "manifest.pkgs")

	f, err := os.Open(filepath.Join(configPath, "manifest.pkgs"))
	if err != nil {
		return fmt.Errorf("could not open file: %w", err)
	}
	defer f.Close()

	var lines []string
	found := false
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		// Format name string
		linePkgName := strings.TrimSpace(manifest.ParseInput(scanner.Text()).Name)

		// Check if it's the package, and make sure it's not empty or a comment
		if linePkgName == pkg.Name && linePkgName != "" && !strings.HasPrefix(linePkgName, "#") {
			found = true
		} else {
			lines = append(lines, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("could not read manifest: %w", err)
	}

	if !found {
		return fmt.Errorf("package %q not in manifest", pkg.Name)
	}

	// Rewrite file
	var sb strings.Builder
	for i, line := range lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(line)
	}
	sb.WriteByte('\n')

	err = os.WriteFile(manifestPath, []byte(sb.String()), 0o664)
	if err != nil {
		return fmt.Errorf("could not write manifest: %w", err)
	}

	return nil
}
