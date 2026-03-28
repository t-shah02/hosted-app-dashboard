package main

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

var dashboardTpl *template.Template

func dashboardTemplatePath() string {
	if p := strings.TrimSpace(os.Getenv("DASHBOARD_HTML_PATH")); p != "" {
		return p
	}
	return filepath.Join("assets", "dashboard.html") // relative to cwd / container WORKDIR
}

func loadDashboardTemplate() error {
	path := dashboardTemplatePath()
	t, err := template.New(filepath.Base(path)).Funcs(template.FuncMap{
		"statusClass": func(status string) string {
			s := strings.ToLower(strings.TrimSpace(status))
			switch {
			case strings.Contains(s, "running"), strings.Contains(s, "started"), strings.Contains(s, "healthy"):
				return "running"
			case strings.Contains(s, "exit"), strings.Contains(s, "stop"):
				return "exited"
			case strings.Contains(s, "degrad"), strings.Contains(s, "unhealthy"):
				return "degraded"
			default:
				return ""
			}
		},
		"fqdnURL": func(fqdn string) string {
			f := strings.TrimSpace(fqdn)
			if f == "" {
				return ""
			}
			if strings.HasPrefix(f, "http://") || strings.HasPrefix(f, "https://") {
				return f
			}
			return "https://" + f
		},
		"trimCommit": func(s string) string {
			s = strings.TrimSpace(s)
			if len(s) > 12 {
				return s[:12]
			}
			return s
		},
	}).ParseFiles(path)
	if err != nil {
		return fmt.Errorf("parse dashboard template %q: %w", path, err)
	}
	dashboardTpl = t
	return nil
}
