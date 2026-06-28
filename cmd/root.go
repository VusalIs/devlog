package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "devlog",
    Short: "Never forget what you built",
    Long:  "devlog captures your commits, achievements, and performance wins in real time. When you need resume bullets or performance review evidence, it's all there.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
