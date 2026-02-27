package log

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/nikil0dion/garmin-cli/internal/config"
	"github.com/nikil0dion/garmin-cli/internal/format"
)

type Globals interface {
	GetConfig() *config.Config
}

type DailyCmd struct {
	Date string `arg:"" optional:"" help:"Date (YYYY-MM-DD, today, yesterday). Defaults to today."`
}

func (c *DailyCmd) Run(g interface{}) error {
	globals := g.(interface{ GetConfig() *config.Config })
	cfg := globals.GetConfig()

	date := resolveDate(c.Date)
	if err := cfg.EnsureDirs(); err != nil {
		return err
	}

	// Ensure auth is valid
	_ = exec.Command("garmin-cli", "auth", "refresh").Run()

	timestamp := time.Now().Format("2006-01-02_15-04")

	// Fetch all health data
	summary, _ := fetchGccli("health", "summary", date)
	sleep, _ := fetchGccli("health", "sleep", date)
	bb, _ := fetchGccli("health", "body-battery", date)
	stress, _ := fetchGccli("health", "stress", date)
	hr, _ := fetchGccli("health", "hr", date)

	// Save JSON
	saveJSON(cfg.JSONDir(), timestamp, "summary", summary)
	saveJSON(cfg.JSONDir(), timestamp, "sleep", sleep)
	saveJSON(cfg.JSONDir(), timestamp, "body-battery", bb)
	saveJSON(cfg.JSONDir(), timestamp, "stress", stress)
	saveJSON(cfg.JSONDir(), timestamp, "hr", hr)

	// Format reports
	var report strings.Builder
	report.WriteString(format.Sleep(sleep))
	report.WriteString("\n\n")
	report.WriteString(format.BodyBattery(bb))
	report.WriteString("\n\n")
	report.WriteString(format.Stress(stress))
	report.WriteString("\n\n")
	report.WriteString(format.Summary(summary))

	// Append to monthly markdown
	mdFile := getMonthlyFile(cfg.MarkdownDir(), date)
	entry := fmt.Sprintf(`
## %s — Daily Report
**Logged:** %s

%s

---
`, date, time.Now().Format("2006-01-02 15:04 MST"), report.String())

	if err := appendToFile(mdFile, entry); err != nil {
		return err
	}

	fmt.Println("✅ Logged Daily Report")
	fmt.Printf("   → Markdown: %s\n", mdFile)
	fmt.Printf("   → JSON: %s/%s_*.json\n", cfg.JSONDir(), timestamp)

	return nil
}

type ActivityCmd struct {
	ID string `arg:"" optional:"" help:"Activity ID. Defaults to latest."`
}

func (c *ActivityCmd) Run(g interface{}) error {
	globals := g.(interface{ GetConfig() *config.Config })
	cfg := globals.GetConfig()

	if err := cfg.EnsureDirs(); err != nil {
		return err
	}

	activityID := c.ID
	if activityID == "" {
		// Get latest activity
		list, err := fetchGccli("activities", "list", "--limit", "1")
		if err != nil {
			return fmt.Errorf("get activities: %w", err)
		}
		var activities []map[string]interface{}
		if err := json.Unmarshal(list, &activities); err != nil || len(activities) == 0 {
			return fmt.Errorf("no activities found")
		}
		if id, ok := activities[0]["activityId"].(float64); ok {
			activityID = fmt.Sprintf("%.0f", id)
		} else {
			return fmt.Errorf("no activity ID found")
		}
	}

	timestamp := time.Now().Format("2006-01-02_15-04")

	// Fetch activity data
	activity, err := fetchGccli("activity", "summary", activityID)
	if err != nil {
		return fmt.Errorf("get activity: %w", err)
	}

	saveJSON(cfg.JSONDir(), timestamp, fmt.Sprintf("activity-%s", activityID), activity)

	// Try to get splits and HR zones
	splits, _ := fetchGccli("activity", "splits", activityID)
	if len(splits) > 0 {
		saveJSON(cfg.JSONDir(), timestamp, fmt.Sprintf("activity-%s-splits", activityID), splits)
	}

	hrZones, _ := fetchGccli("activity", "hr-zones", activityID)
	if len(hrZones) > 0 {
		saveJSON(cfg.JSONDir(), timestamp, fmt.Sprintf("activity-%s-hrzones", activityID), hrZones)
	}

	// Get activity date
	var activityData map[string]interface{}
	json.Unmarshal(activity, &activityData)

	activityDate := time.Now().Format("2006-01-02")
	if startTime, ok := activityData["startTimeLocal"].(string); ok {
		activityDate = strings.Split(startTime, "T")[0]
	} else if summary, ok := activityData["summaryDTO"].(map[string]interface{}); ok {
		if startTime, ok := summary["startTimeLocal"].(string); ok {
			activityDate = strings.Split(startTime, "T")[0]
		}
	}

	activityName := "Activity"
	if name, ok := activityData["activityName"].(string); ok {
		activityName = name
	}

	// Format report
	report := format.Activity(activity)

	// Append to monthly markdown
	mdFile := getMonthlyFile(cfg.MarkdownDir(), activityDate)
	entry := fmt.Sprintf(`
## %s — Activity: %s
**Logged:** %s

%s

---
`, activityDate, activityName, time.Now().Format("2006-01-02 15:04 MST"), report)

	if err := appendToFile(mdFile, entry); err != nil {
		return err
	}

	fmt.Printf("✅ Logged Activity: %s\n", activityName)
	fmt.Printf("   → Markdown: %s\n", mdFile)
	fmt.Printf("   → JSON: %s/%s_activity-%s.json\n", cfg.JSONDir(), timestamp, activityID)

	return nil
}

