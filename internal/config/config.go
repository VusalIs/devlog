package config

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Version      string `toml:"version"`
	AnthropicKey string `toml:"anthropic_key"`
	LinearKey    string `toml:"linear_key"`
	DigestMode   string `toml:"digest_mode"` // "manual" or "auto"
	DigestDay    string `toml:"digest_day"`  // "friday" etc.
	LastDigest   string `toml:"last_digest"` // YYYY-MM-DD
}

func (c Config) IsDigestDue() bool {
	if c.LastDigest == "" {
		return true
	}
	last, err := time.Parse("2006-01-02", c.LastDigest)
	if err != nil {
		return true
	}
	return time.Since(last) >= 7*24*time.Hour
}

func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".devlog"), nil
}

func FilePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

func Load() (Config, error) {
	path, err := FilePath()
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, errors.New("devlog is not initialized — run `devlog init` first")
		}
		return Config{}, err
	}
	return cfg, nil
}

func Save(cfg Config) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path, err := FilePath()
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(cfg)
}

func IsInitialized() (bool, error) {
	path, err := FilePath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func MaskKey(key string) string {
	if len(key) <= 4 {
		return "****"
	}
	return "..." + key[len(key)-4:]
}

func LogError(msg string) {
	dir, err := Dir()
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "errors.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(msg + "\n")
}
