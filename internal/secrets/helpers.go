package secrets

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"

	"github.com/nikil0dion/garmin-cli/internal/garminauth"
)

const EnvToken = "GARMIN_TOKEN"

// LoadTokens loads tokens from GARMIN_TOKEN env (base64 or plain JSON).
func LoadTokens(account string) (*garminauth.Tokens, error) {
	envToken := os.Getenv(EnvToken)
	if envToken == "" {
		return nil, fmt.Errorf("GARMIN_TOKEN not set. Run: garmin-cli auth login <email>")
	}

	// Try base64 first
	data, err := base64.StdEncoding.DecodeString(envToken)
	if err != nil {
		// Fallback to plain JSON
		data = []byte(envToken)
	}

	var tokens garminauth.Tokens
	if err := json.Unmarshal(data, &tokens); err != nil {
		return nil, fmt.Errorf("parse GARMIN_TOKEN: %w", err)
	}

	return &tokens, nil
}

// SaveTokens prints token to stderr for env usage.
func SaveTokens(tokens *garminauth.Tokens) error {
	data, err := tokens.Marshal()
	if err != nil {
		return fmt.Errorf("marshal tokens: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	fmt.Fprintln(os.Stderr, "\n# Add to environment:")
	fmt.Fprintf(os.Stderr, "export %s='%s'\n", EnvToken, encoded)
	fmt.Fprintf(os.Stderr, "# Token for: %s (expires: %s)\n",
		tokens.Email, tokens.OAuth2ExpiresAt.Format("2006-01-02 15:04"))
	return nil
}

// ExportToken returns base64-encoded token.
func ExportToken(account string) (string, error) {
	tokens, err := LoadTokens(account)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(tokens)
	if err != nil {
		return "", fmt.Errorf("marshal tokens: %w", err)
	}

	return base64.StdEncoding.EncodeToString(data), nil
}
