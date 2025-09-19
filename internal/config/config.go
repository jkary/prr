package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	RootDirectory    string   `mapstructure:"root_directory"`
	Repositories     []string `mapstructure:"repositories"`
	Duration         string   `mapstructure:"duration"`
	IssuesDirectory  string   `mapstructure:"issues_directory"`
}

func Load() (*Config, error) {
	viper.SetDefault("root_directory", "/home/jkary/src")
	viper.SetDefault("repositories", []string{"cloudkit-installer"})
	viper.SetDefault("duration", "24h")
	viper.SetDefault("issues_directory", "issues")

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}

	if cfg.Duration != "" {
		viper.Set("duration", cfg.Duration)
	}

	return &cfg, nil
}

func CreateDefaultConfig() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("unable to get home directory: %w", err)
	}

	configPath := filepath.Join(home, ".prr.yaml")
	if _, err := os.Stat(configPath); err == nil {
		return nil
	}

	defaultConfig := `# PRR Configuration File
# Root directory for all repository references
root_directory: "/home/jkary/src"

repositories:
  - "cloudkit-installer"

# Default duration to look back for changes
duration: "24h"

# Directory to scan for local issues
issues_directory: "issues"
`

	if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
		return fmt.Errorf("unable to write config file: %w", err)
	}

	fmt.Printf("Created default config file at %s\n", configPath)
	return nil
}