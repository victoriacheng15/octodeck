package ui

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
	"github.com/victoriacheng15/octodeck/internal/ui/views"
)

// RootModel is the top-level application model managing the active view, layout dimensions, and global keybindings.
type RootModel struct {
	detail                    *views.DetailModel
	detailRequest             views.Request
	repoCheck                 views.Request
	picker                    *repoPicker
	Client                    api.Client
	logRequest, labelRequest  *views.Request
	labelsReady               bool
	searching                 bool
	searchQuery, searchStatus string
	Repo                      types.RepoContext
	Viewer                    types.Viewer
	ActiveView                types.ViewState
	PrevView                  types.ViewState

	PRsView       views.PRsModel
	IssuesView    views.IssuesModel
	WorkflowsView views.WorkflowsModel
	LogsView      views.LogsModel
	CommandBar    CommandBarModel
	LabelModal    views.LabelModal
	HelpModal     views.HelpModal

	Width  int
	Height int
	Theme  Theme
	ErrMsg string
}

// NewRootModel constructs the top-level Bubble Tea model.
func NewRootModel(client api.Client, repo types.RepoContext, initialViewer types.Viewer) RootModel {
	if client == nil {
		client = api.NewMockClient()
	}

	prsModel := views.NewPRsModel(client)
	issuesModel := views.NewIssuesModel(client)
	workflowsModel := views.NewWorkflowsModel(client)
	logsModel := views.NewLogsModel()

	initialHeight := 24 - HeaderHeight() - FooterHeight() - 2
	prsModel.SetDimensions(80, initialHeight)
	issuesModel.SetDimensions(80, initialHeight)
	workflowsModel.SetDimensions(80, initialHeight)
	logsModel.SetDimensions(80, initialHeight)

	cmdBar := NewCommandBarModel()
	cmdBar.SetWidth(80)

	labelModal := views.NewLabelModal()
	labelModal.SetDimensions(80, initialHeight)

	helpModal := views.NewHelpModal()
	helpModal.SetDimensions(80, initialHeight)

	return RootModel{
		Client:        client,
		logRequest:    &views.Request{},
		labelRequest:  &views.Request{},
		Repo:          repo,
		Viewer:        initialViewer,
		ActiveView:    types.ViewPRs,
		PrevView:      types.ViewPRs,
		PRsView:       prsModel,
		IssuesView:    issuesModel,
		WorkflowsView: workflowsModel,
		LogsView:      logsModel,
		CommandBar:    cmdBar,
		LabelModal:    labelModal,
		HelpModal:     helpModal,
		Width:         80,
		Height:        24,
		Theme:         DefaultTheme(),
	}
}

// Init triggers initial asynchronous setup such as viewer hydration and loading views.
func (m RootModel) Init() tea.Cmd {
	return tea.Batch(
		m.InitViewer(),
		m.reload(),
	)
}

// InitViewer hydrates authenticated viewer identity.
func (m RootModel) InitViewer() tea.Cmd {
	return func() tea.Msg {
		if m.Client == nil {
			return nil
		}
		viewer, err := m.Client.ResolveViewer(context.Background())
		if err != nil {
			return types.ErrMsg{Err: err}
		}
		return types.ViewerResolvedMsg{Viewer: viewer}
	}
}

