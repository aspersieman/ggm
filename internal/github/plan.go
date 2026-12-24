package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type PlanInfo struct {
	Plan          string  `json:"plan"`
	IncludedLimit float64 `json:"included_limit"`
	Source        string  `json:"source"`
}

func DetectPlan(ctx context.Context) (*PlanInfo, error) {
	token, err := readCopilotOAuthToken()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://github.com", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "ggm")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github.com plan lookup failed: http %d", resp.StatusCode)
	}
	var payload struct {
		CopilotPlan string `json:"copilot_plan"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		return nil, fmt.Errorf("parse github.com plan response: %w", err)
	}
	plan := strings.TrimSpace(payload.CopilotPlan)
	if plan == "" {
		return nil, fmt.Errorf("copilot_plan not found in github.com response")
	}
	return &PlanInfo{
		Plan:          plan,
		IncludedLimit: includedLimitForPlan(plan),
		Source:        "github.com (copilot oauth token from ~/.config/github-copilot/apps.json)",
	}, nil
}

func readCopilotOAuthToken() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, ".config", "github-copilot", "apps.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	// Format can vary. Try array of objects, then map.
	var arr []map[string]any
	if err := json.Unmarshal(b, &arr); err == nil {
		for _, m := range arr {
			if tok := tokenFromMap(m); tok != "" {
				return tok, nil
			}
		}
	}
	var obj map[string]any
	if err := json.Unmarshal(b, &obj); err == nil {
		// Could be {"github.com": {...}} or {"oauth_token": "..."}
		if tok := tokenFromMap(obj); tok != "" {
			return tok, nil
		}
		for _, v := range obj {
			if m, ok := v.(map[string]any); ok {
				if tok := tokenFromMap(m); tok != "" {
					return tok, nil
				}
			}
		}
	}
	return "", fmt.Errorf("no oauth_token found in %s", path)
}

func tokenFromMap(m map[string]any) string {
	for _, k := range []string{"oauth_token", "oauthToken", "token"} {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func includedLimitForPlan(plan string) float64 {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "pro":
		return 1500
	case "pro_plus", "pro-plus", "proplus":
		return 7000
	case "max":
		return 20000
	case "business":
		return 1900
	case "enterprise":
		return 3900
	default:
		return 0
	}
}

func PlanDisplayName(plan string) string {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "pro":
		return "Copilot Pro"
	case "pro_plus", "pro-plus", "proplus":
		return "Copilot Pro Plus"
	case "max":
		return "Copilot Max"
	case "business":
		return "Copilot Business"
	case "enterprise":
		return "Copilot Enterprise"
	case "free":
		return "Copilot Free"
	default:
		if plan == "" {
			return ""
		}
		return "Copilot " + plan
	}
}
