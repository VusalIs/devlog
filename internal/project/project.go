package project

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

type Project struct {
	Name          string `toml:"name"`
	Slug          string `toml:"slug"`
	Company       string `toml:"company"`
	Role          string `toml:"role"`
	Tag           string `toml:"tag"`
	Directory     string `toml:"directory"`
	LinearTeam    string `toml:"linear_team"`
	HookInstalled bool   `toml:"hook_installed"`
	CreatedAt     string `toml:"created_at"`
}

func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".devlog", "projects"), nil
}

func filePath(slug string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, slug+".toml"), nil
}

func Save(p Project) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path, err := filePath(p.Slug)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(p)
}

func Load(slug string) (Project, error) {
	path, err := filePath(slug)
	if err != nil {
		return Project{}, err
	}
	var p Project
	if _, err := toml.DecodeFile(path, &p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Project{}, errors.New("project not found: " + slug)
		}
		return Project{}, err
	}
	return p, nil
}

func List() ([]Project, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var projects []Project
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".toml") {
			continue
		}
		var p Project
		toml.DecodeFile(filepath.Join(dir, e.Name()), &p)
		projects = append(projects, p)
	}
	return projects, nil
}

func Delete(slug string) error {
	path, err := filePath(slug)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func LastPushPath(slug string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, slug+"_last_push"), nil
}

func ReadLastPush(slug string) (string, error) {
	path, err := LastPushPath(slug)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func WriteLastPush(slug string) error {
	path, err := LastPushPath(slug)
	if err != nil {
		return err
	}
	ts := time.Now().Format(time.RFC3339)
	return os.WriteFile(path, []byte(ts), 0644)
}

func Slugify(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}
