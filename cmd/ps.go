/*
Copyright © 2026 Obed
*/
package cmd

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

// psCmd represents the ps command
var psCmd = &cobra.Command{
	Use:   "ps",
	Short: "Lists running Docker containers",
	Long: `Lists running Docker containers by running the "docker ps" command.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Check if docker is installed
		_, err := exec.LookPath("docker")
		if err != nil {
			fmt.Println("Error: Docker is not installed or not in PATH.")
			return
		}

		// Run docker ps
		out, err := exec.Command("docker", "ps").CombinedOutput()
		if err != nil {
			// Check if the error is due to docker not running
			if strings.Contains(string(out), "Cannot connect to the Docker daemon") {
				fmt.Println("Error: Docker daemon is not running.")
			} else {
				fmt.Printf("Error running docker ps: %s\n", err)
				fmt.Println(string(out))
			}
			return
		}

		fmt.Println("--- Docker Containers ---")
		fmt.Println(string(out))
	},
}

func init() {
	dockerCmd.AddCommand(psCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// psCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// psCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
