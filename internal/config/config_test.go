package config

import (
	"os"
	"testing"
)

func TestResolveHost(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "custom enterprise host preserved",
			input:    "github.mycorp.internal",
			expected: "github.mycorp.internal",
		},
		{
			name:     "empty host defaults to github.com or default host",
			input:    "",
			expected: "github.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveHost(tt.input)
			if tt.input != "" && got != tt.expected {
				t.Errorf("ResolveHost(%q) = %q, want %q", tt.input, got, tt.expected)
			}
			if tt.input == "" && got == "" {
				t.Errorf("ResolveHost(%q) returned empty string, expected valid fallback", tt.input)
			}
		})
	}
}

func TestResolveRepo(t *testing.T) {
	tests := []struct {
		name      string
		flag      string
		wantOwner string
		wantName  string
		wantHost  string
		wantErr   bool
	}{
		{
			name:      "standard owner/repo name",
			flag:      "charmbracelet/bubbletea",
			wantOwner: "charmbracelet",
			wantName:  "bubbletea",
			wantHost:  "github.com",
			wantErr:   false,
		},
		{
			name:      "enterprise host with owner/repo",
			flag:      "github.corp.net/team/project",
			wantOwner: "team",
			wantName:  "project",
			wantHost:  "github.corp.net",
			wantErr:   false,
		},
		{
			name:    "invalid format with multiple slashes",
			flag:    "a/b/c/d",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, err := ResolveRepo(tt.flag)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for flag %q, got nil", tt.flag)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ctx.Owner != tt.wantOwner || ctx.Name != tt.wantName {
				t.Errorf("ResolveRepo(%q) = %s/%s, want %s/%s", tt.flag, ctx.Owner, ctx.Name, tt.wantOwner, tt.wantName)
			}
			if ctx.Host != tt.wantHost {
				t.Errorf("ResolveRepo(%q).Host = %q, want %q", tt.flag, ctx.Host, tt.wantHost)
			}
		})
	}
}

func TestCheckAuth(t *testing.T) {
	origToken := os.Getenv("GH_TOKEN")
	defer os.Setenv("GH_TOKEN", origToken)

	tests := []struct {
		name      string
		tokenEnv  string
		host      string
		wantToken string
		wantErr   bool
	}{
		{
			name:      "valid token in environment",
			tokenEnv:  "mock-token-secret",
			host:      "github.com",
			wantToken: "mock-token-secret",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("GH_TOKEN", tt.tokenEnv)
			token, err := CheckAuth(tt.host)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if token != tt.wantToken {
				t.Errorf("CheckAuth() = %q, want %q", token, tt.wantToken)
			}
		})
	}
}

func TestLoadWithEnvironmentToken(t *testing.T) {
	for _, key := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("GH_TOKEN", "")
			t.Setenv("GITHUB_TOKEN", "")
			t.Setenv(key, "test-token")
			t.Chdir(t.TempDir())
			t.Setenv("GH_HOST", "github.com")
			cfg, err := Load()
			if err != nil || cfg.Repo.Host != "github.com" || cfg.Viewer.Login != "" {
				t.Fatalf("startup = %+v, %v", cfg, err)
			}
		})
	}
}
