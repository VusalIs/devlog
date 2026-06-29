package git

import (
	"os/exec"
	"regexp"
	"strings"
)

func AuthorEmail(dir string) string {
	out, err := exec.Command("git", "-C", dir, "config", "user.email").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func LogSinceByAuthor(dir, since, authorEmail string) ([]string, error) {
	args := []string{"-C", dir, "log", "--no-merges", "--format=%s"}
	if since != "" {
		args = append(args, "--since="+since)
	}
	if authorEmail != "" {
		args = append(args, "--author="+authorEmail)
	}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, err
	}
	return splitLines(string(out)), nil
}

func IsRepo(dir string) bool {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

func LogSince(dir, since string) ([]string, error) {
	args := []string{"-C", dir, "log", "--oneline", "--no-merges", "--format=%s"}
	if since != "" {
		args = append(args, "--since="+since)
	}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, err
	}
	return splitLines(string(out)), nil
}

func LogLast(dir string, n int) ([]string, error) {
	args := []string{"-C", dir, "log", "--oneline", "--no-merges", "--format=%s", "-n", itoa(n)}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, err
	}
	return splitLines(string(out)), nil
}

func CurrentBranch(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func ExtractTicketID(branch string) string {
	re := regexp.MustCompile(`[A-Z]+-\d+`)
	return re.FindString(branch)
}

func LogNameOnly(dir, since, authorEmail string) ([]string, error) {
	args := []string{"-C", dir, "log", "--name-only", "--format=", "--no-merges"}
	if since != "" {
		args = append(args, "--since="+since)
	}
	if authorEmail != "" {
		args = append(args, "--author="+authorEmail)
	}
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, err
	}
	return splitLines(string(out)), nil
}

func splitLines(s string) []string {
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
