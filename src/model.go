package main

import "strings"

type HealthResult struct {
	HTTPStatus int    `json:"http_status"`
	Body       string `json:"body,omitempty"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
}

type Application struct {
	ID                      int    `json:"id"`
	UUID                    string `json:"uuid"`
	Name                    string `json:"name"`
	Description             string `json:"description"`
	Status                  string `json:"status"`
	GitRepository           string `json:"git_repository"`
	GitFullURL              string `json:"git_full_url"`
	GitBranch               string `json:"git_branch"`
	GitCommitSHA            string `json:"git_commit_sha"`
	FQDN                    string `json:"fqdn"`
	BuildPack               string `json:"build_pack"`
	DestinationType         string `json:"destination_type"`
	StaticImage             string `json:"static_image"`
	DockerRegistryImageName string `json:"docker_registry_image_name"`
	DockerRegistryImageTag  string `json:"docker_registry_image_tag"`
	HealthCheckEnabled      bool   `json:"health_check_enabled"`
	PortsExposes            string `json:"ports_exposes"`
	CreatedAt               string `json:"created_at"`
	UpdatedAt               string `json:"updated_at"`
}

type DashboardResponse struct {
	CoolifyHealth     HealthResult  `json:"coolify_health"`
	Applications      []Application `json:"applications"`
	ApplicationTypes  []string      `json:"application_types"`
	ApplicationsError string        `json:"applications_error,omitempty"`
	ConfigError       string        `json:"config_error,omitempty"`
}

// IsDockerPrimary is true when this app is deployed from a registry image (dockerimage/dockerfile packs),
// so Source* fields prefer DockerRegistryImage* over GitRepository (which Coolify may still populate).
func (a Application) IsDockerPrimary() bool {
	bp := strings.ToLower(strings.TrimSpace(a.BuildPack))
	switch bp {
	case "dockerimage", "dockerfile":
		return true
	}
	if strings.Contains(bp, "docker") && strings.Contains(bp, "image") {
		return true
	}
	if strings.TrimSpace(a.DockerRegistryImageName) != "" && strings.TrimSpace(a.GitRepository) == "" {
		return true
	}
	return false
}

func (a Application) DockerImageRef() string {
	name := strings.TrimSpace(a.DockerRegistryImageName)
	tag := strings.TrimSpace(a.DockerRegistryImageTag)
	if name == "" {
		return ""
	}
	if tag != "" {
		return name + ":" + tag
	}
	return name
}

func (a Application) SourceLabel() string {
	if a.IsDockerPrimary() {
		if a.DockerImageRef() != "" {
			return "Image"
		}
		return ""
	}
	if strings.TrimSpace(a.GitRepository) != "" {
		return "Repository"
	}
	if a.DockerImageRef() != "" {
		return "Image"
	}
	return ""
}

func (a Application) SourceText() string {
	if a.IsDockerPrimary() {
		return a.DockerImageRef()
	}
	return strings.TrimSpace(a.GitRepository)
}

func (a Application) SourceLink() string {
	if a.IsDockerPrimary() {
		return dockerHubWebURL(a)
	}
	repo := strings.TrimSpace(a.GitFullURL)
	if repo == "" {
		repo = strings.TrimSpace(a.GitRepository)
	}
	if repo == "" {
		return ""
	}
	return githubRepoWebURL(repo)
}