// Update processes incoming Bubble Tea messages and state transitions.
func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.HelpModal.Active() {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			var cmd tea.Cmd
			m.HelpModal, cmd = m.HelpModal.Update(keyMsg)
			return m, cmd
		}
	}

	if m.LabelModal.Active() {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "esc" && !m.labelsReady {
				m.labelRequest.Cancel()
				m.LabelModal.Close()
				return m, nil
			}
			if !m.labelsReady && !m.LabelModal.Searching && keyMsg.String() != "/" {
				return m, nil
			}
			if keyMsg.String() == "s" && !m.LabelModal.Searching {
				number, labels := m.LabelModal.ItemNumber(), m.LabelModal.SelectedLabels()
				m.LabelModal.Close()
				client := m.Client
				return m, func() tea.Msg {
					err := client.SetLabels(context.Background(), number, labels)
					return types.MutationResultMsg{Repo: m.Repo, Operation: "labels", Success: err == nil, Err: err}
				}
			}
			var cmd tea.Cmd
			m.LabelModal, cmd = m.LabelModal.Update(keyMsg)
			return m, cmd
		}
	}

	if m.CommandBar.Active() {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			var cmd tea.Cmd
			m.CommandBar, cmd = m.CommandBar.Update(keyMsg)
			return m, cmd
		}
	}

	switch msg := msg.(type) {
	case detailLoaded:
		if msg.ctx.Err() == nil && m.detail != nil {
			if msg.err != nil {
				m.detail.Err = msg.err
			} else {
				m.detail.SetDetail(msg.item)
			}
		}
		return m, nil
	case openRepositories:
		m.repoCheck.Cancel()
		cmd := m.openRepositories()
		return m, cmd
	case repositoriesLoaded:
		if msg.ctx.Err() == nil && m.picker != nil {
			m.picker.loading = false
			m.picker.err = msg.err
			if msg.err == nil {
				p := m.picker
				p.pagesLoaded++
				p.more = msg.page.More
				p.appendMatches(msg.page.Repos)
				if !p.more && p.offset > 0 && len(p.matches) == p.offset {
					p.offset -= api.RepositoryPageSize
				}
				p.all = append(p.all, msg.page.Repos...)
				return m, m.loadPickerPage()
			}
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.CommandBar.SetWidth(m.Width)
		contentHeight := m.ContentHeight()
		m.PRsView.SetDimensions(m.Width, contentHeight)
		m.IssuesView.SetDimensions(m.Width, contentHeight)
		m.WorkflowsView.SetDimensions(m.Width, contentHeight)
		m.LogsView.SetDimensions(m.Width, contentHeight)
		if m.detail != nil {
			m.detail.SetDimensions(m.Width, contentHeight)
		}
		m.LabelModal.SetDimensions(m.Width, contentHeight)
		m.HelpModal.SetDimensions(m.Width, contentHeight)
		return m, nil

	case types.LabelsLoadedMsg:
		if !m.LabelModal.Active() || (msg.Ctx != nil && msg.Ctx.Err() != nil) {
			return m, nil
		}
		if msg.Err != nil {
			m.LabelModal.Close()
			m.ErrMsg = msg.Err.Error()
			return m, nil
		}
		m.LabelModal.SetLabels(msg.Available, msg.Selected)
		m.labelsReady = true
		return m, nil

	case checkRepository:
		m.repoCheck.Cancel()
		if msg.Repo.Host != "" && m.Repo.Host != "" && !strings.EqualFold(msg.Repo.Host, m.Repo.Host) {
			m.ErrMsg = "Restart Octodeck in a checkout on the target GitHub host"
			return m, nil
		}
		ctx := m.repoCheck.Start()
		return m, func() tea.Msg {
			err := m.Client.CheckRepository(ctx, msg.Repo)
			return repositoryChecked{ctx, msg.Repo, err}
		}
	case repositoryChecked:
		if msg.ctx.Err() != nil {
			return m, nil
		}
		m.repoCheck.Cancel()
		if msg.err != nil {
			m.ErrMsg = "Cannot open " + msg.repo.String() + ". Check spelling and access."
			return m, nil
		}
		return m.Update(types.RepoSwitchedMsg{Repo: msg.repo})
	case types.RepoSwitchedMsg:
		if msg.Repo.Host == "" {
			msg.Repo.Host = m.Repo.Host
		}
		if m.Repo.Host != "" && !strings.EqualFold(msg.Repo.Host, m.Repo.Host) {
			m.ErrMsg = "Restart Octodeck in a checkout on the target GitHub host"
			return m, nil
		}
		m.cancelReads()
		next := NewRootModel(m.Client.ForRepo(msg.Repo), msg.Repo, m.Viewer)
		next.ActiveView = m.ActiveView
		if next.ActiveView == types.ViewJobLogs {
			next.ActiveView = types.ViewWorkflows
		}
		resized, _ := next.Update(tea.WindowSizeMsg{Width: m.Width, Height: m.Height})
		next = resized.(RootModel)
		return next, next.reload()

	case types.NavigateMsg:
		if msg.Target == m.ActiveView {
			return m, nil
		}
		m.cancelReads()
		if m.ActiveView != types.ViewJobLogs {
			m.PrevView = m.ActiveView
		}
		m.ActiveView = msg.Target
		return m, m.reload()

	case types.FilterWorkflowsMsg:
		m.cancelReads()
		m.PrevView = m.ActiveView
		m.ActiveView = types.ViewWorkflows
		m.WorkflowsView.SetFilter(msg.CommitSHA, msg.PRNumber)
		return m, m.WorkflowsView.FetchRuns(msg.CommitSHA)

	case types.WorkflowsLoadedMsg:
		var cmd tea.Cmd
		m.WorkflowsView, cmd = m.WorkflowsView.Update(msg)
		return m, cmd

	case types.JobsLoadedMsg:
		var cmd tea.Cmd
		m.WorkflowsView, cmd = m.WorkflowsView.Update(msg)
		return m, cmd

	case types.OpenJobLogsMsg:
		m.cancelReads()
		ctx := m.logRequest.Start()
		m.LogsView.Path = m.WorkflowsView.Path()
		m.ActiveView = types.ViewJobLogs
		m.LogsView.SetLoading(msg.JobID, msg.JobName)
		return m, func() tea.Msg {
			content, err := m.Client.GetJobLogs(ctx, msg.JobID, 2*1024*1024)
			return types.LogsLoadedMsg{
				Ctx:     ctx,
				JobID:   msg.JobID,
				Content: content,
				Err:     err,
			}
		}

	case types.LogsLoadedMsg:
		if msg.Ctx != nil && msg.Ctx.Err() != nil {
			return m, nil
		}
		if msg.Err != nil {
			m.LogsView.SetError(msg.Err)
		} else {
			m.LogsView.SetLogs(msg.JobID, m.LogsView.JobName(), msg.Content)
		}
		return m, nil

	case types.ViewerResolvedMsg:
		if msg.Err != nil {
			m.ErrMsg = msg.Err.Error()
		} else {
			m.Viewer = msg.Viewer
		}
		return m, nil

	case types.PRsLoadedMsg:
		var cmd tea.Cmd
		m.PRsView, cmd = m.PRsView.Update(msg)
		return m, cmd

	case types.IssuesLoadedMsg:
		var cmd tea.Cmd
		m.IssuesView, cmd = m.IssuesView.Update(msg)
		return m, cmd

	case types.ErrMsg:
		if msg.Err != nil {
			m.ErrMsg = msg.Err.Error()
		}
		return m, nil

	case types.ActionMsg:
		m.ErrMsg = ""
		cmd := m.handleAction(msg.Action, msg.Arg)
		if msg.Action == "labels" && m.LabelModal.Active() {
			m.labelsReady = false
			m.LabelModal.SetLabels(nil, nil)
			ctx := m.labelRequest.Start()
			number := m.LabelModal.ItemNumber()
			client := m.Client
			return m, func() tea.Msg {
				available, selected, err := client.ListLabels(ctx, number)
				return types.LabelsLoadedMsg{Ctx: ctx, Available: available, Selected: selected, Err: err}
			}
		}
		return m, cmd

	case types.MutationResultMsg:
		if msg.Repo.Name != "" && msg.Repo != m.Repo {
			return m, nil
		}
		return m.handleMutationResult(msg)

	case tea.KeyMsg:
		if m.picker != nil {
			if msg.Type == tea.KeyCtrlC {
				m.picker.cancel()
				m.cancelReads()
				return m, tea.Quit
			}
			return m.pickerKey(msg)
		}
		if m.detail != nil {
			switch msg.String() {
			case "esc":
				m.closeDetail()
				return m, nil
			case "o":
				return m, m.openDetailInBrowser()
			case "r":
				cmd := m.openDetail()
				return m, cmd
			case "1", "2", "3", ":", "?", "q", "ctrl+c":
			default:
				return m, m.detail.Update(msg)
			}
		}
		if msg.Type == tea.KeyEnter && !m.searching && (m.ActiveView == types.ViewPRs || m.ActiveView == types.ViewIssues) {
			cmd := m.openDetail()
			return m, cmd
		}
		if m.searching && msg.Type != tea.KeyCtrlC {
			if msg.Type == tea.KeyEnter && m.isLabelQuery() {
				label := strings.Trim(strings.TrimSpace(m.searchQuery[len("label:"):]), `"`)
				m.searching = false
				cmd := m.IssuesView.FilterLabel(label)
				return m, cmd
			}
			m.updateSearch(msg)
			return m, nil
		}
		if msg.Type == tea.KeyRunes && strings.HasPrefix(string(msg.Runes), "/") && m.ActiveView != types.ViewJobLogs {
			m.searching = true
			m.searchQuery, m.searchStatus = "", ""
			if len(msg.Runes) > 1 {
				m.updateSearch(tea.KeyMsg{Type: tea.KeyRunes, Runes: msg.Runes[1:]})
			}
			return m, nil
		}
		if m.ActiveView == types.ViewJobLogs && m.LogsView.Searching && msg.Type != tea.KeyCtrlC {
			var cmd tea.Cmd
			m.LogsView, cmd = m.LogsView.Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "c":
			if m.ActiveView == types.ViewWorkflows && m.WorkflowsView.FromPR() {
				m.WorkflowsView.Cancel()
				m.WorkflowsView.ClearFilter()
				m.ActiveView = types.ViewPRs
				m.PrevView = types.ViewPRs
				return m, nil
			}
		case "1", "2", "3":
			target := map[string]types.ViewState{"1": types.ViewPRs, "2": types.ViewIssues, "3": types.ViewWorkflows}
			return m.Update(types.NavigateMsg{Target: target[msg.String()]})
		case ":":
			m.repoCheck.Cancel()
			m.ErrMsg = ""
			cmd := m.CommandBar.Activate()
			return m, cmd
		case "?":
			m.HelpModal.Open()
			return m, nil
		case "ctrl+c", "q":
			m.cancelReads()
			return m, tea.Quit
		case "esc":
			if m.ActiveView == types.ViewIssues && m.IssuesView.LabelFilter != "" {
				cmd := m.IssuesView.FilterLabel("")
				return m, cmd
			}
			if m.ActiveView == types.ViewJobLogs {
				m.logRequest.Cancel()
				m.ActiveView = types.ViewWorkflows
				return m, nil
			}
			if m.ActiveView == types.ViewWorkflows && m.WorkflowsView.Level() == views.LevelJobs {
				var subCmd tea.Cmd
				m.WorkflowsView, subCmd = m.WorkflowsView.Update(msg)
				return m, subCmd
			}
			if m.ActiveView != m.PrevView {
				m.cancelReads()
				m.ActiveView = m.PrevView
				return m, m.reload()
			}
			return m, nil
		}
	}

	// Route unhandled keys to the active sub-model
	var subCmd tea.Cmd
	switch m.ActiveView {
	case types.ViewPRs:
		m.PRsView, subCmd = m.PRsView.Update(msg)
	case types.ViewIssues:
		m.IssuesView, subCmd = m.IssuesView.Update(msg)
	case types.ViewWorkflows:
		m.WorkflowsView, subCmd = m.WorkflowsView.Update(msg)
	case types.ViewJobLogs:
		m.LogsView, subCmd = m.LogsView.Update(msg)
	}
	return m, subCmd
}

