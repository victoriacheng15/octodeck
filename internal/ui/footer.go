package ui

import (
	"strings"

	"github.com/victoriacheng15/octodeck/internal/types"
	"github.com/victoriacheng15/octodeck/internal/ui/views"
)

func (m RootModel) renderFooter(width int, theme Theme) string {
	hint := func(key, description string) string {
		return theme.KeyHint.Render(key) + theme.KeyDesc.Render(" "+description)
	}
	commands := theme.KeyHint.Render(":repo  :pr  :is  :wf") + "  " + hint(":", "command")
	shortcuts := []string{hint("/", "Search")}
	if m.ActiveView != types.ViewJobLogs {
		shortcuts = append(shortcuts, hint("[]", "page"), hint("r", "refresh"))
	}
	var actions string
	switch m.ActiveView {
	case types.ViewIssues:
		actions = ":assign  :labels  :close  /label:bug  Enter details"
	case types.ViewPRs:
		actions = ":assign  :labels  :approve  :close  :co  Enter details"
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
	if m.detail != nil {
		actions = "o open in browser  Esc back  r reload"
		shortcuts = []string{hint("j/k", "scroll"), hint("g/G", "top/bottom"), hint("?", "help"), hint("q", "quit")}
	}
	if m.LabelModal.Active() {
		actions = "Space toggle  s save  Esc close"
		if m.LabelModal.Searching {
			actions = "↑↓ navigate  Enter toggle  Esc clear"
		}
		shortcuts = []string{hint("/", "Search labels")}
	}
	if m.picker != nil {
		actions = "↑↓ navigate  Enter select  Esc back"
		shortcuts = []string{hint("/", "Search"), hint("q", "close")}
		if m.picker.searching {
			actions = "↑↓ navigate  Enter select  Esc clear"
			shortcuts = []string{hint("/", "Search")}
		}
		shortcuts = append(shortcuts, hint("[", "previous"), hint("]", "next"))
	}
	content := strings.Join([]string{commands, theme.KeyHint.Render(actions), strings.Join(shortcuts, "  ")}, "\n")
	return theme.FooterBar.Width(max(1, width-2)).Render(content)
}

// FooterHeight includes both borders and three persistent shortcut rows.
func FooterHeight() int { return 5 }
