package github

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

func (c *Client) CurrentUser(ctx context.Context) (*User, error) {
	// Prefer gh when available because it works with existing gh auth.
	if c.HasGH() && c.Token == "" {
		var u User
		if err := c.ghAPI(ctx, "/user", &u); err == nil && u.Login != "" {
			return &u, nil
		}
	}
	if c.Token == "" {
		return nil, fmt.Errorf("no token available to resolve current user; use gh auth login or provide --token")
	}
	var u User
	_, err := c.doJSON(ctx, "GET", "/user", nil, &u)
	if err != nil {
		return nil, err
	}
	if u.Login == "" {
		return nil, fmt.Errorf("github /user response missing login")
	}
	return &u, nil
}

func (c *Client) AICreditUsage(ctx context.Context, username string, year, month int) (*AICreditUsageReport, error) {
	endpoint := fmt.Sprintf("/users/%s/settings/billing/ai_credit/usage?year=%d&month=%d", url.PathEscape(username), year, month)
	var r AICreditUsageReport
	// Prefer gh for this endpoint (works with existing gh auth in practice).
	if c.HasGH() {
		if err := c.ghAPI(ctx, endpoint, &r); err == nil {
			return &r, nil
		} else {
			// fall through to direct HTTP if token exists
			if c.Token == "" {
				return nil, err
			}
		}
	}
	q := url.Values{}
	q.Set("year", strconv.Itoa(year))
	q.Set("month", strconv.Itoa(month))
	_, err := c.doJSON(ctx, "GET", "/users/"+url.PathEscape(username)+"/settings/billing/ai_credit/usage", q, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *Client) PremiumRequestUsage(ctx context.Context, username string, year, month int) (*PremiumRequestUsageReport, error) {
	endpoint := fmt.Sprintf("/users/%s/settings/billing/premium_request/usage?year=%d&month=%d", url.PathEscape(username), year, month)
	var r PremiumRequestUsageReport
	if c.HasGH() {
		if err := c.ghAPI(ctx, endpoint, &r); err == nil {
			return &r, nil
		} else if c.Token == "" {
			return nil, err
		}
	}
	q := url.Values{}
	q.Set("year", strconv.Itoa(year))
	q.Set("month", strconv.Itoa(month))
	_, err := c.doJSON(ctx, "GET", "/users/"+url.PathEscape(username)+"/settings/billing/premium_request/usage", q, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *Client) UsageSummary(ctx context.Context, username string, year, month int) (*UsageSummaryReport, error) {
	endpoint := fmt.Sprintf("/users/%s/settings/billing/usage/summary?year=%d&month=%d", url.PathEscape(username), year, month)
	var r UsageSummaryReport
	if c.HasGH() {
		if err := c.ghAPI(ctx, endpoint, &r); err == nil {
			return &r, nil
		} else if c.Token == "" {
			return nil, err
		}
	}
	q := url.Values{}
	q.Set("year", strconv.Itoa(year))
	q.Set("month", strconv.Itoa(month))
	_, err := c.doJSON(ctx, "GET", "/users/"+url.PathEscape(username)+"/settings/billing/usage/summary", q, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *Client) Budgets(ctx context.Context, username string) (*BudgetsResponse, error) {
	// The user budgets endpoint exists under /users/{username}/settings/billing/budgets
	// per the budgets doc pattern (and mirrors org endpoint). We tolerate 404/403.
	var r BudgetsResponse
	_, err := c.doJSON(ctx, "GET", "/users/"+url.PathEscape(username)+"/settings/billing/budgets", nil, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}
