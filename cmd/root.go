package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/config"
)

var rootCmd = &cobra.Command{
	Use:   "devlog",
	Short: "Never forget what you built",
	Long:  "devlog captures your commits, achievements, and performance wins in real time. When you need resume bullets or performance review evidence, it's all there.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "digest" {
			return nil
		}
		cfg, err := config.Load()
		if err != nil || !cfg.IsDigestDue() {
			return nil
		}
		if cfg.DigestMode == "auto" {
			fmt.Println("⚡ Weekly digest ready — run `devlog digest --auto`")
		} else {
			fmt.Println("⚡ Weekly digest ready — run `devlog digest`")
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