// ContentHeight calculates the vertical line budget available for child views.
func (m RootModel) ContentHeight() int {
	available := m.Height - HeaderHeight() - FooterHeight() - m.Theme.FrameBox.GetVerticalFrameSize()
	if available < 1 {
		return 1
	}
	return available
}

// View renders the complete composite screen: header, shortcuts, and active view.
func (m RootModel) View() string {
	header := m.renderHeader()
	shortcuts := m.renderFooter(m.Width, m.Theme)

	contentHeight := m.ContentHeight()

	var innerContent, pageNumber string
	switch m.ActiveView {
	case types.ViewPRs:
		innerContent = m.PRsView.View()
		pageNumber = m.PRsView.PageNumber()
	case types.ViewIssues:
		innerContent = m.IssuesView.View()
		pageNumber = m.IssuesView.PageNumber()
	case types.ViewWorkflows:
		innerContent = m.WorkflowsView.View()
		pageNumber = m.WorkflowsView.PageNumber()
	case types.ViewJobLogs:
		innerContent = m.LogsView.View()
	}

	if m.detail != nil {
		innerContent = m.detail.View()
		pageNumber = ""
	}
	if m.picker != nil {
		innerContent = m.picker.view(m.Width, contentHeight, m.Theme)
	}
	innerWidth := max(1, m.Width-m.Theme.FrameBox.GetHorizontalFrameSize())
	if m.LabelModal.Active() {
		innerContent = m.LabelModal.RenderOverlay(innerWidth, contentHeight)
	} else if m.HelpModal.Active() {
		innerContent = m.HelpModal.RenderOverlay(innerWidth, contentHeight)
	}
	bodyHeight := contentHeight
	if m.picker != nil || m.LabelModal.Active() || m.HelpModal.Active() || contentHeight < 2 {
		pageNumber = ""
	}
	if pageNumber != "" {
		bodyHeight--
	}
	body := lipgloss.NewStyle().MaxWidth(innerWidth).MaxHeight(bodyHeight).Render(innerContent)
	body = lipgloss.Place(innerWidth, bodyHeight, lipgloss.Left, lipgloss.Top, body)
	if pageNumber != "" {
		body += "\n" + lipgloss.PlaceHorizontal(innerWidth, lipgloss.Right, m.Theme.KeyDesc.Render(pageNumber+" "))
	}
	framedContent := m.Theme.FrameBox.Render(body)

	return lipgloss.JoinVertical(lipgloss.Top, header, shortcuts, framedContent)
}

