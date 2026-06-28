package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/config"
	"github.com/vusalismayilov/devlog/internal/git"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize devlog workspace and add a project",
	Long:  "Interactive setup wizard. Creates ~/.devlog and registers a new project.",
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	prompt.Divider()
	fmt.Println("devlog · init")
	prompt.Divider()

	cwd, _ := os.Getwd()

	name := prompt.ReadLine("Project name: ")
	if name == "" {
		return fmt.Errorf("project name is required")
	}
	company := prompt.ReadLine("Company: ")
	role := prompt.ReadLine("Role: ")
	dir := prompt.ReadLineDefault("Directory", cwd)

	if !git.IsRepo(dir) {
		return fmt.Errorf("✗ %s is not a git repository", dir)
	}

	fmt.Println("Tag:")
	tags := []string{"backend", "frontend", "fullstack", "devops", "other"}
	idx := prompt.Select(tags)
	tag := "backend"
	if idx >= 0 {
		tag = tags[idx]
	}

	hookEnabled := prompt.Confirm("\nEnable automatic capture on git push?", true)

	fmt.Println("\nLinear API key (Enter to skip):")
	linearKey := prompt.ReadLine("> ")
	if linearKey != "" && !strings.HasPrefix(linearKey, "lin_api_") {
		fmt.Println("⚠ Invalid Linear key format — skipping")
		linearKey = ""
	}

	fmt.Println("\nAnthropic API key (Enter to skip):")
	anthropicKey := prompt.ReadLine("> ")
	if anthropicKey != "" && !strings.HasPrefix(anthropicKey, "sk-ant-") {
		fmt.Println("⚠ Invalid Anthropic key format — skipping")
		anthropicKey = ""
	}

	slug := project.Slugify(name)

	p := project.Project{
		Name:      name,
		Slug:      slug,
		Company:   company,
		Role:      role,
		Tag:       tag,
		Directory: dir,
		CreatedAt: nowDate(),
	}

	cfg, _ := config.Load()
	if cfg.Version == "" {
		cfg.Version = "1"
	}
	if anthropicKey != "" {
		cfg.AnthropicKey = anthropicKey
	}
	if linearKey != "" {
		cfg.LinearKey = linearKey
	}
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("could not save config: %w", err)
	}

	if err := project.Save(p); err != nil {
		return fmt.Errorf("could not save project: %w", err)
	}

	fmt.Println()
	prompt.Divider()

	projDir, _ := project.Dir()
	fmt.Printf("✓ Project saved  → %s\n", filepath.Join(projDir, slug+".toml"))

	if hookEnabled {
		hookPath, err := installHook(dir, slug)
		if err != nil {
			fmt.Printf("⚠ Hook install failed: %v\n", err)
		} else {
			p.HookInstalled = true
			project.Save(p)
			fmt.Printf("✓ Hook installed → %s\n", hookPath)
		}
	}

	if anthropicKey != "" {
		fmt.Println("✓ Anthropic API  → enabled")
	} else {
		fmt.Println("✗ Anthropic API  → not configured")
	}
	if linearKey != "" {
		fmt.Println("✓ Linear         → enabled")
	} else {
		fmt.Println("✗ Linear         → not configured")
	}

	fmt.Println()
	fmt.Println("To add API keys later:")
	fmt.Println("  devlog config --set linear-key=<key>")
	fmt.Println("  devlog config --set anthropic-key=<key>")
	prompt.Divider()

	return nil
}

func installHook(repoDir, slug string) (string, error) {
	gitDir, err := gitDirPath(repoDir)
	if err != nil {
		return "", err
	}
	hookPath := filepath.Join(gitDir, "hooks", "post-push")

	if _, err := os.Stat(hookPath); err == nil {
		if !prompt.Confirm("⚠ A post-push hook already exists. Overwrite?", false) {
			return "", fmt.Errorf("skipped by user")
		}
	}

	script := fmt.Sprintf("#!/bin/sh\ncommand -v devlog || exit 0\ndevlog capture --project %s\n", slug)
	if err := os.MkdirAll(filepath.Dir(hookPath), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(hookPath, []byte(script), 0755); err != nil {
		return "", err
	}
	return hookPath, nil
}

func gitDirPath(repoDir string) (string, error) {
	return filepath.Join(repoDir, ".git"), nil
}

func nowDate() string {
	now := time.Now()
	return fmt.Sprintf("%04d-%02d-%02d", now.Year(), int(now.Month()), now.Day())
}
