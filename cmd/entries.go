package cmd

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var (
	entriesList    bool
	entriesSearch  string
	entriesProject string
	entriesCompany string
	entriesDays    int
	entriesFrom    string
	entriesTo      string
)

var entriesCmd = &cobra.Command{
	Use:   "entries",
	Short: "View and manage logged entries",
	RunE:  runEntries,
}

func init() {
	rootCmd.AddCommand(entriesCmd)
	entriesCmd.Flags().BoolVar(&entriesList, "list", false, "List entries")
	entriesCmd.Flags().StringVar(&entriesSearch, "search", "", "Search entries")
	entriesCmd.Flags().StringVar(&entriesProject, "project", "", "Filter by project")
	entriesCmd.Flags().StringVar(&entriesCompany, "company", "", "Filter by company")
	entriesCmd.Flags().IntVar(&entriesDays, "days", 7, "Number of days to look back")
	entriesCmd.Flags().StringVar(&entriesFrom, "from", "", "From date (YYYY-MM-DD)")
	entriesCmd.Flags().StringVar(&entriesTo, "to", "", "To date (YYYY-MM-DD)")
}

func runEntries(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	if entriesSearch != "" {
		return runEntriesSearch(database)
	}
	return runEntriesList(database)
}

func runEntriesList(database *sql.DB) error {
	days := entriesDays
	if entriesFrom != "" || entriesTo != "" {
		days = 0
	}

	entries, err := db.ListEntries(database, entriesProject, entriesCompany, days, entriesFrom, entriesTo, "")
	if err != nil {
		return err
	}

	label := "all projects"
	if entriesProject != "" {
		label = entriesProject
	}
	periodLabel := fmt.Sprintf("last %d days", days)
	if entriesFrom != "" || entriesTo != "" {
		periodLabel = fmt.Sprintf("%s – %s", entriesFrom, entriesTo)
	}

	prompt.Divider()
	fmt.Printf("devlog · entries  ·  %s  ·  %s\n", label, periodLabel)
	prompt.Divider()

	for i, e := range entries {
		note := e.Note
		if len(note) > 50 {
			note = note[:47] + "..."
		}
		fmt.Printf("  %d.  %s  %-16s %-14s %s\n", i+1, formatEntryDate(e.Date), e.Project, "("+e.Company+")", note)
	}

	prompt.Divider()
	fmt.Printf("%d entries\n", len(entries))
	prompt.Divider()

	if len(entries) == 0 {
		return nil
	}

	fmt.Print("Select entry (Enter to quit): ")
	idxStr := prompt.ReadLine("")
	if idxStr == "" {
		return nil
	}
	var n int
	fmt.Sscanf(idxStr, "%d", &n)
	if n < 1 || n > len(entries) {
		return nil
	}
	return showEntry(database, entries[n-1].ID)
}

func runEntriesSearch(database *sql.DB) error {
	entries, err := db.ListEntries(database, "", "", 0, "", "", entriesSearch)
	if err != nil {
		return err
	}

	prompt.Divider()
	fmt.Printf("devlog · entries · search: \"%s\"\n", entriesSearch)
	prompt.Divider()

	for i, e := range entries {
		note := e.Note
		if len(note) > 50 {
			note = note[:47] + "..."
		}
		fmt.Printf("  %d.  %s  %-16s %-14s %s\n", i+1, formatEntryDate(e.Date), e.Project, "("+e.Company+")", note)
	}

	prompt.Divider()
	fmt.Printf("%d results\n", len(entries))
	prompt.Divider()

	if len(entries) == 0 {
		return nil
	}

	fmt.Print("Select entry (Enter to quit): ")
	idxStr := prompt.ReadLine("")
	if idxStr == "" {
		return nil
	}
	var n int
	fmt.Sscanf(idxStr, "%d", &n)
	if n < 1 || n > len(entries) {
		return nil
	}
	return showEntry(database, entries[n-1].ID)
}

func showEntry(database *sql.DB, id string) error {
	e, err := db.GetEntry(database, id)
	if err != nil {
		return err
	}
	tickets, _ := db.ListTicketsByEntry(database, id)

	prompt.Divider()
	fmt.Printf("%s  ·  %s  ·  %s\n", formatEntryDate(e.Date), e.Project, e.Company)
	prompt.Divider()
	fmt.Println(e.Note)
	if len(e.Commits) > 0 {
		fmt.Println("\nCommits:")
		for _, c := range e.Commits {
			fmt.Printf("  • %s\n", c)
		}
	}
	for _, t := range tickets {
		fmt.Printf("\nTicket:  %s · %s\n", t.TicketID, t.Title)
	}
	fmt.Println()
	fmt.Print("[e] edit  [d] delete  [q] quit\n> ")
	action := prompt.ReadLine("")

	switch strings.ToLower(action) {
	case "e":
		newNote, err := prompt.OpenEditor(e.Note)
		if err == nil && newNote != "" {
			db.UpdateEntryNote(database, id, newNote)
			fmt.Println("✓ entry updated")
		}
	case "d":
		if prompt.Confirm("Delete this entry?", false) {
			db.DeleteEntry(database, id)
			fmt.Println("✓ deleted")
		}
	}
	return nil
}
