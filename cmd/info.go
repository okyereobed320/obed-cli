/*
Copyright © 2026 Obed
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/spf13/cobra"
)

// infoCmd represents the info command
var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Displays basic system information",
	Long: `Gather and display basic system information including OS, uptime, CPU, and memory usage.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Host info
		h, _ := host.Info()
		fmt.Printf("--- System Information ---\n")
		fmt.Printf("Hostname: %s\n", h.Hostname)
		fmt.Printf("OS:       %s %s (%s)\n", h.OS, h.Platform, h.KernelVersion)
		fmt.Printf("Uptime:   %v\n", time.Duration(h.Uptime)*time.Second)

		// CPU info
		c, _ := cpu.Percent(time.Second, false)
		if len(c) > 0 {
			fmt.Printf("CPU Usage: %.2f%%\n", c[0])
		}

		// Memory info
		v, _ := mem.VirtualMemory()
		fmt.Printf("Memory:    %.2f%% used (%.2f GB / %.2f GB)\n", v.UsedPercent, float64(v.Used)/1024/1024/1024, float64(v.Total)/1024/1024/1024)
		fmt.Println("--------------------------")
	},
}

func init() {
	sysCmd.AddCommand(infoCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// infoCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// infoCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
