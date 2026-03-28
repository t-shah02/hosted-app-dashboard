package main

import (
	"strconv"
	"strings"
)

// dockerHubWebURL returns a hub.docker.com URL for images that look hosted on Docker Hub.
// Other registries (ghcr.io, gcr.io, quay.io, etc.) return "" so we keep plain text only.
func dockerHubWebURL(a Application) string {
	name := strings.TrimSpace(a.DockerRegistryImageName)
	if name == "" {
		return ""
	}
	lower := strings.ToLower(name)
	for _, reg := range []string{
		"ghcr.io/", "gcr.io/", "quay.io/", "registry.k8s.io/",
		"mcr.microsoft.com/", "public.ecr.aws/", "lscr.io/",
		"registry.gitlab.com/", "registry.gitlab.io/",
	} {
		if strings.HasPrefix(lower, reg) {
			return ""
		}
	}
	return hubURLFromDockerImageName(stripDockerImageTag(name))
}

func stripDockerImageTag(name string) string {
	parts := strings.Split(name, "/")
	if len(parts) == 0 {
		return name
	}
	last := parts[len(parts)-1]
	i := strings.LastIndex(last, ":")
	if i <= 0 {
		return name
	}
	tag := last[i+1:]
	if strings.HasPrefix(tag, "sha256:") {
		return name
	}
	if _, err := strconv.Atoi(tag); err == nil && len(parts) == 1 {
		return name
	}
	parts[len(parts)-1] = last[:i]
	return strings.Join(parts, "/")
}

func hubURLFromDockerImageName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, "/")
	if name == "" {
		return ""
	}
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "docker.io/") {
		name = name[len("docker.io/"):]
	} else if idx := strings.Index(name, "/"); idx > 0 {
		host := name[:idx]
		if strings.Contains(host, ".") && !strings.EqualFold(host, "docker.io") {
			return ""
		}
	}
	name = strings.Trim(name, "/")
	if name == "" {
		return ""
	}
	parts := strings.Split(name, "/")
	switch len(parts) {
	case 1:
		return "https://hub.docker.com/_/" + parts[0]
	case 2:
		if strings.EqualFold(parts[0], "library") {
			return "https://hub.docker.com/_/" + parts[1]
		}
		return "https://hub.docker.com/r/" + parts[0] + "/" + parts[1]
	default:
		return ""
	}
}
