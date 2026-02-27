package auth

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nikil0dion/garmin-cli/internal/config"
)

type Globals interface {
	GetConfig() *config.Config
}

type StatusCmd struct{}

func (c *StatusCmd) Run(g interface{}) error {
	out, err := runGccli("auth", "status")
	if err != nil {
		fmt.Println("Not authenticated")
		return nil
	}
	fmt.Print(out)
	return nil
}

type LoginCmd struct {
	Email    string `arg:"" help:"Garmin account email"`
	Headless bool   `help:"Use headless login" default:"true"`
}

func (c *LoginCmd) Run(g interface{}) error {
	args := []string{"auth", "login", c.Email}
	if c.Headless {
		args = append(args, "--headless")
	}

	cmd := exec.Command("gccli", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type RefreshCmd struct {
	MinHours int `help:"Minimum hours before expiry to trigger refresh" default:"6"`
}

func (c *RefreshCmd) Run(g interface{}) error {
	out, err := runGccli("auth", "status")
	if err != nil {
		return c.doLogin(g)
	}

	hoursLeft := parseExpiryHours(out)
	if hoursLeft < 0 {
		fmt.Println("Could not parse token expiry, attempting refresh...")
		return c.doLogin(g)
	}

	if hoursLeft > c.MinHours {
		fmt.Printf("Token valid for %dh, skipping refresh\n", hoursLeft)
		return nil
	}

	fmt.Printf("Token expires in %dh, refreshing...\n", hoursLeft)
	return c.doLogin(g)
}

func (c *RefreshCmd) doLogin(g interface{}) error {
	globals, ok := g.(interface{ GetConfig() *config.Config })
	if !ok {
		return fmt.Errorf("invalid globals type")
	}

	cfg := globals.GetConfig()
	if cfg.Email == "" || cfg.Password == "" {
		return fmt.Errorf("email and password required in config for auto-refresh")
	}

	cmd := exec.Command("gccli", "auth", "login", cfg.Email, "--headless")
	cmd.Stdin = strings.NewReader(cfg.Password + "\n")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("login failed: %s", stderr.String())
	}

	fmt.Println("Token refreshed successfully")
	return nil
}

func runGccli(args ...string) (string, error) {
	cmd := exec.Command("gccli", args...)
	out, err := cmd.Output()
	return string(out), err
}

var expiryRe = regexp.MustCompile(`Expires at:\s*(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})`)

func parseExpiryHours(status string) int {
	match := expiryRe.FindStringSubmatch(status)
	if len(match) < 2 {
		return -1
	}

	expiry, err := time.Parse("2006-01-02T15:04:05", match[1])
	if err != nil {
		return -1
	}

	hours := int(time.Until(expiry).Hours())
	if hours < 0 {
		return 0
	}
	return hours
}

func parseHoursFromStatus(status string) int {
	re := regexp.MustCompile(`(\d+)h`)
	match := re.FindStringSubmatch(status)
	if len(match) < 2 {
		return -1
	}
	h, _ := strconv.Atoi(match[1])
	return h
}
