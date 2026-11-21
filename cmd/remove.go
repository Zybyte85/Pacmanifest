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
		configPath, err := config.GetConfigPath()
		if err != nil {
			return err
		}
		manifestPath := filepath.Join(configPath, "manifest.pkgs")
		return remove(args[0], manifestPath)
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
	removeCmd.Flags().BoolVarP(&removeSync, "sync", "s", false, "Sync the manifest after removing")
}

func remove(input string, manifestPath string) error {
	pkg := manifest.ParseInput(input)

	f, err := os.Open(manifestPath)
	if err != nil {
		return fmt.Errorf("could not open file: %w", err)
	}
	defer f.Close()

	var lines []string
	found := false
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip blank lines and comments
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			lines = append(lines, line)
			continue
		}

		if manifest.ParseInput(trimmed).Name == pkg.Name {
			found = true
			continue // skip this line
		}

		lines = append(lines, line)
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

	err = os.WriteFile(manifestPath, []byte(sb.String()), 0o644)
	if err != nil {
		return fmt.Errorf("could not write manifest: %w", err)
	}

	fmt.Printf("Removed '%s' from manifest.\n", pkg.Name)

	if removeSync {
		if err := Sync(); err != nil {
			return err
		}
	}

	return nil
}
