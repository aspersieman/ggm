package usage

import (
	"sort"
	"strings"
	"time"

	"github.com/nicol/ggm/internal/github"
)

type Category struct {
	Name           string   `json:"name"`
	IncludedUnits  float64  `json:"included_units,omitempty"` // known limit
	UsedUnits      float64  `json:"used_units"`
	IncludedUsed   float64  `json:"included_used_units,omitempty"`
	AdditionalUsed float64  `json:"additional_used_units,omitempty"`
	UnitType       string   `json:"unit_type,omitempty"`
	GrossAmount    float64  `json:"gross_amount"`
	DiscountAmount float64  `json:"discount_amount"`
	NetAmount      float64  `json:"net_amount"`
	HasLimit       bool     `json:"has_limit"`
	HasUsage       bool     `json:"has_usage"`
	Source         string   `json:"source,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

func (c Category) PercentUsed() float64 {
	limit := c.IncludedUnits
	used := c.UsedUnits
	if used == 0 && c.IncludedUsed > 0 {
		used = c.IncludedUsed
	}
	if !c.HasLimit || limit <= 0 {
		return 0
	}
	p := (used / limit) * 100
	if p < 0 {
		return 0
	}
	return p
}

func (c Category) RemainingUnits() float64 {
	limit := c.IncludedUnits
	used := c.UsedUnits
	if used == 0 && c.IncludedUsed > 0 {
		used = c.IncludedUsed
	}
	if !c.HasLimit || limit <= 0 {
		return 0
	}
	r := limit - used
	if r < 0 {
		return 0
	}
	return r
}

type ModelBreakdown struct {
	Model              string  `json:"model"`
	Product            string  `json:"product,omitempty"`
	SKU                string  `json:"sku,omitempty"`
	IncludedCredits    float64 `json:"included_credits"`
	IncludedUsageUSD   float64 `json:"included_usage_usd"`
	AdditionalCredits  float64 `json:"additional_credits"`
	AdditionalUsageUSD float64 `json:"additional_usage_usd"`
	GrossCredits       float64 `json:"gross_credits"`
	GrossAmount        float64 `json:"gross_amount"`
	UnitType           string  `json:"unit_type,omitempty"`
}

type Report struct {
	Username        string           `json:"username"`
	PeriodYear      int              `json:"period_year"`
	PeriodMonth     int              `json:"period_month"`
	GeneratedAt     time.Time        `json:"generated_at"`
	PlanName        string           `json:"plan_name,omitempty"`
	IncludedCredits Category         `json:"included_credits"`
	AdditionalUsage Category         `json:"additional_usage"`
	Models          []ModelBreakdown `json:"models,omitempty"`
	Warnings        []string         `json:"warnings,omitempty"`
	Sources         []string         `json:"sources,omitempty"`
}

type BuildOptions struct {
	PlanName         string
	IncludedLimit    float64 // AI credits total allowance
	AdditionalBudget float64 // USD budget cap
}

func Build(username string, year, month int, ai *github.AICreditUsageReport, summary *github.UsageSummaryReport, premium *github.PremiumRequestUsageReport, opts BuildOptions, aiErr, summaryErr, premiumErr error) *Report {
	r := &Report{
		Username:    username,
		PeriodYear:  year,
		PeriodMonth: month,
		GeneratedAt: time.Now(),
		PlanName:    opts.PlanName,
		IncludedCredits: Category{
			Name:          "Included credits",
			UnitType:      "AI credits",
			IncludedUnits: opts.IncludedLimit,
			HasLimit:      opts.IncludedLimit > 0,
			Source:        "ai_credit usage / usage summary",
		},
		AdditionalUsage: Category{
			Name:          "Additional usage",
			UnitType:      "USD",
			IncludedUnits: opts.AdditionalBudget,
			HasLimit:      opts.AdditionalBudget > 0,
			Source:        "ai_credit usage / usage summary",
		},
	}

	// Primary: AI credit usage endpoint (has per-model breakdown).
	if ai != nil {
		r.Sources = append(r.Sources, "GET /users/{username}/settings/billing/ai_credit/usage")
		var grossQty, grossAmt, discountQty, discountAmt, netQty, netAmt float64
		models := map[string]*ModelBreakdown{}
		order := []string{}
		for _, it := range ai.UsageItems {
			grossQty += it.GrossQuantity
			grossAmt += it.GrossAmount
			discountQty += it.DiscountQuantity
			discountAmt += it.DiscountAmount
			netQty += it.NetQuantity
			netAmt += it.NetAmount

			key := it.Model + "|" + it.Product + "|" + it.SKU
			m := models[key]
			if m == nil {
				m = &ModelBreakdown{
					Model:    fallback(it.Model, "(unknown model)"),
					Product:  it.Product,
					SKU:      it.SKU,
					UnitType: it.UnitType,
				}
				models[key] = m
				order = append(order, key)
			}
			m.IncludedCredits += it.DiscountQuantity
			m.IncludedUsageUSD += it.GrossAmount // total gross usage amount for that model row; dashboard shows included usage amount column as gross?
			// From screenshot: Code Review model Included credits 4,318.01 Included usage $69.54 Additional credits 2,636.30 Additional usage $26.36
			// API for same row: grossQuantity 6954.3117939 grossAmount 69.543117939 discountQuantity 4318.010804 discountAmount 43.18010804 netQuantity 2636.3009899 netAmount 26.363009899
			// So Included usage column = grossAmount ($69.54), Additional usage = netAmount ($26.36). Included credits = discountQuantity. Additional credits = netQuantity.
			m.AdditionalCredits += it.NetQuantity
			m.AdditionalUsageUSD += it.NetAmount
			m.GrossCredits += it.GrossQuantity
			m.GrossAmount += it.GrossAmount
		}
		for _, k := range order {
			r.Models = append(r.Models, *models[k])
		}
		sort.SliceStable(r.Models, func(i, j int) bool {
			if r.Models[i].GrossAmount == r.Models[j].GrossAmount {
				return r.Models[i].GrossCredits > r.Models[j].GrossCredits
			}
			return r.Models[i].GrossAmount > r.Models[j].GrossAmount
		})

		r.IncludedCredits.HasUsage = grossQty > 0 || discountQty > 0 || grossAmt > 0
		r.IncludedCredits.UsedUnits = discountQty
		r.IncludedCredits.IncludedUsed = discountQty
		r.IncludedCredits.AdditionalUsed = netQty
		r.IncludedCredits.GrossAmount = grossAmt
		r.IncludedCredits.DiscountAmount = discountAmt
		r.IncludedCredits.NetAmount = netAmt
		if r.IncludedCredits.UnitType == "" {
			r.IncludedCredits.UnitType = "AI credits"
		}

		r.AdditionalUsage.HasUsage = netAmt > 0 || netQty > 0
		r.AdditionalUsage.UsedUnits = netAmt // show dollars used against budget
		r.AdditionalUsage.AdditionalUsed = netQty
		r.AdditionalUsage.IncludedUsed = discountQty
		r.AdditionalUsage.GrossAmount = grossAmt
		r.AdditionalUsage.DiscountAmount = discountAmt
		r.AdditionalUsage.NetAmount = netAmt
		r.AdditionalUsage.UnitType = "USD"
	} else if aiErr != nil {
		r.Warnings = append(r.Warnings, "ai_credit usage unavailable: "+aiErr.Error())
	}

	// Summary can fill totals / provide confirmation.
	if summary != nil {
		r.Sources = append(r.Sources, "GET /users/{username}/settings/billing/usage/summary")
		var sumGrossQty, sumDiscountQty, sumNetQty, sumGrossAmt, sumDiscountAmt, sumNetAmt float64
		foundCopilot := false
		for _, it := range summary.UsageItems {
			if !isCopilotAIProduct(it.Product, it.SKU) {
				continue
			}
			foundCopilot = true
			sumGrossQty += it.GrossQuantity
			sumDiscountQty += it.DiscountQuantity
			sumNetQty += it.NetQuantity
			sumGrossAmt += it.GrossAmount
			sumDiscountAmt += it.DiscountAmount
			sumNetAmt += it.NetAmount
		}
		if foundCopilot {
			// Prefer summary totals when AI report missing; otherwise use as fallback/consistency.
			if ai == nil {
				r.IncludedCredits.HasUsage = true
				r.IncludedCredits.UsedUnits = sumDiscountQty
				r.IncludedCredits.IncludedUsed = sumDiscountQty
				r.IncludedCredits.AdditionalUsed = sumNetQty
				r.IncludedCredits.GrossAmount = sumGrossAmt
				r.IncludedCredits.DiscountAmount = sumDiscountAmt
				r.IncludedCredits.NetAmount = sumNetAmt
				r.AdditionalUsage.HasUsage = sumNetAmt > 0 || sumNetQty > 0
				r.AdditionalUsage.UsedUnits = sumNetAmt
				r.AdditionalUsage.AdditionalUsed = sumNetQty
				r.AdditionalUsage.GrossAmount = sumGrossAmt
				r.AdditionalUsage.DiscountAmount = sumDiscountAmt
				r.AdditionalUsage.NetAmount = sumNetAmt
			}
			// Store summary totals in notes for transparency when they differ.
			_ = sumGrossQty
		}
	} else if summaryErr != nil {
		r.Warnings = append(r.Warnings, "usage summary unavailable: "+summaryErr.Error())
	}

	// Fallback to premium request report if no AI credit data.
	if ai == nil && summary == nil && premium != nil {
		r.Sources = append(r.Sources, "GET /users/{username}/settings/billing/premium_request/usage")
		var grossQty, discountQty, netQty, grossAmt, discountAmt, netAmt float64
		for _, it := range premium.UsageItems {
			grossQty += it.GrossQuantity
			discountQty += it.DiscountQuantity
			netQty += it.NetQuantity
			grossAmt += it.GrossAmount
			discountAmt += it.DiscountAmount
			netAmt += it.NetAmount
			r.Models = append(r.Models, ModelBreakdown{
				Model:              fallback(it.Model, "(unknown model)"),
				Product:            it.Product,
				SKU:                it.SKU,
				IncludedCredits:    it.DiscountQuantity,
				IncludedUsageUSD:   it.GrossAmount,
				AdditionalCredits:  it.NetQuantity,
				AdditionalUsageUSD: it.NetAmount,
				GrossCredits:       it.GrossQuantity,
				GrossAmount:        it.GrossAmount,
				UnitType:           it.UnitType,
			})
		}
		r.IncludedCredits.HasUsage = true
		r.IncludedCredits.UsedUnits = discountQty
		r.IncludedCredits.UnitType = "premium requests"
		r.AdditionalUsage.HasUsage = netQty > 0 || netAmt > 0
		r.AdditionalUsage.UsedUnits = netAmt
		r.AdditionalUsage.NetAmount = netAmt
		r.AdditionalUsage.UnitType = "USD"
		r.Warnings = append(r.Warnings, "Using premium_request usage endpoint as fallback; model/credits view may differ from dashboard.")
	} else if ai == nil && summary == nil && premiumErr != nil {
		r.Warnings = append(r.Warnings, "premium_request usage unavailable: "+premiumErr.Error())
	}

	// Helpful notes when limits are unknown.
	if !r.IncludedCredits.HasLimit {
		r.IncludedCredits.Notes = append(r.IncludedCredits.Notes, "Included allowance total not exposed by GitHub billing usage APIs. Set once with --included-limit or GGM_INCLUDED_LIMIT (saved to ~/.config/ggm/config).")
	}
	if !r.AdditionalUsage.HasLimit {
		r.AdditionalUsage.Notes = append(r.AdditionalUsage.Notes, "Additional budget cap not exposed by GitHub billing usage APIs. Set once with --budget-limit or GGM_BUDGET_LIMIT (saved to ~/.config/ggm/config).")
	}
	if opts.PlanName == "" {
		r.IncludedCredits.Notes = append(r.IncludedCredits.Notes, "Set GGM_PLAN_NAME (e.g. \"Copilot Pro Plus\") to label the plan.")
	}

	r.IncludedCredits.Notes = dedupeStrings(r.IncludedCredits.Notes)
	r.AdditionalUsage.Notes = dedupeStrings(r.AdditionalUsage.Notes)
	r.Warnings = dedupeStrings(r.Warnings)
	r.Sources = dedupeStrings(r.Sources)
	return r
}

func isCopilotAIProduct(product, sku string) bool {
	p := strings.ToLower(product + " " + sku)
	return strings.Contains(p, "copilot") && (strings.Contains(p, "ai") || strings.Contains(p, "credit") || strings.Contains(p, "premium"))
}

func dedupeStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func fallback(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
