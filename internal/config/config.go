package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/cli/go-gh/v2/pkg/auth"
	ghconfig "github.com/cli/go-gh/v2/pkg/config"
	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/victoriacheng15/octodeck/internal/types"
)

// Config encapsulates runtime configuration resolved from environment and git.
type Config struct {
	Repo   types.RepoContext
	Viewer types.Viewer
	Debug  bool
}

// ResolveHost returns the provided host if non-empty, otherwise gh default host, falling back to "github.com".
func ResolveHost(host string) string {
	if host != "" {
		return host
	}
	if defaultHost, _ := auth.DefaultHost(); defaultHost != "" {
		return defaultHost
	}
	return "github.com"
}

// CheckAuth verifies that a valid token exists for the target host.
func CheckAuth(host string) (string, error) {
	targetHost := ResolveHost(host)
	token, _ := auth.TokenForHost(targetHost)
	if strings.TrimSpace(token) != "" {
		return token, nil
	}
	return "", fmt.Errorf("no GitHub authentication found for host %q.\n\nTo authenticate, run:\n  gh auth login\n\nAlternatively, export a personal access token:\n  export GH_TOKEN=\"<your_token>\"", targetHost)
}

// ResolveOptimisticUser inspects hosts.yml synchronously to display @username on frame 0.
func ResolveOptimisticUser(host string) string {
	targetHost := ResolveHost(host)
	cfg, err := ghconfig.Read(nil)
	if err != nil {
		return ""
	}
	user, _ := cfg.Get([]string{"hosts", targetHost, "user"})
	return user
}

// ResolveRepo determines the target repository context from a repository name or local git remotes.
func ResolveRepo(target string) (types.RepoContext, error) {
	if target != "" {
		r, err := repository.Parse(target)
		if err != nil {
			return types.RepoContext{}, fmt.Errorf("invalid repository %q: %w", target, err)
		}
		return types.RepoContext{
			Owner: r.Owner,
			Name:  r.Name,
			Host:  r.Host,
		}, nil
	}

	r, err := repository.Current()
	if err != nil {
		return types.RepoContext{
			Host: ResolveHost(""),
		}, nil
	}

	return types.RepoContext{
		Owner: r.Owner,
		Name:  r.Name,
		Host:  r.Host,
	}, nil
}

// Load discovers repository context from git remotes and validates authentication.
func Load() (Config, error) {
	repoCtx, err := ResolveRepo("")
	if err != nil {
		return Config{}, err
	}

	targetHost := ResolveHost(repoCtx.Host)
	if _, err := CheckAuth(targetHost); err != nil {
		return Config{}, err
	}

	viewer := types.Viewer{}
	_, source := auth.TokenFromEnvOrConfig(targetHost)
	if !strings.HasSuffix(source, "_TOKEN") {
		viewer.Login = ResolveOptimisticUser(targetHost)
	}

	return Config{
		Repo:   repoCtx,
		Viewer: viewer,
		Debug:  os.Getenv("DEBUG") == "1",
	}, nil
}