func (m *RootModel) cancelReads() {
	m.closeDetail()
	m.repoCheck.Cancel()
	m.PRsView.Cancel()
	m.IssuesView.Cancel()
	m.WorkflowsView.Cancel()
	m.logRequest.Cancel()
	m.labelRequest.Cancel()
}

func (m RootModel) reload() tea.Cmd {
	switch m.ActiveView {
	case types.ViewPRs:
		return m.PRsView.FetchPRs(m.PRsView.Cursor())
	case types.ViewIssues:
		return m.IssuesView.FetchIssues(m.IssuesView.Cursor())
	case types.ViewWorkflows:
		return m.WorkflowsView.Reload()
	}
	return nil
}

func (m *RootModel) updateSearch(key tea.KeyMsg) {
	step := 0
	switch key.Type {
	case tea.KeyEsc, tea.KeyEnter:
		m.searching = false
		return
	case tea.KeyDown:
		step = 1
	case tea.KeyUp:
		step = -1
	case tea.KeyBackspace:
		if chars := []rune(m.searchQuery); len(chars) > 0 {
			m.searchQuery = string(chars[:len(chars)-1])
		}
	case tea.KeyRunes:
		m.searchQuery += string(key.Runes)
	case tea.KeySpace:
		m.searchQuery += " "
	default:
		return
	}
	m.searchStatus = ""
	if m.searchQuery == "" {
		return
	}
	if m.isLabelQuery() {
		m.searchStatus = "Enter filter all open issues"
		return
	}
	search := m.PRsView.Search
	switch m.ActiveView {
	case types.ViewIssues:
		search = m.IssuesView.Search
	case types.ViewWorkflows:
		search = m.WorkflowsView.Search
	}
	if search(m.searchQuery, step) {
		m.searchStatus = "↑↓ matches • Enter select"
	} else {
		m.searchStatus = "No matches on this page"
	}
}

func (m RootModel) isLabelQuery() bool {
	return m.ActiveView == types.ViewIssues && strings.HasPrefix(strings.ToLower(m.searchQuery), "label:")
}
