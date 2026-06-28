package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/project"
)

var (
	hookInstall bool
	hookRemove  bool
	hookProject string
)

var hookCmd = &cobra.Command{
	Use:   "hook",
	Short: "Manage git hook for a project",
	RunE:  runHook,
}

func init() {
	rootCmd.AddCommand(hookCmd)
	hookCmd.Flags().BoolVar(&hookInstall, "install", false, "Install the post-push hook")
	hookCmd.Flags().BoolVar(&hookRemove, "remove", false, "Remove the post-push hook")
	hookCmd.Flags().StringVar(&hookProject, "project", "", "Project slug")
	hookCmd.MarkFlagRequired("project")
}

func runHook(cmd *cobra.Command, args []string) error {
	p, err := project.Load(hookProject)
	if err != nil {
		return err
	}

	hookPath := filepath.Join(p.Directory, ".git", "hooks", "post-push")

	switch {
	case hookInstall:
		script := fmt.Sprintf("#!/bin/sh\ncommand -v devlog || exit 0\ndevlog capture --project %s\n", p.Slug)
		if err := os.MkdirAll(filepath.Dir(hookPath), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(hookPath, []byte(script), 0755); err != nil {
			return err
		}
		p.HookInstalled = true
		project.Save(p)
		fmt.Printf("✓ Hook installed → %s\n", hookPath)

	case hookRemove:
		os.Remove(hookPath)
		p.HookInstalled = false
		project.Save(p)
		fmt.Printf("✓ Hook removed from %s\n", p.Directory)

	default:
		return fmt.Errorf("specify --install or --remove")
	}
	return nil
}
