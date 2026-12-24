package app

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/nicol/ggm/internal/usage"
)

type Renderer struct {
	Out   io.Writer
	JSON  bool
	Plain bool
}

func (r Renderer) Render(report *usage.Report) error {
	if r.JSON {
		enc := json.NewEncoder(r.Out)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	r.renderText(report)
	return nil
}

func (r Renderer) renderText(rep *usage.Report) {
	bold := func(s string) string { return s }
	dim := func(s string) string { return s }
	green := func(s string) string { return s }
	yellow := func(s string) string { return s }
	red := func(s string) string { return s }
	if !r.Plain {
		bold = func(s string) string { return "\033[1m" + s + "\033[0m" }
		dim = func(s string) string { return "\033[2m" + s + "\033[0m" }
		green = func(s string) string { return "\033[32m" + s + "\033[0m" }
		yellow = func(s string) string { return "\033[33m" + s + "\033[0m" }
		red = func(s string) string { return "\033[31m" + s + "\033[0m" }
	}

	fmt.Fprintf(r.Out, "%s\n", bold("GitHub Copilot usage (ggm)"))
	fmt.Fprintf(r.Out, "User:   %s\n", rep.Username)
	fmt.Fprintf(r.Out, "Period: %04d-%02d\n", rep.PeriodYear, rep.PeriodMonth)
	fmt.Fprintf(r.Out, "As of:  %s\n\n", rep.GeneratedAt.Format(time.RFC3339))

	// Included credits
	fmt.Fprintf(r.Out, "%s\n", bold("Included credits"))
	if rep.PlanName != "" {
		fmt.Fprintf(r.Out, "  Plan: %s\n", rep.PlanName)
	}
	if rep.IncludedCredits.HasLimit && rep.IncludedCredits.IncludedUnits > 0 {
		pct := rep.IncludedCredits.PercentUsed()
		bar := progressBar(pct, 28)
		colorize := green
		switch {
		case pct >= 90:
			colorize = red
		case pct >= 75:
			colorize = yellow
		}
		fmt.Fprintf(r.Out, "  %s %s\n", colorize(bar), colorize(fmt.Sprintf("%.1f%%", pct)))
		fmt.Fprintf(r.Out, "  %s / %s AI credits\n", formatNum(rep.IncludedCredits.UsedUnits), formatNum(rep.IncludedCredits.IncludedUnits))
		fmt.Fprintf(r.Out, "  Remaining: %s AI credits\n", formatNum(rep.IncludedCredits.RemainingUnits()))
	} else {
		fmt.Fprintf(r.Out, "  Used (included): %s AI credits\n", formatNum(rep.IncludedCredits.UsedUnits))
		fmt.Fprintf(r.Out, "  Total available: %s\n", dim("unknown (set --included-limit / GGM_INCLUDED_LIMIT)"))
	}
	if rep.IncludedCredits.GrossAmount > 0 || rep.IncludedCredits.NetAmount > 0 {
		fmt.Fprintf(r.Out, "  Gross: %s   Included value: %s   Net billed: %s\n",
			formatMoney(rep.IncludedCredits.GrossAmount), formatMoney(rep.IncludedCredits.DiscountAmount), formatMoney(rep.IncludedCredits.NetAmount))
	}
	for _, n := range rep.IncludedCredits.Notes {
		fmt.Fprintf(r.Out, "  Note: %s\n", dim(n))
	}
	fmt.Fprintln(r.Out)

	// Additional usage
	fmt.Fprintf(r.Out, "%s\n", bold("Additional usage"))
	if rep.AdditionalUsage.HasLimit && rep.AdditionalUsage.IncludedUnits > 0 {
		pct := (rep.AdditionalUsage.NetAmount / rep.AdditionalUsage.IncludedUnits) * 100
		if pct < 0 {
			pct = 0
		}
		bar := progressBar(pct, 28)
		colorize := green
		switch {
		case pct >= 90:
			colorize = red
		case pct >= 75:
			colorize = yellow
		}
		fmt.Fprintf(r.Out, "  %s %s\n", colorize(bar), colorize(fmt.Sprintf("%.1f%%", pct)))
		fmt.Fprintf(r.Out, "  %s / %s budget\n", formatMoney(rep.AdditionalUsage.NetAmount), formatMoney(rep.AdditionalUsage.IncludedUnits))
		remaining := rep.AdditionalUsage.IncludedUnits - rep.AdditionalUsage.NetAmount
		if remaining < 0 {
			remaining = 0
		}
		fmt.Fprintf(r.Out, "  Remaining: %s\n", formatMoney(remaining))
	} else {
		fmt.Fprintf(r.Out, "  Billed: %s\n", formatMoney(rep.AdditionalUsage.NetAmount))
		fmt.Fprintf(r.Out, "  Budget cap: %s\n", dim("unknown (set --budget-limit / GGM_BUDGET_LIMIT)"))
	}
	fmt.Fprintf(r.Out, "  Additional credits used: %s\n", formatNum(rep.AdditionalUsage.AdditionalUsed))
	for _, n := range rep.AdditionalUsage.Notes {
		fmt.Fprintf(r.Out, "  Note: %s\n", dim(n))
	}
	fmt.Fprintln(r.Out)

	// Model breakdown
	if len(rep.Models) > 0 {
		fmt.Fprintf(r.Out, "%s\n", bold("Model breakdown"))
		fmt.Fprintf(r.Out, "  %-34s %14s %14s %14s %14s\n", "Model", "Incl. credits", "Incl. usage", "Addl. credits", "Addl. usage")
		fmt.Fprintf(r.Out, "  %s\n", strings.Repeat("-", 94))
		for _, m := range rep.Models {
			name := truncate(m.Model, 34)
			fmt.Fprintf(r.Out, "  %-34s %14s %14s %14s %14s\n",
				name,
				formatNum(m.IncludedCredits),
				formatMoney(m.GrossAmount),
				formatNum(m.AdditionalCredits),
				formatMoney(m.AdditionalUsageUSD),
			)
		}
		fmt.Fprintln(r.Out)
	}

	if len(rep.Warnings) > 0 {
		fmt.Fprintf(r.Out, "%s\n", bold("Warnings"))
		for _, w := range rep.Warnings {
			fmt.Fprintf(r.Out, "  - %s\n", w)
		}
		fmt.Fprintln(r.Out)
	}
	if len(rep.Sources) > 0 {
		fmt.Fprintf(r.Out, "%s\n", dim("Sources: "+strings.Join(rep.Sources, ", ")))
	}
}

func progressBar(pct float64, width int) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int(math.Round((pct / 100) * float64(width)))
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("=", filled) + strings.Repeat("-", width-filled) + "]"
}

func formatNum(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.0001 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

func formatMoney(v float64) string {
	return fmt.Sprintf("$%.2f", v)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}
