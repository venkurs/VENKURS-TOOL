// Package cli — Cobra CLI root and commands
// Spec: §4 CLI with plugin system (Maltego-like transforms)
package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/osint-dominion/ares/internal/core/plugins"
)

var rootCmd = &cobra.Command{
	Use:   "ares",
	Short: "OSINT Dominion ARES CLI",
	Long:  "Absolute Recon & Evidence System — command-line interface",
}

func init() {
	rootCmd.AddCommand(investigateCmd)
	rootCmd.AddCommand(collectorsCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(transformCmd)
}

// Execute runs the CLI.
func Execute() error {
	return rootCmd.Execute()
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("osint-dominion v0.2.0")
	},
}

var investigateCmd = &cobra.Command{
	Use:   "investigate [target]",
	Short: "Start an investigation against a target",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		fmt.Printf("Starting investigation for: %s\n", target)
		// TODO(§1): Trigger Temporal workflow via API or direct client
	},
}

var collectorsCmd = &cobra.Command{
	Use:   "collectors",
	Short: "List available collectors",
	Run: func(cmd *cobra.Command, args []string) {
		collectors := []string{
			"username", "email", "phone", "passive_recon", "darkweb",
			"geoint", "crypto", "messenger", "image", "disinfo", "canary",
		}
		for _, c := range collectors {
			fmt.Println(c)
		}
	},
}

var transformCmd = &cobra.Command{
	Use:   "transform [name] [input]",
	Short: "Run a Maltego-like transform plugin",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		reg := plugins.NewRegistry()
		result, err := reg.Run(context.Background(), args[0], args[1])
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "error: %v\n", err)
			return
		}
		for k, v := range result {
			fmt.Printf("%s: %v\n", k, v)
		}
	},
}
