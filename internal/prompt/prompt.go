package prompt

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const divider = "────────────────────────────────────────"

func Divider() {
	fmt.Println(divider)
}

func ReadLine(label string) string {
	fmt.Print(label)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func ReadLineDefault(label, defaultVal string) string {
	if defaultVal != "" {
		fmt.Printf("%s [%s]: ", label, defaultVal)
	} else {
		fmt.Printf("%s: ", label)
	}
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		v := strings.TrimSpace(scanner.Text())
		if v == "" {
			return defaultVal
		}
		return v
	}
	return defaultVal
}

func Confirm(label string, defaultYes bool) bool {
	suffix := "[Y/n]"
	if !defaultYes {
		suffix = "[y/N]"
	}
	fmt.Printf("%s %s: ", label, suffix)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		v := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if v == "" {
			return defaultYes
		}
		return v == "y" || v == "yes"
	}
	return defaultYes
}

func OpenEditor(initialContent string) (string, error) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}

	f, err := os.CreateTemp("", "devlog-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())

	if initialContent != "" {
		f.WriteString(initialContent)
	}
	f.Close()

	cmd := exec.Command(editor, f.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}

	data, err := os.ReadFile(f.Name())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func Select(items []string) int {
	for i, item := range items {
		fmt.Printf("  %d. %s\n", i+1, item)
	}
	fmt.Print("Select: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		v := strings.TrimSpace(scanner.Text())
		var n int
		for i := range items {
			if v == fmt.Sprintf("%d", i+1) {
				return i
			}
		}
		_ = n
	}
	return -1
}
