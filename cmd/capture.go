package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/config"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/git"
	"github.com/vusalismayilov/devlog/internal/keywords"
	"github.com/vusalismayilov/devlog/internal/linear"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var captureProject string

var captureCmd = &cobra.Command{
	Use:    "capture",
	Short:  "Capture a push event (called by git hook)",
	Hidden: true,
	RunE:   runCapture,
}

func init() {
	rootCmd.AddCommand(captureCmd)
	captureCmd.Flags().StringVar(&captureProject, "project", "", "Project slug")
	captureCmd.MarkFlagRequired("project")
}

func runCapture(cmd *cobra.Command, args []string) (retErr error) {
	defer func() {
		if r := recover(); r != nil {
			config.LogError(fmt.Sprintf("capture panic: %v", r))
			retErr = nil
		}
	}()

	p, err := project.Load(captureProject)
	if err != nil {
		config.LogError("capture: load project: " + err.Error())
		return nil
	}

	var commits []string
	lastPush, err := project.ReadLastPush(p.Slug)
	if err != nil {
		commits, err = git.LogLast(p.Directory, 10)
		if err != nil {
			config.LogError("capture: git log: " + err.Error())
			return nil
		}
	} else {
		commits, err = git.LogSince(p.Directory, lastPush)
		if err != nil {
			config.LogError("capture: git log since: " + err.Error())
			return nil
		}
	}

	if len(commits) == 0 {
		return nil
	}

	var meaningful []string
	for _, c := range commits {
		if !keywords.IsLowSignal(c) {
			meaningful = append(meaningful, c)
		}
	}
	if len(meaningful) == 0 {
		return nil
	}

	branch, _ := git.CurrentBranch(p.Directory)
	ticketID := git.ExtractTicketID(branch)

	cfg, _ := config.Load()

	var ticket *linear.Ticket
	if cfg.LinearKey != "" && ticketID != "" {
		ticket, _ = linear.FetchTicket(cfg.LinearKey, ticketID)
	}

	hints := keywords.Scan(meaningful)

	fmt.Println()
	prompt.Divider()
	fmt.Printf("devlog  ·  %s  ·  %s\n", p.Name, p.Company)
	prompt.Divider()
	fmt.Println("Commits:")
	for _, c := range meaningful {
		fmt.Printf("  • %s\n", c)
	}
	if ticket != nil {
		fmt.Println()
		fmt.Println("Ticket:")
		fmt.Printf("  %s · %s\n", ticketID, ticket.Title)
	}
	if len(hints) > 0 {
		fmt.Println()
		fmt.Println("Heads up:")
		for _, h := range hints {
			fmt.Printf("  ⚡ %s\n", h)
		}
	}
	prompt.Divider()
	fmt.Print("Anything else worth noting that's not captured above? (Enter to skip)\n> ")

	scanner := bufio.NewScanner(os.Stdin)
	var note string
	if scanner.Scan() {
		note = strings.TrimSpace(scanner.Text())
	}
	if note == "" {
		return nil
	}

	database, err := db.Open()
	if err != nil {
		config.LogError("capture: open db: " + err.Error())
		return nil
	}
	defer database.Close()

	now := time.Now()
	entryID := fmt.Sprintf("%s-%s", now.Format("2006-01-02T1504"), p.Slug)
	entry := db.Entry{
		ID:      entryID,
		Date:    now.Format("2006-01-02"),
		Project: p.Slug,
		Company: p.Company,
		Role:    p.Role,
		Trigger: "push",
		Commits: commits,
		Note:    note,
	}
	if err := db.InsertEntry(database, entry); err != nil {
		config.LogError("capture: insert entry: " + err.Error())
		return nil
	}

	if ticket != nil {
		db.InsertTicket(database, db.Ticket{
			EntryID:  entryID,
			TicketID: ticketID,
			Title:    ticket.Title,
			URL:      ticket.URL,
		})
	}

	if err := project.WriteLastPush(p.Slug); err != nil {
		config.LogError("capture: write last push: " + err.Error())
	}

	fmt.Println("✓ logged")
	return nil
}
