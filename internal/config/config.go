package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	Account     string `json:"default_account"`
	DataDir     string `json:"data_dir"`
	GccliConfig string `json:"gccli_config"`
}

func defaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "garmin-cli", "config.json")
}

func defaultDataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "garmin-cli")
}

func Load(path string) (*Config, error) {
	if path == "" {
		path = defaultConfigPath()
	}

	cfg := &Config{
		DataDir: defaultDataDir(),
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.DataDir == "" {
		cfg.DataDir = defaultDataDir()
	}

	return cfg, nil
}

func (c *Config) JSONDir() string {
	return filepath.Join(c.DataDir, "json")
}

func (c *Config) MarkdownDir() string {
	return filepath.Join(c.DataDir, "markdown")
}

func (c *Config) EnsureDirs() error {
	dirs := []string{c.DataDir, c.JSONDir(), c.MarkdownDir()}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}
	return nil
}
