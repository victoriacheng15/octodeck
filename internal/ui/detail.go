package ui

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/victoriacheng15/octodeck/internal/types"
	"github.com/victoriacheng15/octodeck/internal/ui/views"
)

type detailLoaded struct {
	ctx  context.Context
	item types.ItemDetail
	err  error
}

func (m *RootModel) openDetail() tea.Cmd {
	var item types.ItemDetail
	kind := "Issue"
	load := m.Client.GetIssueDetail
	if m.ActiveView == types.ViewPRs {
		pr, ok := m.PRsView.SelectedPR()
		if !ok {
			return nil
		}
		kind = "PR"
		item.Number, item.Title = pr.Number, pr.Title
		load = m.Client.GetPullRequestDetail
	} else {
		issue, ok := m.IssuesView.SelectedIssue()
		if !ok {
			return nil
		}
		item.Number, item.Title = issue.Number, issue.Title
	}
	m.cancelReads()
	m.ErrMsg = ""
	m.detail = views.NewDetailModel(kind, item)
	m.detail.SetDimensions(m.Width, m.ContentHeight())
	ctx := m.detailRequest.Start()
	return func() tea.Msg {
		data, err := load(ctx, item.Number)
		return detailLoaded{ctx, data, err}
	}
}

func (m *RootModel) openDetailInBrowser() tea.Cmd {
	target := m.detail.URL()
	if target == "" {
		return nil
	}
	return func() tea.Msg {
		parsed, err := url.Parse(target)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return types.ErrMsg{Err: fmt.Errorf("invalid GitHub URL")}
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", target)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
		default:
			cmd = exec.Command("xdg-open", target)
		}
		if err := cmd.Run(); err != nil {
			return types.ErrMsg{Err: fmt.Errorf("open browser: %w", err)}
		}
		return nil
	}
}

func (m *RootModel) closeDetail() {
	m.detailRequest.Cancel()
	m.detail = nil
}
