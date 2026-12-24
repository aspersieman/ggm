package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.github.com"
	apiVersion     = "2022-11-28"
)

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func New(token string) *Client {
	return &Client{
		BaseURL: defaultBaseURL,
		Token:   strings.TrimSpace(token),
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *Client) ResolveToken(ctx context.Context) (string, string, error) {
	if strings.TrimSpace(c.Token) != "" {
		return c.Token, "provided", nil
	}
	// Fallback to gh auth token if available.
	cmd := exec.CommandContext(ctx, "gh", "auth", "token")
	out, err := cmd.Output()
	if err == nil {
		tok := strings.TrimSpace(string(out))
		if tok != "" {
			c.Token = tok
			return tok, "gh auth token", nil
		}
	}
	return "", "", errors.New("no GitHub token found; provide --token, set GGM_TOKEN/GITHUB_TOKEN, or authenticate with `gh auth login`")
}

func (c *Client) HasGH() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

func (c *Client) ghAPI(ctx context.Context, endpoint string, out any) error {
	cmd := exec.CommandContext(ctx, "gh", "api", "-H", "Accept: application/vnd.github+json", endpoint)
	b, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			msg := strings.TrimSpace(string(ee.Stderr))
			if msg == "" {
				msg = err.Error()
			}
			return &APIError{StatusCode: 0, Message: msg, Path: endpoint}
		}
		return err
	}
	if out == nil {
		return nil
	}
	if len(bytesTrimSpace(b)) == 0 {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("decode gh api %s: %w", endpoint, err)
	}
	return nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, out any) (int, error) {
	if c.Token == "" {
		return 0, errors.New("missing GitHub token")
	}
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "ggm")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Try to extract message from JSON error.
		var e struct {
			Message          string `json:"message"`
			DocumentationURL string `json:"documentation_url"`
		}
		msg := strings.TrimSpace(string(b))
		if json.Unmarshal(b, &e) == nil && e.Message != "" {
			msg = e.Message
		}
		if msg == "" {
			msg = resp.Status
		}
		return resp.StatusCode, &APIError{StatusCode: resp.StatusCode, Message: msg, Path: path}
	}
	if out == nil {
		return resp.StatusCode, nil
	}
	if len(bytesTrimSpace(b)) == 0 {
		return resp.StatusCode, nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return resp.StatusCode, fmt.Errorf("decode %s: %w", path, err)
	}
	return resp.StatusCode, nil
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}

type APIError struct {
	StatusCode int
	Message    string
	Path       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("github api %s: %s (http %d)", e.Path, e.Message, e.StatusCode)
}

func IsNotFound(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.StatusCode == 404
}

func IsForbidden(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && (ae.StatusCode == 403 || ae.StatusCode == 401)
}
