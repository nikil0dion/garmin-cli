package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Environment variable names
const (
	EnvEmail    = "GARMIN_EMAIL"
	EnvPassword = "GARMIN_PASSWORD"
	EnvDataDir  = "GARMIN_DATA_DIR"
	EnvLogLevel = "GARMIN_LOG_LEVEL"
)

// Globals interface for kong command handlers
type Globals interface {
	GetConfig() *Config
}

type LogLevel int

const (
	LogLevelError LogLevel = iota
	LogLevelWarn
	LogLevelInfo
	LogLevelDebug
)

type Config struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Account  string `json:"account"` // defaults to Email if not set
	DataDir  string `json:"data_dir"`
	LogLevel string `json:"log_level"` // error, warn, info, debug
}

func defaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "garmin-cli", "config.json")
}

func defaultDataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "garmin-cli")
}

// Load loads config with priority: env vars > config.json > defaults
func Load(path string) (*Config, error) {
	if path == "" {
		path = defaultConfigPath()
	}

	cfg := &Config{
		DataDir:  defaultDataDir(),
		LogLevel: "info",
	}

	// Load from file first (as base)
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read config: %w", err)
	}

	// Override with environment variables
	if v := os.Getenv(EnvEmail); v != "" {
		cfg.Email = v
	}
	if v := os.Getenv(EnvPassword); v != "" {
		cfg.Password = v
	}
	if v := os.Getenv(EnvDataDir); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv(EnvLogLevel); v != "" {
		cfg.LogLevel = v
	}

	// Apply defaults for empty fields
	if cfg.DataDir == "" {
		cfg.DataDir = defaultDataDir()
	}
	if cfg.Account == "" {
		cfg.Account = cfg.Email
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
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

func (c *Config) GetLogLevel() LogLevel {
	switch c.LogLevel {
	case "error":
		return LogLevelError
	case "warn":
		return LogLevelWarn
	case "debug":
		return LogLevelDebug
	default:
		return LogLevelInfo
	}
}
