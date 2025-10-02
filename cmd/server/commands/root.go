package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	configPath string
	version    = "1.0.0"
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "estimation-service",
	Short: "Estimation Service - Track user segments with automatic expiration",
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&configPath, "config-path", "c", "config.yaml", "path to config directory, config file (default is ./config.yaml)")
}

// GetVersion returns the current version
func GetVersion() string {
	return version
}
