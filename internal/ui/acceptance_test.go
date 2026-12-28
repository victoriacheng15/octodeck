package ui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
)

func TestTablePagesAndReturnPath(t *testing.T) {
	client := api.NewMockClient()
	client.ListPRsFn = func(ctx context.Context, cursor string, limit int) ([]types.PullRequest, types.PageInfo, error) {
		if cursor == "" {
			return []types.PullRequest{{Number: 1}}, types.PageInfo{EndCursor: "next", HasNextPage: true}, nil
		}
		return []types.PullRequest{{Number: 2}, {Number: 3, HeadRefOid: "abc"}}, types.PageInfo{}, nil
	}
	client.ListIssuesFn = func(ctx context.Context, cursor string, limit int) ([]types.Issue, types.PageInfo, error) {
		return []types.Issue{{Title: "issue " + cursor}}, types.PageInfo{EndCursor: "second", HasNextPage: cursor == ""}, nil
	}
	client.RunsPageFn = func(ctx context.Context, sha string, limit, page int) ([]types.WorkflowRun, bool, error) {
		if sha != "abc" {
			t.Errorf("lost SHA %q", sha)
		}
		return []types.WorkflowRun{{ID: int64(page), Name: "Build"}}, page == 1, nil
	}
	client.JobsPageFn = func(ctx context.Context, id int64, page int) ([]types.Job, bool, error) {
		if id != 2 {
			t.Errorf("wrong run %d", id)
		}
		return []types.Job{{ID: int64(page), Name: "test"}}, page == 1, nil
	}
	client.GetJobLogsFn = func(context.Context, int64, int64) (string, error) { return "error 123\nok\nERROR 123", nil }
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
	esc := func() { send(tea.KeyMsg{Type: tea.KeyEsc}) }
	key("2")
	key("]")
	if m.IssuesView.Cursor() != "second" {
		t.Fatal("issue next page")
	}
	key("[")
	if m.IssuesView.Cursor() != "" {
		t.Fatal("issue previous page")
	}
	key("1")
	key("]")
	key("j")
	key("w")
	key("c")
	selected, found := m.PRsView.SelectedPR()
	if m.ActiveView != types.ViewPRs || !found || selected.Number != 3 || m.PRsView.Cursor() != "next" || m.WorkflowsView.CommitSHA() != "" {
		t.Fatal("c should return to PR #3 on the second page and clear the workflow filter")
	}
	key("w")
	key("]")
	key("[")
	key("]")
	send(tea.KeyMsg{Type: tea.KeyEnter})
	key("]")
	key("[")
	key("]")
	key("L")
	if !strings.Contains(m.View(), "PR #3 → Workflows → Build (#2) → test") {
		t.Fatal(m.View())
	}
	key("/")
	key("1")
	key("2")
	key("3")
	send(tea.KeyMsg{Type: tea.KeyEnter})
	key("n")
	if !strings.Contains(m.View(), "2/2") {
		t.Fatal(m.View())
	}
	key("N")
	if !strings.Contains(m.View(), "1/2") {
		t.Fatal(m.View())
	}
	esc()
	key("L")
	if m.ActiveView != types.ViewJobLogs {
		t.Fatal("lost job selection")
	}
	esc()
	esc()
	esc()
	pr, ok := m.PRsView.SelectedPR()
	if !ok || pr.Number != 3 || m.ActiveView != types.ViewPRs {
		t.Fatalf("lost PR selection %+v", pr)
	}
	key("[")
	if m.PRsView.Cursor() != "" {
		t.Fatal("PR previous page")
	}
}

func TestDiscardOldRepositoryAndSaveLabels(t *testing.T) {
	client := api.NewMockClient()
	client.ListLabelsFn = func(context.Context, int) ([]string, []string, error) {
		return []string{"custom", "existing"}, []string{"existing"}, nil
	}
	saved := false
	client.SetLabelsFn = func(ctx context.Context, n int, labels []string) error {
		saved = n == 7 && strings.Join(labels, ",") == "custom,existing"
		return nil
	}
	m := NewRootModel(client, types.RepoContext{}, types.Viewer{})
	update := func(msg tea.Msg) tea.Cmd {
		next, cmd := m.Update(msg)
		m = next.(RootModel)
		return cmd
	}
	late := m.PRsView.Init()().(types.PRsLoadedMsg)
	update(types.RepoSwitchedMsg{Repo: types.RepoContext{Owner: "other", Name: "repo"}})
	update(types.PRsLoadedMsg{PRs: []types.PullRequest{{Number: 7}}})
	update(late)
	if late.Ctx.Err() == nil {
		t.Fatal("old request still active")
	}
	load := update(types.ActionMsg{Action: "labels"})
	update(load())
	update(tea.KeyMsg{Type: tea.KeySpace})
	save := update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	update(save())
	if !saved {
		t.Fatal("label selection was not persisted on the new item")
	}
}

