package ui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
)

func TestRootModel_GoldenLayout(t *testing.T) {
	tests := []struct {
		name           string
		width          int
		height         int
		activeView     types.ViewState
		activateCmdBar bool
		mustContain    []string
	}{
		{
			name:       "standard 80x24 layout on PRs",
			width:      80,
			height:     24,
			activeView: types.ViewPRs,
			mustContain: []string{
				"octocat",
				"PRs",
				"Issues",
				"Workflows",
				"Title",
				"Author",
				":repo", ":pr", ":is", ":wf",
				"w workflows", " reset ", "1 PRs", "2 Issues", "3 Workflows",
				"API: 4950/5000",
			},
		},
		{
			name:       "wide 120x40 layout on Issues",
			width:      120,
			height:     40,
			activeView: types.ViewIssues,
			mustContain: []string{
				"charmbracelet/bubbletea",
				"PRs",
				"Issues",
				"Workflows",
				"Title",
				"Author",
				"Labels",
				":repo", ":pr", ":is", ":wf",
				"r refresh",
			},
		},
		{
			name:       "layout on Workflows",
			width:      100,
			height:     30,
			activeView: types.ViewWorkflows,
			mustContain: []string{
				"PRs",
				"Issues",
				"Workflows",
				"Workflow",
				"Event",
				"Status",
			},
		},
		{
			name:           "command bar active above footer shortcuts",
			width:          80,
			height:         24,
			activeView:     types.ViewPRs,
			activateCmdBar: true,
			mustContain: []string{
				":",
				"repo <owner/repo>",
				"octocat",
				"PRs",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := types.RepoContext{Owner: "charmbracelet", Name: "bubbletea"}
			viewer := types.Viewer{Login: "octocat"}
			m := NewRootModel(api.NewMockClient(), repo, viewer)
			m.Width = tt.width
			m.Height = tt.height
			m.ActiveView = tt.activeView
			if tt.activateCmdBar {
				m.CommandBar.Activate()
			}

			// Populate views with mock data
			prs, prPages, _ := m.Client.ListPullRequests(context.Background(), "", 30)
			updated, _ := m.Update(types.PRsLoadedMsg{PRs: prs, PageInfo: prPages})
			m = updated.(RootModel)

			issues, issuePages, _ := m.Client.ListIssues(context.Background(), "", 30)
			updated, _ = m.Update(types.IssuesLoadedMsg{Issues: issues, PageInfo: issuePages})
			m = updated.(RootModel)

			runs, _ := m.Client.ListWorkflowRuns(context.Background(), "", 30)
			updated, _ = m.Update(types.WorkflowsLoadedMsg{Runs: runs})
			m = updated.(RootModel)

			rendered := m.View()

			for _, expected := range tt.mustContain {
				if !strings.Contains(rendered, expected) {
					t.Errorf("rendered output missing %q", expected)
				}
			}

			lines := strings.Split(rendered, "\n")
			if len(lines) != tt.height {
				t.Errorf("rendered lines = %d, want exact terminal height %d", len(lines), tt.height)
			}
		})
	}
}

func TestFooterQuickCommands(t *testing.T) {
	m := NewRootModel(api.NewMockClient(), types.RepoContext{}, types.Viewer{})
	for _, view := range []types.ViewState{types.ViewPRs, types.ViewIssues, types.ViewWorkflows, types.ViewJobLogs} {
		m.ActiveView = view
		footer := m.renderFooter(m.Client.GetRateLimit(), "", 80, m.Theme)
		if lipgloss.Height(footer) != FooterHeight() || lipgloss.Width(footer) > 80 {
			t.Fatalf("footer overflow: %q", footer)
		}
		for _, command := range []string{":repo", ":pr", ":is", ":wf", ": command", "/ Search", "? help", "q quit", " reset "} {
			if !strings.Contains(footer, command) {
				t.Errorf("missing %s in %q", command, footer)
			}
		}
		if view != types.ViewJobLogs && (!strings.Contains(footer, "r refresh") || !strings.Contains(footer, "[] page")) {
			t.Error(footer)
		}
	}
}

func TestFooterWhileTyping(t *testing.T) {
	for _, key := range []string{":", "/"} {
		m := NewRootModel(api.NewMockClient(), types.RepoContext{}, types.Viewer{})
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = next.(RootModel)
		footer := m.renderFooter(m.Client.GetRateLimit(), "", 80, m.Theme)
		if lipgloss.Height(footer) != FooterHeight() || lipgloss.Width(footer) > 80 {
			t.Fatal(footer)
		}
		for _, hint := range []string{":repo", ":pr", ":is", ":wf", ":assign", ":approve", ":co", "/ Search", "r refresh", "q quit", "w workflows"} {
			if !strings.Contains(footer, hint) {
				t.Errorf("missing %s while typing %s", hint, key)
			}
		}
	}
}

func TestFooterActionsByView(t *testing.T) {
	m := NewRootModel(api.NewMockClient(), types.RepoContext{}, types.Viewer{})
	for _, tt := range []struct {
		view    types.ViewState
		actions string
	}{
		{types.ViewPRs, ":assign  :labels  :approve  :close  :co"},
		{types.ViewIssues, ":assign  :labels  :close"},
		{types.ViewWorkflows, ":rerun  :cancel"},
		{types.ViewJobLogs, "j/k scroll"},
	} {
		m.ActiveView = tt.view
		footer := m.renderFooter(m.Client.GetRateLimit(), "", 80, m.Theme)
		if !strings.Contains(footer, tt.actions) {
			t.Errorf("missing %q in %q", tt.actions, footer)
		}
	}
	m.ActiveView = types.ViewWorkflows
	m.WorkflowsView, _ = m.WorkflowsView.Update(types.JobsLoadedMsg{})
	footer := m.renderFooter(m.Client.GetRateLimit(), "", 80, m.Theme)
	if strings.Contains(footer, ":rerun") || strings.Contains(footer, ":cancel") || lipgloss.Height(footer) != FooterHeight() {
		t.Fatal(footer)
	}
}
