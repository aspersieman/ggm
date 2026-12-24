package tray

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/nicol/ggm/internal/usage"
)

type FetchFunc func(context.Context) (*usage.Report, error)

type Tray struct {
	Username string
	Interval time.Duration
	Fetch    FetchFunc
	Logf     func(string, ...any)

	mu     sync.Mutex
	report *usage.Report
}

func New(username string, interval time.Duration, fetch FetchFunc) *Tray {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	return &Tray{Username: username, Interval: interval, Fetch: fetch}
}

func (t *Tray) Run(ctx context.Context) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("tray mode is currently supported on Linux only")
	}
	// Initial fetch so we have something to show.
	t.refresh(ctx)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go t.loop(ctx)

	icon := newStatusNotifierItem(t)
	return icon.run(ctx)
}

func (t *Tray) loop(ctx context.Context) {
	ticker := time.NewTicker(t.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.refresh(ctx)
		}
	}
}

func (t *Tray) refresh(ctx context.Context) {
	report, err := t.Fetch(ctx)
	t.mu.Lock()
	defer t.mu.Unlock()
	if err != nil {
		if t.Logf != nil {
			t.Logf("ggm: refresh failed: %v", err)
		}
		// Keep last report but mark warning.
		if t.report != nil {
			// clone-ish minimal: append warning
			cp := *t.report
			cp.Warnings = append([]string{fmt.Sprintf("refresh failed: %v", err)}, cp.Warnings...)
			cp.GeneratedAt = time.Now()
			t.report = &cp
		} else {
			t.report = &usage.Report{
				Username:    t.Username,
				GeneratedAt: time.Now(),
				Warnings:    []string{fmt.Sprintf("refresh failed: %v", err)},
			}
		}
		return
	}
	t.report = report
}

func (t *Tray) snapshot() *usage.Report {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.report == nil {
		return &usage.Report{Username: t.Username, GeneratedAt: time.Now()}
	}
	cp := *t.report
	cp.Warnings = append([]string{}, t.report.Warnings...)
	cp.Models = append([]usage.ModelBreakdown{}, t.report.Models...)
	cp.Sources = append([]string{}, t.report.Sources...)
	return &cp
}

func (t *Tray) titleAndTooltip() (string, string, string, argbIcon) {
	r := t.snapshot()
	title := "ggm"
	iconName := "" // prefer pixmap icon
	pct := 0.0
	known := false
	if r.IncludedCredits.HasLimit && r.IncludedCredits.IncludedUnits > 0 {
		pct = r.IncludedCredits.PercentUsed()
		known = true
		title = fmt.Sprintf("Copilot %.0f%%", pct)
	} else if r.IncludedCredits.UsedUnits > 0 || r.AdditionalUsage.NetAmount > 0 {
		// Unknown total; show used credits as text, keep icon neutral.
		title = fmt.Sprintf("AI %.0f", r.IncludedCredits.UsedUnits)
	} else if len(r.Warnings) > 0 {
		title = "Copilot ?"
		iconName = "dialog-warning"
	}
	tooltip := buildTooltip(r)
	return title, iconName, tooltip, makeRobotIcon(pct, known)
}

func buildTooltip(r *usage.Report) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "GitHub Copilot usage (%s)\n", r.Username)
	if r.PlanName != "" {
		fmt.Fprintf(&b, "Plan: %s\n", r.PlanName)
	}
	fmt.Fprintf(&b, "Period: %04d-%02d\n", r.PeriodYear, r.PeriodMonth)
	fmt.Fprintf(&b, "Updated: %s\n\n", r.GeneratedAt.Format("2006-01-02 15:04:05"))

	if r.IncludedCredits.HasLimit && r.IncludedCredits.IncludedUnits > 0 {
		fmt.Fprintf(&b, "Included credits: %.0f / %.0f (%.1f%%)\n", r.IncludedCredits.UsedUnits, r.IncludedCredits.IncludedUnits, r.IncludedCredits.PercentUsed())
		fmt.Fprintf(&b, "Remaining: %.0f AI credits\n", r.IncludedCredits.RemainingUnits())
	} else {
		fmt.Fprintf(&b, "Included credits used: %.0f AI credits\n", r.IncludedCredits.UsedUnits)
	}
	if r.AdditionalUsage.HasLimit && r.AdditionalUsage.IncludedUnits > 0 {
		pct := (r.AdditionalUsage.NetAmount / r.AdditionalUsage.IncludedUnits) * 100
		fmt.Fprintf(&b, "Additional usage: $%.2f / $%.2f (%.1f%%)\n", r.AdditionalUsage.NetAmount, r.AdditionalUsage.IncludedUnits, pct)
	} else {
		fmt.Fprintf(&b, "Additional usage: $%.2f (no budget cap set)\n", r.AdditionalUsage.NetAmount)
	}
	fmt.Fprintf(&b, "Additional credits: %.0f\n", r.AdditionalUsage.AdditionalUsed)

	if len(r.Models) > 0 {
		fmt.Fprintf(&b, "\nTop models:\n")
		max := 5
		if len(r.Models) < max {
			max = len(r.Models)
		}
		for i := 0; i < max; i++ {
			m := r.Models[i]
			fmt.Fprintf(&b, "- %s: incl %.0f / addl %.0f / $%.2f\n", m.Model, m.IncludedCredits, m.AdditionalCredits, m.AdditionalUsageUSD)
		}
	}
	if len(r.Warnings) > 0 {
		fmt.Fprintf(&b, "\nWarnings:\n")
		max := 2
		if len(r.Warnings) < max {
			max = len(r.Warnings)
		}
		for i := 0; i < max; i++ {
			fmt.Fprintf(&b, "- %s\n", r.Warnings[i])
		}
	}
	fmt.Fprintf(&b, "\nClick menu for actions.")
	return b.String()
}

func iconForPercent(pct float64) string {
	switch {
	case pct >= 90:
		return "dialog-error"
	case pct >= 75:
		return "dialog-warning"
	default:
		return "applications-internet"
	}
}

func formatCompact(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

func openBillingPage() {
	// Best-effort; do not fail tray.
	_ = exec.Command("xdg-open", "https://github.com/settings/billing").Start()
}
