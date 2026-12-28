package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/victoriacheng15/octodeck/internal/types"
)

func (m RootModel) renderHeader() string {
	repo, viewer, activeView, theme := m.Repo, m.Viewer, m.ActiveView, m.Theme
	width := max(1, m.Width-2)
	quota := m.Client.GetRateLimit()
	apiStatus, reset := "API: —", "Reset: —"
	if quota.Limit > 0 {
		apiStatus = fmt.Sprintf("API: %d/%d", quota.Remaining, quota.Limit)
	}
	if !quota.Reset.IsZero() {
		reset = "Reset: " + quota.Reset.Local().Format("15:04")
	}
	repoName := repo.String()
	if repoName == "" {
		repoName = "octodeck"
	}
	user := "—"
	if viewer.Login != "" {
		user = "@" + viewer.Login
	}
	leftWidth := max(1, width-max(18, lipgloss.Width(apiStatus)))
	left := lipgloss.NewStyle().Width(leftWidth).MaxWidth(leftWidth).MaxHeight(1)
	repoLine := left.Render("Repo: "+theme.RepoName.Render(repoName)) + theme.QuotaText.Render(apiStatus)
	userLine := left.Render("User: "+theme.ViewerBadge.Render(user)) + theme.QuotaText.Render(reset)

	tabs := []struct {
		state types.ViewState
		label string
	}{
		{types.ViewPRs, "1 PRs"},
		{types.ViewIssues, "2 Issues"},
		{types.ViewWorkflows, "3 Workflows"},
	}

	if activeView == types.ViewJobLogs {
		activeView = types.ViewWorkflows
	}
	var renderedTabs []string
	for _, t := range tabs {
		if t.state == activeView {
			renderedTabs = append(renderedTabs, theme.ActiveTab.Render(t.label))
		} else {
			renderedTabs = append(renderedTabs, theme.InactiveTab.Render(t.label))
		}
	}
	line := lipgloss.NewStyle().MaxWidth(width).MaxHeight(1)
	return theme.BaseHeader.Width(m.Width).Render(strings.Join([]string{
		line.Render(repoLine), line.Render(userLine), line.Render(strings.Join(renderedTabs, " ")), line.Render(m.inputRow(width)),
	}, "\n"))
}

func (m RootModel) inputRow(width int) string {
	query, status := "", ""
	switch {
	case m.CommandBar.Active():
		input := m.CommandBar.input
		input.Width = max(1, width-lipgloss.Width(input.Prompt)-1)
		return input.View()
	case m.picker != nil && m.picker.searching:
		query = m.picker.query
	case m.LabelModal.Active() && m.LabelModal.Searching:
		query = m.LabelModal.SearchQuery()
	case m.ActiveView == types.ViewJobLogs && m.LogsView.Searching:
		query = m.LogsView.SearchQuery()
	case m.searching:
		query, status = m.searchQuery, m.searchStatus
	case m.ErrMsg != "" && m.picker == nil:
		return m.Theme.ErrorBox.Render("Error: " + m.ErrMsg)
	case m.ActiveView == types.ViewIssues && m.IssuesView.LabelFilter != "" && m.picker == nil && !m.LabelModal.Active():
		return "/ label:" + m.IssuesView.LabelFilter + "  Esc clear"
	default:
		return m.Theme.KeyDesc.Render("/ Search…")
	}
	for lipgloss.Width(query) > width-3 && len(query) > 0 {
		_, size := utf8.DecodeRuneInString(query)
		query = query[size:]
	}
	return "/ " + query + "▏  " + status
}

func HeaderHeight() int { return 4 }