type SleepCmd struct {
	Date string `arg:"" optional:"" help:"Date (YYYY-MM-DD, today, yesterday). Defaults to today."`
}

func (c *SleepCmd) Run(g interface{}) error {
	globals := g.(interface{ GetConfig() *config.Config })
	cfg := globals.GetConfig()

	date := resolveDate(c.Date)
	if err := cfg.EnsureDirs(); err != nil {
		return err
	}

	timestamp := time.Now().Format("2006-01-02_15-04")

	sleep, err := fetchGccli("health", "sleep", date)
	if err != nil {
		return err
	}

	saveJSON(cfg.JSONDir(), timestamp, "sleep", sleep)
	report := format.Sleep(sleep)

	mdFile := getMonthlyFile(cfg.MarkdownDir(), date)
	entry := fmt.Sprintf(`
## %s — Sleep Report
**Logged:** %s

%s

---
`, date, time.Now().Format("2006-01-02 15:04 MST"), report)

	if err := appendToFile(mdFile, entry); err != nil {
		return err
	}

	fmt.Println("✅ Logged Sleep Report")
	fmt.Printf("   → Markdown: %s\n", mdFile)

	return nil
}

type StressCmd struct {
	Date string `arg:"" optional:"" help:"Date (YYYY-MM-DD, today, yesterday). Defaults to today."`
}

func (c *StressCmd) Run(g interface{}) error {
	globals := g.(interface{ GetConfig() *config.Config })
	cfg := globals.GetConfig()

	date := resolveDate(c.Date)
	if err := cfg.EnsureDirs(); err != nil {
		return err
	}

	timestamp := time.Now().Format("2006-01-02_15-04")

	stress, err := fetchGccli("health", "stress", date)
	if err != nil {
		return err
	}

	saveJSON(cfg.JSONDir(), timestamp, "stress", stress)
	report := format.Stress(stress)

	mdFile := getMonthlyFile(cfg.MarkdownDir(), date)
	entry := fmt.Sprintf(`
## %s — Stress Report
**Logged:** %s

%s

---
`, date, time.Now().Format("2006-01-02 15:04 MST"), report)

	if err := appendToFile(mdFile, entry); err != nil {
		return err
	}

	fmt.Println("✅ Logged Stress Report")
	fmt.Printf("   → Markdown: %s\n", mdFile)

	return nil
}

type SummaryCmd struct {
	Date string `arg:"" optional:"" help:"Date (YYYY-MM-DD, today, yesterday). Defaults to today."`
}

func (c *SummaryCmd) Run(g interface{}) error {
	globals := g.(interface{ GetConfig() *config.Config })
	cfg := globals.GetConfig()

	date := resolveDate(c.Date)
	if err := cfg.EnsureDirs(); err != nil {
		return err
	}

	timestamp := time.Now().Format("2006-01-02_15-04")

	summary, err := fetchGccli("health", "summary", date)
	if err != nil {
		return err
	}

	saveJSON(cfg.JSONDir(), timestamp, "summary", summary)
	report := format.Summary(summary)

	mdFile := getMonthlyFile(cfg.MarkdownDir(), date)
	entry := fmt.Sprintf(`
## %s — Summary
**Logged:** %s

%s

---
`, date, time.Now().Format("2006-01-02 15:04 MST"), report)

	if err := appendToFile(mdFile, entry); err != nil {
		return err
	}

	fmt.Println("✅ Logged Summary")
	fmt.Printf("   → Markdown: %s\n", mdFile)

	return nil
}

// Helper functions

func resolveDate(s string) string {
	s = strings.TrimSpace(s)
	now := time.Now()

	switch strings.ToLower(s) {
	case "", "today":
		return now.Format("2006-01-02")
	case "yesterday":
		return now.AddDate(0, 0, -1).Format("2006-01-02")
	default:
		return s
	}
}

func fetchGccli(args ...string) (json.RawMessage, error) {
	allArgs := append([]string{"--json"}, args...)
	cmd := exec.Command("gccli", allArgs...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gccli %v: %s", args, stderr.String())
	}

	return json.RawMessage(stdout.Bytes()), nil
}

func saveJSON(dir, timestamp, name string, data json.RawMessage) error {
	if len(data) == 0 {
		return nil
	}
	filename := filepath.Join(dir, fmt.Sprintf("%s_%s.json", timestamp, name))
	return os.WriteFile(filename, data, 0644)
}

func getMonthlyFile(dir, date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		t = time.Now()
	}
	yearMonth := t.Format("2006-01")
	filename := filepath.Join(dir, fmt.Sprintf("%s.md", yearMonth))

	// Create header if file doesn't exist
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		monthName := t.Format("January 2006")
		header := fmt.Sprintf(`# Garmin Data — %s

Health and activity logs from Garmin Connect.

---
`, monthName)
		os.WriteFile(filename, []byte(header), 0644)
	}

	return filename
}

func appendToFile(filename, content string) error {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}
