package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
)

func TestRepositoryPicker(t *testing.T) {
	client := api.NewMockClient()
	client.ListRepositoriesFn = func(context.Context, int) (api.RepositoryPage, error) {
		return api.RepositoryPage{Repos: []types.RepoContext{{Owner: "team", Name: "other"}, {Owner: "team", Name: "octodeck"}, {Owner: "team", Name: "octo-api"}}}, nil
	}
	m := NewRootModel(client, types.RepoContext{Owner: "team", Name: "old"}, types.Viewer{})
	m.ActiveView = types.ViewIssues
	send := func(key tea.KeyMsg) tea.Cmd {
		next, cmd := m.Update(key)
		m = next.(RootModel)
		return cmd
	}
	typeText := func(text string) {
		for _, r := range text {
			send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
	}
	typeText(":repo")
	submit := send(tea.KeyMsg{Type: tea.KeyEnter})
	next, load := m.Update(submit())
	m = next.(RootModel)
	typeText("/OCT")
	next, _ = m.Update(load())
	m = next.(RootModel)
	if !strings.Contains(m.View(), "Repositories (2/3)") || strings.Contains(m.View(), "team/other") {
		t.Fatal(m.View())
	}
	send(tea.KeyMsg{Type: tea.KeyEsc})
	if m.picker == nil || len(m.picker.matches) != 3 {
		t.Fatal("Esc should clear the search")
	}
	typeText("/oct")
	send(tea.KeyMsg{Type: tea.KeyDown})
	reload := send(tea.KeyMsg{Type: tea.KeyEnter})
	if m.picker != nil || m.Repo.String() != "team/octo-api" || m.ActiveView != types.ViewIssues || reload == nil {
		t.Fatal(m.View())
	}
}

func TestRepositorySearchAcrossPages(t *testing.T) {
	client := api.NewMockClient()
	calls := 0
	client.ListRepositoriesFn = func(ctx context.Context, page int) (api.RepositoryPage, error) {
		calls++
		if page == 2 {
			return api.RepositoryPage{Repos: []types.RepoContext{{Owner: "team", Name: "target"}}}, nil
		}
		rows := make([]types.RepoContext, 20)
		for i := range rows {
			rows[i] = types.RepoContext{Owner: "team", Name: "other"}
		}
		return api.RepositoryPage{Repos: rows, More: true}, nil
	}
	m := NewRootModel(client, types.RepoContext{}, types.Viewer{})
	send := func(msg tea.Msg) {
		for msg != nil {
			next, cmd := m.Update(msg)
			m = next.(RootModel)
			if cmd == nil {
				return
			}
			msg = cmd()
		}
	}
	key := func(k string) { send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}) }
	send(openRepositories{})
	if calls != 1 || !strings.Contains(m.View(), "] next") {
		t.Fatal(m.View())
	}
	key("/")
	key("target")
	if calls != 2 || !strings.Contains(m.View(), "team/target") {
		t.Fatal(m.View())
	}
	send(tea.KeyMsg{Type: tea.KeyEsc})
	key("]")
	if !strings.Contains(m.View(), "Page 2") || !strings.Contains(m.View(), "team/target") {
		t.Fatal(m.View())
	}
	key("[")
	if calls != 2 || !strings.Contains(m.View(), "Page 1") || strings.Contains(m.View(), "team/target") {
		t.Fatal(m.View())
	}
}

func TestMisspelledRepositoryKeepsSelection(t *testing.T) {
	client := api.NewMockClient()
	client.CheckRepositoryFn = func(context.Context, types.RepoContext) error { return errors.New("not found") }
	m := NewRootModel(client, types.RepoContext{Owner: "team", Name: "working"}, types.Viewer{})
	m.ActiveView = types.ViewIssues
	m.IssuesView, _ = m.IssuesView.Update(types.IssuesLoadedMsg{Issues: []types.Issue{{Number: 42}}})
	pending, check := m.Update(ParseCommand(":repo team/typo")())
	result, reload := pending.Update(check())
	root := result.(RootModel)
	issue, ok := root.IssuesView.SelectedIssue()
	if reload != nil || root.Repo != m.Repo || root.ActiveView != types.ViewIssues || !ok || issue.Number != 42 || !strings.Contains(root.ErrMsg, "team/typo") {
		t.Fatal(root.View())
	}
}
