package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vusalismayilov/devlog/internal/anthropic"
	"github.com/vusalismayilov/devlog/internal/config"
	"github.com/vusalismayilov/devlog/internal/linear"
	"github.com/vusalismayilov/devlog/internal/prompt"
)

var (
	configList  bool
	configSet   string
	configUnset string
	configTest  bool
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "View and update global config",
	RunE:  runConfig,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.Flags().BoolVar(&configList, "list", false, "List config")
	configCmd.Flags().StringVar(&configSet, "set", "", "Set a config value (key=value)")
	configCmd.Flags().StringVar(&configUnset, "unset", "", "Unset a config value")
	configCmd.Flags().BoolVar(&configTest, "test", false, "Test API keys")
}

func runConfig(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Config{Version: "1"}
	}

	switch {
	case configList:
		return runConfigList(cfg)
	case configSet != "":
		return runConfigSet(cfg, configSet)
	case configUnset != "":
		return runConfigUnset(cfg, configUnset)
	case configTest:
		return runConfigTest(cfg)
	default:
		return runConfigList(cfg)
	}
}

func runConfigList(cfg config.Config) error {
	prompt.Divider()
	fmt.Println("devlog · config")
	prompt.Divider()
	if cfg.AnthropicKey != "" {
		fmt.Printf("anthropic_key:   %s  (set)\n", config.MaskKey(cfg.AnthropicKey))
	} else {
		fmt.Println("anthropic_key:   (not set)")
	}
	if cfg.LinearKey != "" {
		fmt.Printf("linear_key:      %s  (set)\n", config.MaskKey(cfg.LinearKey))
	} else {
		fmt.Println("linear_key:      (not set)")
	}
	prompt.Divider()
	return nil
}

func runConfigSet(cfg config.Config, pair string) error {
	parts := strings.SplitN(pair, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("format: --set key=value")
	}
	key, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])

	switch key {
	case "anthropic-key", "anthropic_key":
		if !strings.HasPrefix(val, "sk-ant-") {
			return fmt.Errorf("✗ Invalid Anthropic key format — must start with sk-ant-")
		}
		fmt.Print("Validating key format... ✓\nTesting connection...    ")
		if err := anthropic.TestKey(val); err != nil {
			return fmt.Errorf("✗ connection failed: %w", err)
		}
		fmt.Println("✓")
		cfg.AnthropicKey = val

	case "linear-key", "linear_key":
		if !strings.HasPrefix(val, "lin_api_") {
			return fmt.Errorf("✗ Invalid Linear key format — must start with lin_api_")
		}
		fmt.Print("Validating key format... ✓\nTesting connection...    ")
		if err := linear.TestKey(val); err != nil {
			return fmt.Errorf("✗ connection failed: %w", err)
		}
		fmt.Println("✓")
		cfg.LinearKey = val

	default:
		return fmt.Errorf("unknown key: %s", key)
	}

	if err := config.Save(cfg); err != nil {
		return err
	}
	fmt.Printf("✓ %s updated\n", key)
	return nil
}

func runConfigUnset(cfg config.Config, key string) error {
	switch key {
	case "anthropic-key", "anthropic_key":
		cfg.AnthropicKey = ""
	case "linear-key", "linear_key":
		cfg.LinearKey = ""
	default:
		return fmt.Errorf("unknown key: %s", key)
	}
	if err := config.Save(cfg); err != nil {
		return err
	}
	fmt.Printf("✓ %s removed\n", key)
	return nil
}

func runConfigTest(cfg config.Config) error {
	prompt.Divider()
	fmt.Println("devlog · config test")
	prompt.Divider()

	if cfg.AnthropicKey != "" {
		if err := anthropic.TestKey(cfg.AnthropicKey); err != nil {
			fmt.Printf("Anthropic API:   ✗ %v\n", err)
		} else {
			fmt.Println("Anthropic API:   ✓ connected")
		}
	} else {
		fmt.Println("Anthropic API:   ✗ not configured")
	}

	if cfg.LinearKey != "" {
		if err := linear.TestKey(cfg.LinearKey); err != nil {
			fmt.Printf("Linear API:      ✗ %v\n", err)
		} else {
			fmt.Println("Linear API:      ✓ connected")
		}
	} else {
		fmt.Println("Linear API:      ✗ not configured")
	}

	prompt.Divider()
	return nil
}
