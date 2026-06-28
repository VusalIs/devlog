package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Manually log a work entry",
	RunE:  runLog,
}

func init() {
	rootCmd.AddCommand(logCmd)
}

func runLog(cmd *cobra.Command, args []string) error {
	projects, err := project.List()
	if err != nil || len(projects) == 0 {
		return fmt.Errorf("no projects found — run `devlog init` first")
	}

	prompt.Divider()
	fmt.Println("devlog · log")
	prompt.Divider()
	fmt.Println("Projects:")
	items := make([]string, len(projects))
	for i, p := range projects {
		items[i] = fmt.Sprintf("%s  (%s)", p.Slug, p.Company)
	}
	idx := prompt.Select(items)
	if idx < 0 {
		return fmt.Errorf("invalid selection")
	}
	p := projects[idx]

	note, err := prompt.OpenEditor("")
	if err != nil {
		return fmt.Errorf("editor error: %w", err)
	}
	if note == "" {
		fmt.Println("Empty note — nothing logged.")
		return nil
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	now := time.Now()
	entry := db.Entry{
		ID:      fmt.Sprintf("%s-%s", now.Format("2006-01-02T1504"), p.Slug),
		Date:    now.Format("2006-01-02"),
		Project: p.Slug,
		Company: p.Company,
		Role:    p.Role,
		Trigger: "manual",
		Commits: []string{},
		Note:    note,
	}
	if err := db.InsertEntry(database, entry); err != nil {
		return err
	}

	prompt.Divider()
	fmt.Printf("✓ logged → %s\n", p.Slug)
	prompt.Divider()
	return nil
}
