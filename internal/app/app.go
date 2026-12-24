package app

import (
	"context"
	"fmt"
	"io"
	"os/exec"

	"github.com/nicol/ggm/internal/config"
	"github.com/nicol/ggm/internal/github"
	"github.com/nicol/ggm/internal/tray"
	"github.com/nicol/ggm/internal/usage"
)

type App struct {
	Cfg config.Config
	Out io.Writer
	Err io.Writer
}

func New(cfg config.Config, out, err io.Writer) *App {
	return &App{Cfg: cfg, Out: out, Err: err}
}

func (a *App) Run(ctx context.Context) error {
	client := github.New(a.Cfg.Token)

	// Token is optional if gh is available.
	if client.Token == "" {
		if _, err := exec.LookPath("gh"); err != nil {
			_, source, terr := client.ResolveToken(ctx)
			if terr != nil {
				return fmt.Errorf("gh CLI not found and no token provided: %w", terr)
			}
			_ = source
		}
	} else {
		// keep provided token
	}

	username := a.Cfg.Username
	if username == "" {
		u, err := client.CurrentUser(ctx)
		if err != nil {
			return fmt.Errorf("resolve current user (set --user to skip): %w", err)
		}
		username = u.Login
	}

	fetch := func(ctx context.Context) (*usage.Report, error) {
		return fetchReport(ctx, client, username, a.Cfg)
	}

	if a.Cfg.Tray {
		tr := tray.New(username, a.Cfg.RefreshInterval, fetch)
		tr.Logf = func(format string, args ...any) {
			fmt.Fprintf(a.Err, format+"\n", args...)
		}
		return tr.Run(ctx)
	}

	report, err := fetch(ctx)
	if err != nil {
		return err
	}
	r := Renderer{Out: a.Out, JSON: a.Cfg.JSON, Plain: a.Cfg.Plain}
	return r.Render(report)
}

func fetchReport(ctx context.Context, client *github.Client, username string, cfg config.Config) (*usage.Report, error) {
	ai, aiErr := client.AICreditUsage(ctx, username, cfg.Year, cfg.Month)
	summary, summaryErr := client.UsageSummary(ctx, username, cfg.Year, cfg.Month)
	premium, premiumErr := client.PremiumRequestUsage(ctx, username, cfg.Year, cfg.Month)

	if ai == nil && summary == nil && premium == nil {
		detail := ""
		if aiErr != nil {
			detail += fmt.Sprintf("\n- ai_credit/usage: %v", aiErr)
		}
		if summaryErr != nil {
			detail += fmt.Sprintf("\n- usage/summary: %v", summaryErr)
		}
		if premiumErr != nil {
			detail += fmt.Sprintf("\n- premium_request/usage: %v", premiumErr)
		}
		return nil, fmt.Errorf("could not fetch GitHub billing usage data for user %q.%s\n\nHints:\n- ggm uses `gh api` when available. Make sure `gh` is installed and authenticated (`gh auth status`).\n- Verify manually: gh api '/users/%s/settings/billing/ai_credit/usage?year=%d&month=%d'\n- If you pass a token, it must have permission to read your account billing/plan usage.\n- If usage is billed under an org/enterprise, personal endpoints may not apply.", username, detail, username, cfg.Year, cfg.Month)
	}

	// Auto-detect plan/included limit when not configured.
	planName := cfg.PlanName
	includedLimit := cfg.IncludedLimit
	var planWarn string
	if planName == "" || includedLimit == 0 {
		if p, err := github.DetectPlan(ctx); err == nil && p != nil {
			if planName == "" {
				planName = github.PlanDisplayName(p.Plan)
			}
			if includedLimit == 0 && p.IncludedLimit > 0 {
				includedLimit = p.IncludedLimit
			}
		} else if err != nil {
			planWarn = fmt.Sprintf("plan auto-detect unavailable: %v", err)
		}
	}

	opts := usage.BuildOptions{
		PlanName:         planName,
		IncludedLimit:    includedLimit,
		AdditionalBudget: cfg.AdditionalLimit,
	}
	report := usage.Build(username, cfg.Year, cfg.Month, ai, summary, premium, opts, aiErr, summaryErr, premiumErr)
	if planWarn != "" && includedLimit == 0 {
		report.Warnings = append(report.Warnings, planWarn)
	}

	// Persist detected/configured values for next runs.
	saveCfg := config.FileConfig{
		PlanName:        planName,
		IncludedLimit:   includedLimit,
		AdditionalLimit: cfg.AdditionalLimit,
		Username:        cfg.Username,
	}
	if saveCfg.PlanName != "" || saveCfg.IncludedLimit > 0 || saveCfg.AdditionalLimit > 0 || saveCfg.Username != "" {
		_ = config.SaveFile(saveCfg)
	}
	return report, nil
}
