package main

import (
	"fmt"
	"net/url"
	"strings"
)

// CommitLink is a https://github.com/.../commit/<sha> URL when git_commit_sha and a GitHub repo URL are present.
func (a Application) CommitLink() string {
	if a.IsDockerPrimary() {
		return ""
	}
	sha := strings.TrimSpace(a.GitCommitSHA)
	if sha == "" {
		return ""
	}
	repo := strings.TrimSpace(a.GitFullURL)
	if repo == "" {
		repo = strings.TrimSpace(a.GitRepository)
	}
	if repo == "" {
		return ""
	}
	h, o, n, ok := parseGitHubOwnerRepo(repo)
	if !ok {
		return ""
	}
	return fmt.Sprintf("https://%s/%s/%s/commit/%s", h, o, n, sha)
}

func isGitHubHost(host string) bool {
	host = strings.ToLower(strings.TrimPrefix(host, "www."))
	return host == "github.com" || strings.HasSuffix(host, ".github.com")
}

// parseGitHubOwnerRepo understands GitHub HTTPS URLs, git@github.com:owner/repo, and owner/repo shorthand.
func parseGitHubOwnerRepo(repo string) (host, owner, repoName string, ok bool) {
	repo = strings.TrimSpace(repo)
	repo = strings.TrimSuffix(repo, ".git")
	repo = strings.TrimSuffix(repo, "/")
	if repo == "" {
		return "", "", "", false
	}

	if strings.HasPrefix(repo, "git@") {
		at := strings.Index(repo, "@")
		colon := strings.Index(repo, ":")
		if at < 0 || colon <= at {
			return "", "", "", false
		}
		h := strings.ToLower(repo[at+1 : colon])
		if !isGitHubHost(h) {
			return "", "", "", false
		}
		path := strings.TrimPrefix(repo[colon+1:], "/")
		return splitGitHubRepoPath(h, path)
	}

	if !strings.Contains(repo, "://") {
		if parts := strings.SplitN(strings.Trim(repo, "/"), "/", 2); len(parts) == 2 &&
			!strings.Contains(parts[0], ".") && !strings.Contains(parts[0], ":") {
			return "github.com", parts[0], parts[1], true
		}
		repo = "https://" + repo
	}

	u, err := url.Parse(repo)
	if err != nil || u.Host == "" {
		return "", "", "", false
	}
	h := u.Host
	if i := strings.Index(h, ":"); i >= 0 {
		h = h[:i]
	}
	if !isGitHubHost(h) {
		return "", "", "", false
	}
	h = strings.ToLower(strings.TrimPrefix(h, "www."))
	path := strings.Trim(u.Path, "/")
	return splitGitHubRepoPath(h, path)
}

func splitGitHubRepoPath(host, path string) (hostOut, owner, repoName string, ok bool) {
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return "", "", "", false
	}
	h := strings.ToLower(strings.TrimPrefix(host, "www."))
	return h, parts[0], parts[1], true
}

func githubRepoWebURL(repo string) string {
	h, o, n, ok := parseGitHubOwnerRepo(repo)
	if !ok {
		return ""
	}
	return fmt.Sprintf("https://%s/%s/%s", h, o, n)
}
