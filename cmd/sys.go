/*
Copyright © 2026 Obed
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// sysCmd represents the sys command
var sysCmd = &cobra.Command{
	Use:   "sys",
	Short: "System information and monitoring",
	Long: `Monitor and retrieve system metrics such as host info, CPU usage, 
memory availability, and disk statistics.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(sysCmd)
}
