/*
Copyright © 2026 Obed
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Server management and maintenance",
	Long: `Basic server management tools for updating packages, rebooting the 
system, and cleaning up temporary files.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
}