func TestCancelOnSelectionAndNavigation(t *testing.T) {
	m := NewRootModel(api.NewMockClient(), types.RepoContext{}, types.Viewer{})
	update := func(msg tea.Msg) tea.Cmd {
		next, cmd := m.Update(msg)
		m = next.(RootModel)
		return cmd
	}
	update(types.NavigateMsg{Target: types.ViewWorkflows})
	update(types.WorkflowsLoadedMsg{Runs: []types.WorkflowRun{{ID: 1}, {ID: 2}}})
	jobs := update(tea.KeyMsg{Type: tea.KeyEnter})().(types.JobsLoadedMsg)
	update(tea.KeyMsg{Type: tea.KeyDown})
	if jobs.Ctx.Err() == nil {
		t.Fatal("selection left old job request active")
	}
	update(jobs)
	run, ok := m.WorkflowsView.SelectedRun()
	if !ok || run.ID != 2 {
		t.Fatal("late result replaced selection")
	}
	logs := update(types.OpenJobLogsMsg{JobID: 7, JobName: "old"})().(types.LogsLoadedMsg)
	update(types.NavigateMsg{Target: types.ViewIssues})
	if logs.Ctx.Err() == nil {
		t.Fatal("navigation left log request active")
	}
}

func TestIssueLabelSearch(t *testing.T) {
	client := api.NewMockClient()
	client.ListLabelsFn = func(context.Context, int) ([]string, []string, error) {
		return []string{"help wanted", "first issue", "other"}, []string{"other"}, nil
	}
	m := NewRootModel(client, types.RepoContext{}, types.Viewer{})
	m.ActiveView = types.ViewIssues
	update := func(msg tea.Msg) tea.Cmd {
		next, cmd := m.Update(msg)
		m = next.(RootModel)
		return cmd
	}
	typeText := func(text string) {
		for _, r := range text {
			if r == ' ' {
				update(tea.KeyMsg{Type: tea.KeySpace})
				continue
			}
			if update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}) != nil {
				t.Fatal("typing triggered a command")
			}
		}
	}
	update(types.IssuesLoadedMsg{Issues: []types.Issue{{Number: 1, Title: "bug"}, {Number: 2, Labels: []string{"bug"}}}})
	client.ListIssuesByLabelFn = func(ctx context.Context, cursor string, limit int, label string) ([]types.Issue, types.PageInfo, error) {
		if label != "draft" {
			t.Fatalf("wrong label %q", label)
		}
		if cursor == "" {
			return []types.Issue{{Number: 42}}, types.PageInfo{HasNextPage: true, EndCursor: "next"}, nil
		}
		return []types.Issue{{Number: 2}}, types.PageInfo{}, nil
	}
	typeText("/label:draft")
	fetch := update(tea.KeyMsg{Type: tea.KeyEnter})
	update(fetch())
	if !strings.Contains(m.View(), "label:draft") || len(m.IssuesView.Cursor()) != 0 {
		t.Fatal(m.View())
	}
	next := update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	update(next())
	issue, ok := m.IssuesView.SelectedIssue()
	if !ok || issue.Number != 2 {
		t.Fatal("label search matched title")
	}
	load := update(types.ActionMsg{Action: "labels"})
	typeText("/first")
	update(load())
	typeText(" ISSUE")
	if !strings.Contains(m.View(), "first issue") || strings.Contains(m.View(), "help wanted") {
		t.Fatal(m.View())
	}
	update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := strings.Join(m.LabelModal.SelectedLabels(), ","); got != "first issue,other" {
		t.Fatal(got)
	}
	update(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.LabelModal.Active() || !strings.Contains(m.View(), "help wanted") {
		t.Fatal("Esc did not restore list")
	}
}
