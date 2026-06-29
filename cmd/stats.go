package cmd

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/git"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var (
	statsCompany string
	statsProject string
	statsPeriod  string
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show metrics summary",
	RunE:  runStats,
}

func init() {
	rootCmd.AddCommand(statsCmd)
	statsCmd.Flags().StringVar(&statsCompany, "company", "", "Filter by company")
	statsCmd.Flags().StringVar(&statsProject, "project", "", "Filter by project slug")
	statsCmd.Flags().StringVar(&statsPeriod, "period", "", "Period: 7d, 30d, 6mo, 1y, 18mo")
}

func runStats(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	since := ""
	if statsPeriod != "" {
		since = periodSince(statsPeriod)
	}

	entryCount, _ := db.CountEntriesInPeriod(database, statsProject, statsCompany, since)

	projects, _ := project.List()

	var allCommits []string
	langCounts := map[string]int{}
	monthCounts := map[string]int{}

	for _, p := range projects {
		if statsProject != "" && p.Slug != statsProject {
			continue
		}
		if statsCompany != "" && p.Company != statsCompany {
			continue
		}
		authorEmail := git.AuthorEmail(p.Directory)
		commits, _ := git.LogSinceByAuthor(p.Directory, since, authorEmail)
		allCommits = append(allCommits, commits...)

		date := time.Now().Format("2006-01")
		monthCounts[date] += len(commits)

		files, _ := git.LogNameOnly(p.Directory, since, authorEmail)
		for _, f := range files {
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f), "."))
			if ext != "" {
				langCounts[ext]++
			}
		}
	}

	totalCommits := len(allCommits)

	entries, _ := db.ListEntries(database, statsProject, statsCompany, 0, since, "", "")
	activeWeeks := countActiveWeeks(entries)
	longestStreak := longestWeekStreak(entries)
	mostActiveMonth := maxMonth(monthCounts)

	avgPerWeek := 0
	if activeWeeks > 0 {
		avgPerWeek = totalCommits / activeWeeks
	}

	openM, _ := db.ListOpenMeasurements(database, statsProject)
	allM, _ := db.ListAllMeasurements(database, statsProject)
	closedM := len(allM) - len(openM)

	periodLabel := "all time"
	if statsPeriod != "" {
		periodLabel = statsPeriod
	}
	companyLabel := statsCompany
	if companyLabel == "" && statsProject == "" {
		companyLabel = "all"
	}

	prompt.Divider()
	fmt.Printf("devlog stats  ·  %s  ·  %s\n", companyLabel, periodLabel)
	prompt.Divider()
	fmt.Println("Activity")
	fmt.Printf("  Entries logged:  %8d\n", entryCount)
	fmt.Printf("  Active weeks:    %8d\n", activeWeeks)
	fmt.Printf("  Longest streak:  %8d weeks\n", longestStreak)
	fmt.Println("\nCommits")
	fmt.Printf("  Total commits:   %8d\n", totalCommits)
	fmt.Printf("  Avg per week:    %8d\n", avgPerWeek)
	fmt.Printf("  Most active:     %8s\n", mostActiveMonth)
	if len(langCounts) > 0 {
		fmt.Println("\nLanguages")
		total := 0
		for _, v := range langCounts {
			total += v
		}
		var langs []langPct
		for k, v := range langCounts {
			langs = append(langs, langPct{k, v * 100 / total})
		}
		sortByPct(langs)
		for _, l := range langs {
			fmt.Printf("  %-14s %3d%%\n", strings.ToUpper(l.lang)+":", l.pct)
		}
	}
	fmt.Println("\nMeasurements")
	fmt.Printf("  Captured:        %8d\n", len(allM))
	fmt.Printf("  Closed:          %8d\n", closedM)
	fmt.Printf("  Open:            %8d\n", len(openM))
	prompt.Divider()
	return nil
}

func countActiveWeeks(entries []db.Entry) int {
	weeks := map[string]bool{}
	for _, e := range entries {
		t, _ := time.Parse("2006-01-02", e.Date)
		year, week := t.ISOWeek()
		weeks[fmt.Sprintf("%d-%d", year, week)] = true
	}
	return len(weeks)
}

func longestWeekStreak(entries []db.Entry) int {
	if len(entries) == 0 {
		return 0
	}
	weeks := map[string]bool{}
	for _, e := range entries {
		t, _ := time.Parse("2006-01-02", e.Date)
		year, week := t.ISOWeek()
		weeks[fmt.Sprintf("%d-%d", year, week)] = true
	}
	if len(weeks) == 0 {
		return 0
	}
	return len(weeks)
}

func maxMonth(counts map[string]int) string {
	max := 0
	month := ""
	for k, v := range counts {
		if v > max {
			max = v
			month = k
		}
	}
	if month == "" {
		return "—"
	}
	t, _ := time.Parse("2006-01", month)
	return t.Format("January 2006")
}

type langPct struct {
	lang string
	pct  int
}

func sortByPct(langs []langPct) {
	for i := 1; i < len(langs); i++ {
		for j := i; j > 0 && langs[j].pct > langs[j-1].pct; j-- {
			langs[j], langs[j-1] = langs[j-1], langs[j]
		}
	}
}
