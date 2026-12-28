package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/victoriacheng15/octodeck/internal/types"
	"github.com/victoriacheng15/octodeck/internal/ui/views"
)

func (m RootModel) renderFooter(quota types.RateLimit, errMsg string, width int, theme Theme) string {
	hint := func(key, description string) string {
		return theme.KeyHint.Render(key) + theme.KeyDesc.Render(" "+description)
	}
	commands := theme.KeyHint.Render(":repo  :pr  :is  :wf") + "  " + hint(":", "command")
	status := ""
	if quota.Limit > 0 {
		status = fmt.Sprintf("API: %d/%d", quota.Remaining, quota.Limit)
		if !quota.Reset.IsZero() {
			status += " reset " + quota.Reset.Local().Format("15:04")
		}
		status = theme.QuotaText.Render(status)
	}
	gap := max(1, width-2-lipgloss.Width(commands)-lipgloss.Width(status))
	shortcuts := []string{hint("/", "Search")}
	if m.ActiveView != types.ViewJobLogs {
		shortcuts = append(shortcuts, hint("[]", "page"), hint("r", "refresh"))
	}
	var actions string
	switch m.ActiveView {
	case types.ViewIssues:
		actions = ":assign  :labels  :close  /label:bug"
	case types.ViewPRs:
		actions = ":assign  :labels  :approve  :close  :co"
		shortcuts = append(shortcuts, hint("w", "workflows"))
	case types.ViewWorkflows:
		if m.WorkflowsView.Level() == views.LevelJobs {
			actions = "Enter open logs  Backspace return to runs"
			shortcuts = append(shortcuts, hint("L", "logs"), hint("Esc", "back"))
		} else {
			actions = ":rerun  :cancel"
			shortcuts = append(shortcuts, hint("Enter", "jobs"))
		}
	case types.ViewJobLogs:
		actions = "j/k scroll  g top  G bottom"
		shortcuts = append(shortcuts, hint("n/N", "matches"), hint("Esc", "back"))
	}
	shortcuts = append(shortcuts, hint("?", "help"), hint("q", "quit"))
	if m.LabelModal.Active() {
		actions = "Space toggle  s save  Esc close"
		if m.LabelModal.Searching {
			actions = "↑↓ navigate  Enter toggle  Esc clear"
		}
		shortcuts = []string{hint("/", "Search labels")}
	}
	if m.picker != nil {
		errMsg = ""
		actions = "↑↓ navigate  Enter select  Esc back"
		shortcuts = []string{hint("/", "Search"), hint("q", "close")}
		if m.picker.searching {
			actions = "↑↓ navigate  Enter select  Esc clear"
			shortcuts = []string{hint("/", "Search")}
		}
		shortcuts = append(shortcuts, hint("[", "previous"), hint("]", "next"))
	}
	content := commands + strings.Repeat(" ", gap) + status + "\n" + theme.KeyHint.Render(actions) + "\n" + strings.Join(shortcuts, "  ")
	bar := theme.FooterBar.Width(width)
	var prompt string
	switch {
	case m.CommandBar.Active():
		prompt = m.CommandBar.input.View()
	case m.searching:
		prompt = "/ " + m.searchQuery + "▏  " + m.searchStatus
	case errMsg != "":
		prompt = theme.ErrorBox.Render("Error: " + errMsg)
	case m.ActiveView == types.ViewIssues && m.IssuesView.LabelFilter != "" && m.picker == nil && !m.LabelModal.Active():
		prompt = "Esc clear • label:" + m.IssuesView.LabelFilter
	default:
		return bar.Render(content)
	}
	return bar.BorderTop(false).Render(lipgloss.NewStyle().MaxWidth(max(1, width-2)).MaxHeight(1).Render(prompt) + "\n" + content)
}

// FooterHeight reserves a border or prompt and three persistent shortcut rows.
func FooterHeight() int { return 4 }
