package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/nikil0dion/garmin-cli/internal/config"
	"github.com/nikil0dion/garmin-cli/internal/garminauth"
	"github.com/nikil0dion/garmin-cli/internal/secrets"
)

type StatusCmd struct{}

func (c *StatusCmd) Run(g config.Globals) error {
	cfg := g.GetConfig()

	tokens, err := secrets.LoadTokens(cfg.Account)
	if err != nil {
		fmt.Println("Not authenticated")
		return nil
	}

	fmt.Printf("Authenticated as: %s\n", tokens.Email)
	fmt.Printf("Display name: %s\n", tokens.DisplayName)

	if tokens.OAuth2ExpiresAt.After(time.Now()) {
		remaining := time.Until(tokens.OAuth2ExpiresAt)
		fmt.Printf("Token expires in: %s\n", remaining.Round(time.Minute))
	} else {
		fmt.Println("Token: expired")
	}

	return nil
}

type LoginCmd struct {
	Email    string `arg:"" help:"Garmin account email"`
	Password string `help:"Password (or enter interactively)" short:"p"`
}

func (c *LoginCmd) Run(g config.Globals) error {
	cfg := g.GetConfig()

	password := c.Password
	if password == "" {
		password = cfg.Password
	}
	if password == "" {
		return fmt.Errorf("password required (use -p flag or set in config)")
	}

	ctx := context.Background()
	opts := garminauth.LoginOptions{
		PromptMFA: garminauth.PromptMFA,
	}

	tokens, err := garminauth.LoginHeadless(ctx, c.Email, password, opts)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if err := secrets.SaveTokens(tokens); err != nil {
		return fmt.Errorf("save tokens: %w", err)
	}

	fmt.Printf("Logged in as %s\n", tokens.Email)
	return nil
}

type RefreshCmd struct {
	MinHours int `help:"Minimum hours before expiry to trigger refresh" default:"6"`
}

func (c *RefreshCmd) Run(g config.Globals) error {
	cfg := g.GetConfig()

	tokens, err := secrets.LoadTokens(cfg.Account)
	if err != nil {
		return c.doLogin(cfg)
	}

	hoursLeft := int(time.Until(tokens.OAuth2ExpiresAt).Hours())

	if hoursLeft > c.MinHours {
		fmt.Printf("Token valid for %dh, skipping refresh\n", hoursLeft)
		return nil
	}

	fmt.Printf("Token expires in %dh, refreshing...\n", hoursLeft)

	ctx := context.Background()
	newTokens, err := garminauth.RefreshOAuth2(ctx, tokens, garminauth.LoginOptions{
		Domain: tokens.Domain,
	})
	if err != nil {
		fmt.Println("Refresh failed, attempting full login...")
		return c.doLogin(cfg)
	}

	if err := secrets.SaveTokens(newTokens); err != nil {
		return fmt.Errorf("save tokens: %w", err)
	}

	fmt.Println("Token refreshed successfully")
	return nil
}

func (c *RefreshCmd) doLogin(cfg *config.Config) error {
	if cfg.Email == "" || cfg.Password == "" {
		return fmt.Errorf("email and password required in config for auto-refresh")
	}

	ctx := context.Background()
	tokens, err := garminauth.LoginHeadless(ctx, cfg.Email, cfg.Password, garminauth.LoginOptions{})
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if err := secrets.SaveTokens(tokens); err != nil {
		return fmt.Errorf("save tokens: %w", err)
	}

	fmt.Println("Logged in and token saved")
	return nil
}

type ExportCmd struct{}

func (c *ExportCmd) Run(g config.Globals) error {
	cfg := g.GetConfig()

	token, err := secrets.ExportToken(cfg.Account)
	if err != nil {
		return fmt.Errorf("export failed: %w", err)
	}

	fmt.Println("# Add to .env or docker-compose.yml:")
	fmt.Printf("GARMIN_TOKEN=%s\n", token)
	return nil
}
