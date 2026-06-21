// Package main starts the pcns-exporter command.
package main

import (
	"os"

	"pcns-exporter/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
