package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/db"
	"github.com/vusalismayilov/devlog/internal/project"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var (
	projectsShow   string
	projectsEdit   string
	projectsRemove string
	projectsPurge  bool
)

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "Manage registered projects",
	RunE:  runProjects,
}

func init() {
	rootCmd.AddCommand(projectsCmd)
	projectsCmd.Flags().StringVar(&projectsShow, "show", "", "Show project details")
	projectsCmd.Flags().StringVar(&projectsEdit, "edit", "", "Edit a project")
	projectsCmd.Flags().StringVar(&projectsRemove, "remove", "", "Remove a project")
	projectsCmd.Flags().BoolVar(&projectsPurge, "purge", false, "Also delete all entries when removing")
}

func runProjects(cmd *cobra.Command, args []string) error {
	switch {
	case projectsShow != "":
		return runProjectShow(projectsShow)
	case projectsEdit != "":
		return runProjectEdit(projectsEdit)
	case projectsRemove != "":
		return runProjectRemove(projectsRemove)
	default:
		return runProjectList()
	}
}

func runProjectList() error {
	projects, err := project.List()
	if err != nil {
		return err
	}
	prompt.Divider()
	fmt.Println("devlog · projects")
	prompt.Divider()
	for i, p := range projects {
		dirNote := ""
		if _, err := os.Stat(p.Directory); os.IsNotExist(err) {
			dirNote = "  ⚠ directory not found"
		}
		fmt.Printf("  %d. %-20s %-12s %-10s %s%s\n", i+1, p.Slug, p.Company, p.Tag, p.Directory, dirNote)
	}
	prompt.Divider()
	fmt.Printf("%d projects · run `devlog init` to add another\n", len(projects))
	prompt.Divider()
	return nil
}

func runProjectShow(slug string) error {
	p, err := project.Load(slug)
	if err != nil {
		return err
	}
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	entryCount, _ := db.CountEntriesByProject(database, slug)

	dirStatus := "✓"
	if _, err := os.Stat(p.Directory); os.IsNotExist(err) {
		dirStatus = "⚠ not found"
	}

	hookStatus := "✗ not installed"
	if p.HookInstalled {
		hookPath := filepath.Join(p.Directory, ".git", "hooks", "post-push")
		if _, err := os.Stat(hookPath); err == nil {
			hookStatus = "✓ installed"
		}
	}

	prompt.Divider()
	fmt.Printf("%s · %s\n", p.Slug, p.Company)
	prompt.Divider()
	fmt.Printf("Role:         %s\n", p.Role)
	fmt.Printf("Tag:          %s\n", p.Tag)
	fmt.Printf("Directory:    %s  %s\n", p.Directory, dirStatus)
	fmt.Printf("Hook:         %s\n", hookStatus)
	if p.LinearTeam != "" {
		fmt.Printf("Linear:       ✓ %s\n", p.LinearTeam)
	}
	fmt.Printf("Created:      %s\n", p.CreatedAt)
	fmt.Printf("Entries:      %d\n", entryCount)
	prompt.Divider()
	return nil
}

func runProjectEdit(slug string) error {
	p, err := project.Load(slug)
	if err != nil {
		return err
	}

	prompt.Divider()
	fmt.Println("devlog · edit project")
	prompt.Divider()

	p.Name = prompt.ReadLineDefault("Project name", p.Name)
	p.Company = prompt.ReadLineDefault("Company", p.Company)
	p.Role = prompt.ReadLineDefault("Role", p.Role)
	p.Tag = prompt.ReadLineDefault("Tag", p.Tag)

	if err := project.Save(p); err != nil {
		return err
	}
	fmt.Printf("✓ %s updated\n", slug)
	prompt.Divider()
	return nil
}

func runProjectRemove(slug string) error {
	p, err := project.Load(slug)
	if err != nil {
		return err
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	entryCount, _ := db.CountEntriesByProject(database, slug)

	prompt.Divider()
	fmt.Println("⚠ This will:")
	projDir, _ := project.Dir()
	fmt.Printf("  · Remove %s\n", filepath.Join(projDir, slug+".toml"))
	hookPath := filepath.Join(p.Directory, ".git", "hooks", "post-push")
	if p.HookInstalled {
		fmt.Printf("  · Remove git hook from %s\n", p.Directory)
	}
	if projectsPurge {
		fmt.Printf("  · DELETE all %d logged entries permanently\n", entryCount)
	} else {
		fmt.Println("  · Keep all logged entries in database")
	}

	if projectsPurge {
		fmt.Println("\nThis cannot be undone. Type project name to confirm:")
		confirm := prompt.ReadLine("> ")
		if confirm != slug {
			fmt.Println("Aborted.")
			return nil
		}
	} else {
		if !prompt.Confirm("\nAre you sure?", false) {
			fmt.Println("Aborted.")
			return nil
		}
	}

	if p.HookInstalled {
		os.Remove(hookPath)
	}
	if projectsPurge {
		db.DeleteEntriesByProject(database, slug)
	}
	if err := project.Delete(slug); err != nil {
		return err
	}

	prompt.Divider()
	if projectsPurge {
		fmt.Printf("✓ %s and all entries permanently removed\n", slug)
	} else {
		fmt.Printf("✓ %s removed\n", slug)
	}
	prompt.Divider()
	return nil
}
