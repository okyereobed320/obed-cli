/*
Copyright © 2026 Obed
*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Updates the server's packages",
	Long: `Updates the server's package list and upgrades installed packages using "sudo apt update && sudo apt upgrade -y".`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("--- Updating Server Packages ---")

		// First, run apt update
		fmt.Println("Running: sudo apt update")
		update := exec.Command("sudo", "apt", "update")
		update.Stdout = os.Stdout
		update.Stderr = os.Stderr
		if err := update.Run(); err != nil {
			fmt.Printf("Error running apt update: %s\n", err)
			return
		}

		// Then, run apt upgrade
		fmt.Println("\nRunning: sudo apt upgrade -y")
		upgrade := exec.Command("sudo", "apt", "upgrade", "-y")
		upgrade.Stdout = os.Stdout
		upgrade.Stderr = os.Stderr
		if err := upgrade.Run(); err != nil {
			fmt.Printf("Error running apt upgrade: %s\n", err)
			return
		}

		fmt.Println("\n--- Server update complete ---")
	},
}

func init() {
	serverCmd.AddCommand(updateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// updateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// updateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
