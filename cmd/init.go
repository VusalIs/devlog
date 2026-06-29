package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

	fmt.Println("\nWeekly digest mode:")
	digestIdx := prompt.Select([]string{
		"manual — Claude suggests, you review each entry",
		"auto   — Claude generates everything automatically",
	})
	digestMode := "manual"
	if digestIdx == 1 {
		if anthropicKey == "" {
			fmt.Println("⚠ Auto mode requires Anthropic key — defaulting to manual")
		} else {
			digestMode = "auto"
		}
	}
	digestDay := prompt.ReadLineDefault("Digest day", "friday")

	slug := project.Slugify(name)

	p := project.Project{
		Name:      name,
		Slug:      slug,
		Company:   company,
		Role:      role,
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
	cfg.DigestMode = digestMode
	cfg.DigestDay = digestDay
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
	fmt.Printf("✓ Digest mode    → %s (%s)\n", digestMode, digestDay)

	if digestMode == "auto" {
		fmt.Println()
		if prompt.Confirm("Install weekly scheduler?", true) {
			if err := installSchedule(digestDay); err != nil {
				fmt.Printf("⚠ Scheduler install failed: %v\n", err)
			} else {
				fmt.Println("✓ Scheduler installed")
			}
		}
	}

	fmt.Println()
	fmt.Println("To add API keys later:")
	fmt.Println("  devlog config --set linear-key=<key>")
	fmt.Println("  devlog config --set anthropic-key=<key>")
	prompt.Divider()

	return nil
}


func nowDate() string {
	now := time.Now()
	return fmt.Sprintf("%04d-%02d-%02d", now.Year(), int(now.Month()), now.Day())
}

func dayToNum(day string) int {
	days := map[string]int{
		"sunday": 0, "monday": 1, "tuesday": 2, "wednesday": 3,
		"thursday": 4, "friday": 5, "saturday": 6,
	}
	if n, ok := days[strings.ToLower(day)]; ok {
		return n
	}
	return 5
}

func installSchedule(day string) error {
	if runtime.GOOS == "darwin" {
		return installLaunchd(day)
	}
	return installCron(day)
}

func installLaunchd(day string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	plistDir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(plistDir, 0755); err != nil {
		return err
	}

	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.devlog.digest</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
        <string>digest</string>
        <string>--auto</string>
    </array>
    <key>StartCalendarInterval</key>
    <dict>
        <key>Hour</key>
        <integer>17</integer>
        <key>Minute</key>
        <integer>0</integer>
        <key>Weekday</key>
        <integer>%d</integer>
    </dict>
    <key>StandardOutPath</key>
    <string>%s</string>
    <key>StandardErrorPath</key>
    <string>%s</string>
</dict>
</plist>`, bin, dayToNum(day),
		filepath.Join(home, ".devlog", "digest.log"),
		filepath.Join(home, ".devlog", "digest.log"))

	plistPath := filepath.Join(plistDir, "com.devlog.digest.plist")

	// Unload existing if present
	exec.Command("launchctl", "unload", plistPath).Run()

	if err := os.WriteFile(plistPath, []byte(plist), 0644); err != nil {
		return err
	}

	return exec.Command("launchctl", "load", plistPath).Run()
}

func installCron(day string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	line := fmt.Sprintf("0 17 * * %d %s digest --auto", dayToNum(day), bin)
	script := fmt.Sprintf("(crontab -l 2>/dev/null | grep -v 'devlog digest'; echo '%s') | crontab -", line)
	return exec.Command("sh", "-c", script).Run()
}
