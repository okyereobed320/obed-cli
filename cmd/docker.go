/*
Copyright © 2026 Obed
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// dockerCmd represents the docker command
var dockerCmd = &cobra.Command{
	Use:   "docker",
	Short: "Docker container management",
	Long: `Manage and interact with Docker containers. Commands include listing 
running containers, starting, stopping, and viewing logs.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(dockerCmd)
}
