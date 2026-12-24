package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/nicol/ggm/internal/app"
	"github.com/nicol/ggm/internal/config"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("ggm", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	cfg := config.Default()
	fs.StringVar(&cfg.Token, "token", cfg.Token, "GitHub token (optional; gh CLI auth is preferred)")
	fs.StringVar(&cfg.Username, "user", cfg.Username, "GitHub username (default: authenticated user)")
	fs.BoolVar(&cfg.Tray, "tray", false, "Run as a system tray applet")
	fs.DurationVar(&cfg.RefreshInterval, "interval", cfg.RefreshInterval, "Refresh interval for tray mode")
	fs.BoolVar(&cfg.JSON, "json", false, "Output JSON (CLI mode)")
	fs.BoolVar(&cfg.Plain, "plain", false, "Plain output without colors")
	fs.IntVar(&cfg.Year, "year", 0, "Year to report (default: current year)")
	fs.IntVar(&cfg.Month, "month", 0, "Month to report, 1-12 (default: current month)")
	fs.StringVar(&cfg.PlanName, "plan", cfg.PlanName, "Plan label to display (or set GGM_PLAN_NAME)")
	fs.Float64Var(&cfg.IncludedLimit, "included-limit", cfg.IncludedLimit, "Included AI credits allowance for progress bar (or set GGM_INCLUDED_LIMIT)")
	fs.Float64Var(&cfg.AdditionalLimit, "budget-limit", cfg.AdditionalLimit, "Additional usage USD budget cap for progress bar (or set GGM_BUDGET_LIMIT)")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "Print version and exit")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "ggm - GitHub Copilot usage monitor\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  ggm [flags]\n\nFlags:\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nData source:\n  Uses `gh api` when available (recommended; works with your existing gh auth). Falls back to direct HTTPS with --token/GGM_TOKEN/GITHUB_TOKEN.\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n  ggm\n  ggm --json\n  ggm --tray\n  ggm --tray --interval 5m\n")
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if cfg.ShowVersion {
		fmt.Println(app.VersionString())
		return 0
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Apply env/config defaults if flags not set.
	fileCfg := config.LoadFile()
	if cfg.Token == "" {
		cfg.Token = strings.TrimSpace(os.Getenv("GGM_TOKEN"))
	}
	if cfg.Token == "" {
		cfg.Token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}
	if cfg.Username == "" {
		cfg.Username = strings.TrimSpace(os.Getenv("GGM_USER"))
	}
	if cfg.Username == "" {
		cfg.Username = fileCfg.Username
	}
	if cfg.PlanName == "" {
		cfg.PlanName = strings.TrimSpace(os.Getenv("GGM_PLAN_NAME"))
	}
	if cfg.PlanName == "" {
		cfg.PlanName = fileCfg.PlanName
	}
	if cfg.IncludedLimit == 0 {
		if v := strings.TrimSpace(os.Getenv("GGM_INCLUDED_LIMIT")); v != "" {
			fmt.Sscanf(v, "%f", &cfg.IncludedLimit)
		}
	}
	if cfg.IncludedLimit == 0 {
		cfg.IncludedLimit = fileCfg.IncludedLimit
	}
	if cfg.AdditionalLimit == 0 {
		if v := strings.TrimSpace(os.Getenv("GGM_BUDGET_LIMIT")); v != "" {
			fmt.Sscanf(v, "%f", &cfg.AdditionalLimit)
		}
	}
	if cfg.AdditionalLimit == 0 {
		cfg.AdditionalLimit = fileCfg.AdditionalLimit
	}

	// Validate month/year.
	now := time.Now()
	if cfg.Year == 0 {
		cfg.Year = now.Year()
	}
	if cfg.Month == 0 {
		cfg.Month = int(now.Month())
	}
	if cfg.Month < 1 || cfg.Month > 12 {
		fmt.Fprintln(os.Stderr, "error: --month must be between 1 and 12")
		return 2
	}
	if cfg.Year < 2000 || cfg.Year > 9999 {
		fmt.Fprintln(os.Stderr, "error: --year is invalid")
		return 2
	}
	if cfg.RefreshInterval <= 0 {
		cfg.RefreshInterval = 5 * time.Minute
	}

	a := app.New(cfg, os.Stdout, os.Stderr)
	if err := a.Run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}
