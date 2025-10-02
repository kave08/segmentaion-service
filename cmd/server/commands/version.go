package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Long:  `Display the current version of the Estimation Service.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Estimation Service v%s\n", GetVersion())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
