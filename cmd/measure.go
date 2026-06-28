package cmd

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var (
	measureClose bool
	measureList  bool
)

var measureCmd = &cobra.Command{
	Use:   "measure",
	Short: "Capture performance baselines",
	RunE:  runMeasure,
}

func init() {
	rootCmd.AddCommand(measureCmd)
	measureCmd.Flags().BoolVar(&measureClose, "close", false, "Close an open baseline")
	measureCmd.Flags().BoolVar(&measureList, "list", false, "List all baselines")
}

func runMeasure(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	switch {
	case measureList:
		return runMeasureList(database)
	case measureClose:
		return runMeasureClose(database)
	default:
		return runMeasureOpen(database)
	}
}

func runMeasureOpen(database *sql.DB) error {
	projects, err := project.List()
	if err != nil || len(projects) == 0 {
		return fmt.Errorf("no projects found")
	}

	prompt.Divider()
	fmt.Println("devlog · measure")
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

	what := prompt.ReadLine("What are you about to improve? ")
	before := prompt.ReadLine("Current measurement (before): ")
	method := prompt.ReadLine("How did you measure this? ")

	m := db.Measurement{
		Project:     p.Slug,
		What:        what,
		BeforeValue: before,
		Method:      method,
		Open:        true,
	}
	if err := db.InsertMeasurement(database, m); err != nil {
		return err
	}

	fmt.Println()
	prompt.Divider()
	fmt.Println("✓ Baseline saved. Run `devlog measure --close` when done.")
	prompt.Divider()
	return nil
}

func runMeasureClose(database *sql.DB) error {
	measurements, err := db.ListOpenMeasurements(database, "")
	if err != nil {
		return err
	}
	if len(measurements) == 0 {
		fmt.Println("No open baselines.")
		return nil
	}

	prompt.Divider()
	fmt.Println("Open baselines:")
	for i, m := range measurements {
		fmt.Printf("  %d. %s · %s\n     Before: %s  (opened %s)\n", i+1, m.Project, m.What, m.BeforeValue, m.CreatedAt.Format("Jan 2"))
	}
	prompt.Divider()

	idxStr := prompt.ReadLine("Select baseline to close [1]: ")
	if idxStr == "" {
		idxStr = "1"
	}
	n, err := strconv.Atoi(idxStr)
	if err != nil || n < 1 || n > len(measurements) {
		return fmt.Errorf("invalid selection")
	}
	m := measurements[n-1]

	after := prompt.ReadLine("Result after fix: ")
	method := prompt.ReadLine("How did you measure: ")
	_ = method

	improvement := autoImprovement(m.BeforeValue, after)
	if improvement == "" {
		improvement = prompt.ReadLine("We couldn't calculate improvement automatically.\nHow would you describe it? (e.g. \"roughly 3x faster\")\n> ")
	}

	if err := db.CloseMeasurement(database, m.ID, after, improvement); err != nil {
		return err
	}

	fmt.Println()
	prompt.Divider()
	fmt.Printf("✓ Logged: %s\n", m.What)
	fmt.Printf("  Before:      %s\n", m.BeforeValue)
	fmt.Printf("  After:       %s\n", after)
	fmt.Printf("  Improvement: %s\n", improvement)
	prompt.Divider()
	return nil
}

func runMeasureList(database *sql.DB) error {
	measurements, err := db.ListAllMeasurements(database, "")
	if err != nil {
		return err
	}

	prompt.Divider()
	fmt.Println("devlog · measures")
	prompt.Divider()

	var open, closed []db.Measurement
	for _, m := range measurements {
		if m.Open {
			open = append(open, m)
		} else {
			closed = append(closed, m)
		}
	}

	if len(open) > 0 {
		fmt.Println("Open")
		for _, m := range open {
			fmt.Printf("  %-20s %-30s Before: %-15s (%s)\n", m.Project, m.What, m.BeforeValue, m.CreatedAt.Format("Jan 2"))
		}
	}
	if len(closed) > 0 {
		fmt.Println("\nClosed")
		for _, m := range closed {
			fmt.Printf("  %-20s %-30s %s → %s  (%s)\n", m.Project, m.What, m.BeforeValue, m.AfterValue, m.Improvement)
		}
	}
	if len(measurements) == 0 {
		fmt.Println("No measurements yet.")
	}
	prompt.Divider()
	return nil
}

func autoImprovement(before, after string) string {
	bNum := extractNumber(before)
	aNum := extractNumber(after)
	if bNum == 0 || aNum == 0 {
		return ""
	}
	pct := (bNum - aNum) / bNum * 100
	if pct > 0 {
		return fmt.Sprintf("~%.0f%% reduction", pct)
	}
	if pct < 0 {
		return fmt.Sprintf("~%.0f%% increase", -pct)
	}
	return "no change"
}

func extractNumber(s string) float64 {
	re := regexp.MustCompile(`[\d.]+`)
	match := re.FindString(s)
	if match == "" {
		return 0
	}
	v, _ := strconv.ParseFloat(match, 64)
	return v
}

func periodSince(period string) string {
	now := time.Now()
	period = strings.ToLower(strings.TrimSpace(period))
	switch {
	case strings.HasSuffix(period, "d"):
		n, _ := strconv.Atoi(strings.TrimSuffix(period, "d"))
		return now.AddDate(0, 0, -n).Format("2006-01-02")
	case strings.HasSuffix(period, "mo"):
		n, _ := strconv.Atoi(strings.TrimSuffix(period, "mo"))
		return now.AddDate(0, -n, 0).Format("2006-01-02")
	case strings.HasSuffix(period, "y"):
		n, _ := strconv.Atoi(strings.TrimSuffix(period, "y"))
		return now.AddDate(-n, 0, 0).Format("2006-01-02")
	}
	return ""
}
