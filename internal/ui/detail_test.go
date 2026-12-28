package ui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
)

func TestDetailNavigation(t *testing.T) {
	for _, view := range []types.ViewState{types.ViewPRs, types.ViewIssues} {
		m := newTestRootModel()
		m.ActiveView = view
		load := func(ctx context.Context, number int) (types.ItemDetail, error) {
			return types.ItemDetail{Number: number, Title: "Example", Author: "octocat", Labels: []string{"testing"}, Body: "**Description**"}, nil
		}
		client := m.Client.(*api.MockClient)
		if view == types.ViewPRs {
			client.GetPullRequestDetailFn = load
		} else {
			client.GetIssueDetailFn = load
		}
		update := func(msg tea.Msg) tea.Cmd {
			next, cmd := m.Update(msg)
			m = next.(RootModel)
			return cmd
		}
		before := m.View()
		enter := tea.KeyMsg{Type: tea.KeyEnter}
		esc := tea.KeyMsg{Type: tea.KeyEsc}
		late := update(enter)()
		update(esc)
		update(late)
		if m.View() != before {
			t.Fatal("late response changed the table")
		}
		update(update(enter)())
		for _, want := range []string{"Example", "@octocat", "testing", "Description", "Esc back"} {
			if !strings.Contains(m.View(), want) {
				t.Fatalf("missing %s in %s", want, m.View())
			}
		}
		update(esc)
		if m.View() != before {
			t.Fatal("lost table state")
		}
	}
}
