package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type FileConfig struct {
	PlanName        string  `json:"plan_name"`
	IncludedLimit   float64 `json:"included_limit"`
	AdditionalLimit float64 `json:"additional_limit"`
	Username        string  `json:"username"`
}

func ConfigDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "ggm")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".config", "ggm")
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config")
}

func LoadFile() FileConfig {
	cfg := FileConfig{}
	f, err := os.Open(ConfigPath())
	if err != nil {
		return cfg
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(strings.Trim(v, "\"'"))
		switch k {
		case "GGM_PLAN_NAME", "plan_name":
			cfg.PlanName = v
		case "GGM_INCLUDED_LIMIT", "included_limit":
			cfg.IncludedLimit, _ = strconv.ParseFloat(v, 64)
		case "GGM_BUDGET_LIMIT", "budget_limit", "additional_limit":
			cfg.AdditionalLimit, _ = strconv.ParseFloat(v, 64)
		case "GGM_USER", "user", "username":
			cfg.Username = v
		}
	}
	return cfg
}

func SaveFile(cfg FileConfig) error {
	if err := os.MkdirAll(ConfigDir(), 0o755); err != nil {
		return err
	}
	path := ConfigPath()
	tmp := path + ".tmp"
	content := "# ggm config\n" +
		"# These values are not exposed by GitHub billing usage APIs; set once for progress bars.\n" +
		"plan_name=" + cfg.PlanName + "\n" +
		"included_limit=" + formatFloat(cfg.IncludedLimit) + "\n" +
		"budget_limit=" + formatFloat(cfg.AdditionalLimit) + "\n" +
		"username=" + cfg.Username + "\n"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func formatFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
