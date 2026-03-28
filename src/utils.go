package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// Shared Transport so idle connections to the same Coolify host are reused across requests.
var coolifyHTTPClient = func() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 100
	tr.MaxIdleConnsPerHost = 10
	tr.IdleConnTimeout = 90 * time.Second
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: tr,
	}
}()

type CoolifyClient struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func NewCoolifyClientFromEnv() *CoolifyClient {
	return &CoolifyClient{
		BaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("COOLIFY_API_URL")), "/"),
		Token:   strings.TrimSpace(os.Getenv("COOLIFY_API_TOKEN")),
		HTTP:    coolifyHTTPClient,
	}
}

func joinURL(base, p string) string {
	b := strings.TrimRight(base, "/")
	p = strings.TrimLeft(p, "/")
	if b == "" {
		return p
	}
	return b + "/" + p
}

func (c *CoolifyClient) GetCoolifyHealth(ctx context.Context) HealthResult {
	if c.BaseURL == "" {
		return HealthResult{Error: "COOLIFY_API_URL is not set"}
	}
	u := joinURL(c.BaseURL, "health")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return HealthResult{Error: err.Error()}
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return HealthResult{Error: err.Error()}
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return HealthResult{HTTPStatus: resp.StatusCode, Error: err.Error()}
	}
	body := strings.TrimSpace(string(b))
	return HealthResult{
		HTTPStatus: resp.StatusCode,
		Body:       body,
		OK:         resp.StatusCode == http.StatusOK,
	}
}

func (c *CoolifyClient) ListApplications(ctx context.Context) ([]Application, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("COOLIFY_API_URL is not set")
	}
	if c.Token == "" {
		return nil, fmt.Errorf("COOLIFY_API_TOKEN is not set")
	}
	u := joinURL(c.BaseURL, "v1/applications")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coolify: HTTP %d: %s", resp.StatusCode, string(body))
	}
	var apps []Application
	if err := json.Unmarshal(body, &apps); err != nil {
		return nil, fmt.Errorf("decode applications: %w", err)
	}
	return apps, nil
}

func uniqueApplicationTypes(apps []Application) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, a := range apps {
		t := strings.TrimSpace(a.BuildPack)
		if t == "" {
			t = "(no build pack)"
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

func (c *CoolifyClient) FetchDashboard(ctx context.Context) DashboardResponse {
	out := DashboardResponse{}
	if c.BaseURL == "" {
		out.ConfigError = "COOLIFY_API_URL is not set"
	}
	out.CoolifyHealth = c.GetCoolifyHealth(ctx)
	apps, err := c.ListApplications(ctx)
	if err != nil {
		out.ApplicationsError = err.Error()
		return out
	}
	out.Applications = apps
	out.ApplicationTypes = uniqueApplicationTypes(apps)
	return out
}
