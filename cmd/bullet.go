package cmd

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/anthropic"
	"github.com/vusalismayilov/devlog/internal/config"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var (
	bulletList      bool
	bulletExport    bool
	bulletProject   string
	bulletFormat    string
	bulletPeriod    string
	bulletTargetRole string
)

var bulletCmd = &cobra.Command{
	Use:   "bullet",
	Short: "Generate resume bullets from logged entries",
	RunE:  runBullet,
}

func init() {
	rootCmd.AddCommand(bulletCmd)
	bulletCmd.Flags().BoolVar(&bulletList, "list", false, "List saved bullets")
	bulletCmd.Flags().BoolVar(&bulletExport, "export", false, "Export bullets to markdown")
	bulletCmd.Flags().StringVar(&bulletProject, "project", "", "Project slug")
	bulletCmd.Flags().StringVar(&bulletFormat, "format", "bullet", "Format: bullet or linkedin")
	bulletCmd.Flags().StringVar(&bulletPeriod, "period", "", "Period: 6mo, 1y, 18mo")
	bulletCmd.Flags().StringVar(&bulletTargetRole, "role", "", "Target role for bullets")
}

func runBullet(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.AnthropicKey == "" {
		fmt.Println("✗ Anthropic API key not configured.")
		fmt.Println("  devlog config --set anthropic-key=sk-ant-...")
		return nil
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	if bulletList {
		return runBulletList(database)
	}
	if bulletExport {
		return runBulletExport(database)
	}

	return runBulletGenerate(cfg, database)
}

func runBulletGenerate(cfg config.Config, database *sql.DB) error {
	projects, err := project.List()
	if err != nil || len(projects) == 0 {
		return fmt.Errorf("no projects found")
	}

	prompt.Divider()
	fmt.Println("devlog · bullet")
	prompt.Divider()
	fmt.Println("Projects:")
	items := make([]string, len(projects)+1)
	items[0] = "All projects"
	for i, p := range projects {
		items[i+1] = fmt.Sprintf("%s  (%s)", p.Slug, p.Company)
	}
	idx := prompt.Select(items)

	period := prompt.ReadLine("Period (e.g. 6mo, 1y, 18mo): ")
	targetRole := prompt.ReadLine("Target role or focus (optional): ")

	fmt.Println("Format:")
	formatIdx := prompt.Select([]string{"bullet — resume bullets (default)", "linkedin — LinkedIn post narrative"})
	format := "bullet"
	if formatIdx == 1 {
		format = "linkedin"
	}

	since := ""
	if period != "" {
		since = periodSince(period)
	}

	var selectedProjects []project.Project
	if idx == 0 {
		selectedProjects = projects
	} else if idx > 0 {
		selectedProjects = []project.Project{projects[idx-1]}
	}

	var allEntries []db.Entry
	for _, p := range selectedProjects {
		entries, _ := db.ListEntriesByProjectInPeriod(database, p.Slug, since)
		allEntries = append(allEntries, entries...)
	}

	if len(allEntries) == 0 {
		fmt.Println("No entries found for the selected period.")
		return nil
	}

	fmt.Println("\nGenerating...")
	claudePrompt := buildBulletPrompt(allEntries, format, targetRole)
	result, err := anthropic.Complete(cfg.AnthropicKey, claudePrompt)
	if err != nil {
		return fmt.Errorf("✗ %w", err)
	}

	bullets := parseBullets(result)
	kept := 0

	for i, b := range bullets {
		prompt.Divider()
		fmt.Printf("%d of %d\n\n%s\n\n", i+1, len(bullets), b)
		fmt.Print("[k] keep  [e] edit  [d] discard  [Enter] next\n> ")
		action := prompt.ReadLine("")

		switch strings.ToLower(action) {
		case "k", "":
			for _, p := range selectedProjects {
				db.InsertBullet(database, db.Bullet{
					Project: p.Slug,
					Company: p.Company,
					Period:  period,
					Format:  format,
					Content: b,
				})
			}
			kept++
		case "e":
			edited, err := prompt.OpenEditor(b)
			if err == nil && edited != "" {
				for _, p := range selectedProjects {
					db.InsertBullet(database, db.Bullet{
						Project: p.Slug,
						Company: p.Company,
						Period:  period,
						Format:  format,
						Content: edited,
					})
				}
				kept++
			}
		case "d":
			// discard
		}
	}

	if len(selectedProjects) > 0 {
		p := selectedProjects[0]
		prompt.Divider()
		fmt.Printf("✓ %d bullets saved → %s\n\n", kept, p.Slug)
		fmt.Println("Export?")
		fmt.Printf("  devlog bullet --export --project %s --format %s\n", p.Slug, format)
		prompt.Divider()
	}
	return nil
}

func runBulletList(database *sql.DB) error {
	if bulletProject == "" {
		return fmt.Errorf("--project is required")
	}
	bullets, err := db.ListBullets(database, bulletProject)
	if err != nil {
		return err
	}
	prompt.Divider()
	fmt.Printf("devlog · bullets · %s\n", bulletProject)
	prompt.Divider()
	for i, b := range bullets {
		fmt.Printf("%d. %s\n   [%s]  %s\n\n", i+1, b.Content, b.Format, b.CreatedAt.Format("Jan 2 2006"))
	}
	if len(bullets) == 0 {
		fmt.Println("No bullets saved.")
	}
	prompt.Divider()
	return nil
}

func runBulletExport(database *sql.DB) error {
	if bulletProject == "" {
		return fmt.Errorf("--project is required")
	}
	bullets, err := db.ListBullets(database, bulletProject)
	if err != nil {
		return err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s — %s\n\n", bulletProject, bulletFormat))
	for _, b := range bullets {
		if bulletFormat != "" && b.Format != bulletFormat {
			continue
		}
		sb.WriteString("- " + b.Content + "\n")
	}

	home, _ := os.UserHomeDir()
	path := fmt.Sprintf("%s/devlog-export-%s-%s.md", home, bulletProject, time.Now().Format("2006-01-02"))
	if err := os.WriteFile(path, []byte(sb.String()), 0644); err != nil {
		return err
	}
	fmt.Printf("✓ exported → %s\n", path)
	return nil
}

func buildBulletPrompt(entries []db.Entry, format, targetRole string) string {
	var sb strings.Builder
	if format == "linkedin" {
		sb.WriteString("Write a compelling LinkedIn post narrative based on these developer journal entries. Group related work into a coherent story.\n\n")
	} else {
		sb.WriteString("Generate polished resume bullets from these developer journal entries. Apply resume best practices: strong action verb, metric, impact, tech stack. Group related entries into fewer stronger bullets.\n\n")
	}
	if targetRole != "" {
		sb.WriteString(fmt.Sprintf("Target role: %s\n\n", targetRole))
	}
	sb.WriteString("Journal entries:\n")
	for _, e := range entries {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", e.Date, e.Note))
	}
	sb.WriteString("\nReturn only the bullets, one per line, starting with a dash (-).")
	return sb.String()
}

func parseBullets(text string) []string {
	var bullets []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimPrefix(line, "- ")
		line = strings.TrimPrefix(line, "• ")
		if line != "" {
			bullets = append(bullets, line)
		}
	}
	return bullets
}
