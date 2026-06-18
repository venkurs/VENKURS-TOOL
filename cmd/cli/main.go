// Package main — Cobra CLI for OSINT Dominion ARES
// Spec: §4 CLI (Maltego-like transforms, plugin system)
package main

import (
	"fmt"
	"os"

	"github.com/osint-dominion/ares/internal/core/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
