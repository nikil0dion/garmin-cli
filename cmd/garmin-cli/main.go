package main

import (
	"context"
	"fmt"
	"os"

	"github.com/alecthomas/kong"

	"github.com/nikil0dion/garmin-cli/internal/auth"
	"github.com/nikil0dion/garmin-cli/internal/config"
	"github.com/nikil0dion/garmin-cli/internal/log"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type Globals struct {
	Context context.Context
	Config  *config.Config
}

func (g *Globals) GetConfig() *config.Config {
	return g.Config
}

type CLI struct {
	Config  string `help:"Config file path" type:"path" env:"GARMIN_CONFIG"`
	Verbose bool   `help:"Verbose output" short:"v"`
	Version kong.VersionFlag `help:"Print version" name:"version"`

	Auth AuthCmd `cmd:"" help:"Authentication commands"`
	Log  LogCmd  `cmd:"" help:"Log health data to markdown"`
}

type AuthCmd struct {
	Status  auth.StatusCmd  `cmd:"" help:"Show auth status"`
	Login   auth.LoginCmd   `cmd:"" help:"Login to Garmin Connect"`
	Refresh auth.RefreshCmd `cmd:"" help:"Refresh auth token if needed"`
	Export  auth.ExportCmd  `cmd:"" help:"Export token for GARMIN_TOKEN env"`
}

type LogCmd struct {
	Daily    log.DailyCmd    `cmd:"" help:"Log full daily health report"`
	Activity log.ActivityCmd `cmd:"" help:"Log activity details"`
	Sleep    log.SleepCmd    `cmd:"" help:"Log sleep data"`
	Stress   log.StressCmd   `cmd:"" help:"Log stress data"`
	Summary  log.SummaryCmd  `cmd:"" help:"Log quick health summary"`
}

func main() {
	versionStr := fmt.Sprintf("garmin-cli %s (%s) built %s", version, commit, date)

	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	g := &Globals{
		Context: context.Background(),
		Config:  cfg,
	}

	var cli CLI
	parser := kong.Parse(&cli,
		kong.Name("garmin-cli"),
		kong.Description("Garmin Connect CLI with logging and formatting"),
		kong.UsageOnError(),
		kong.Vars{"version": versionStr},
		kong.BindTo(g, (*config.Globals)(nil)),
	)

	// Reload config if custom path specified
	if cli.Config != "" {
		cfg, err = config.Load(cli.Config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "config error: %v\n", err)
			os.Exit(1)
		}
		g.Config = cfg
	}

	err = parser.Run(g)
	parser.FatalIfErrorf(err)
}
