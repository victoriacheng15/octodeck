package views

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
)

// PRsModel manages the state and table rendering for GitHub pull requests.
type PRsModel struct {
	*Request
	client api.Client
	table  table.Model
	prs    []types.PullRequest
	cursorPages
	loading bool
	err     error
	width   int
	height  int
}

// NewPRsModel constructs a PRsModel initialized with column headers.
func NewPRsModel(client api.Client) PRsModel {
	columns := []table.Column{
		{Title: "#", Width: 6},
		{Title: "Title", Width: 38},
		{Title: "Author", Width: 14},
		{Title: "Review", Width: 18},
		{Title: "CI", Width: 16},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
	)
	t.SetStyles(DefaultTableStyles())

	return PRsModel{
		Request: &Request{},
		client:  client,
		table:   t,
		loading: true,
	}
}

// Init triggers initial fetch of pull requests.
func (m PRsModel) Init() tea.Cmd {
	return m.FetchPRs("")
}

// FetchPRs dispatches an asynchronous command querying open pull requests.
func (m PRsModel) FetchPRs(cursor string) tea.Cmd {
	ctx := m.Start()
	return func() tea.Msg {
		prs, pageInfo, err := m.client.ListPullRequests(ctx, cursor, tablePageSize)
		return types.PRsLoadedMsg{
			Ctx:      ctx,
			Cursor:   cursor,
			PRs:      prs,
			PageInfo: pageInfo,
			Err:      err,
		}
	}
}

// SetDimensions updates the table viewport width and height responsively.
func (m *PRsModel) SetDimensions(width, height int) {
	m.width = width
	m.height = height

	// Reserve the two vertical frame borders.
	availableWidth := width - 2
	if availableWidth < 60 {
		availableWidth = 60
	}

	// 5 columns with cell padding (0, 1) and right border => 3 chars overhead per column
	numCols := 5
	colOverhead := numCols * 3
	usableWidth := availableWidth - colOverhead
	if usableWidth < 45 {
		usableWidth = 45
	}

	numWidth := 6
	reviewWidth := 16
	// The table counts ANSI color codes when truncating cells.
	ciWidth := 16

	remaining := usableWidth - numWidth - reviewWidth - ciWidth
	if remaining < 20 {
		remaining = 20
	}

	authorWidth := remaining * 25 / 100
	if authorWidth < 8 {
		authorWidth = 8
	} else if authorWidth > 20 {
		authorWidth = 20
	}

	titleWidth := remaining - authorWidth
	if titleWidth < 15 {
		titleWidth = 15
	}

	m.table.SetColumns([]table.Column{
		{Title: "#", Width: numWidth},
		{Title: "Title", Width: titleWidth},
		{Title: "Author", Width: authorWidth},
		{Title: "Review", Width: reviewWidth},
		{Title: "CI", Width: ciWidth},
	})

	m.table.SetWidth(availableWidth - 1)
	m.table.SetHeight(max(2, height-2))
}

// Update handles table navigation, pagination keystrokes, and loaded events.
func (m PRsModel) Update(msg tea.Msg) (PRsModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case types.PRsLoadedMsg:
		if msg.Ctx != nil && msg.Ctx.Err() != nil {
			return m, nil
		}
		m.loading = false
		m.err = msg.Err
		if msg.Err != nil {
			return m, nil
		}

		m.prs = msg.PRs
		if m.commit(msg.Cursor, msg.PageInfo) {
			m.table.SetCursor(0)
		}

		var rows []table.Row
		for _, pr := range m.prs {
			rows = append(rows, table.Row{
				"#" + strconv.Itoa(pr.Number),
				strings.Join(strings.Fields(StripANSI(pr.Title)), " "),
				pr.Author,
				RenderReviewDecision(pr.ReviewDecision),
				RenderCIStatus(pr.StatusCheckRollup),
			})
		}
		m.table.SetRows(rows)
		if len(rows) > 0 {
			m.table.SetCursor(m.table.Cursor())
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "[", "]":
			if cursor, ok := m.adjacent(msg.String()); ok && !m.loading {
				m.loading = true
				return m, m.FetchPRs(cursor)
			}
			return m, nil
		case "r":
			m.loading = true
			return m, m.FetchPRs(m.Cursor())
		case "w":
			if len(m.prs) > 0 {
				cursor := m.table.Cursor()
				if cursor >= 0 && cursor < len(m.prs) {
					pr := m.prs[cursor]
					return m, func() tea.Msg {
						return types.FilterWorkflowsMsg{
							CommitSHA: pr.HeadRefOid,
							PRNumber:  pr.Number,
						}
					}
				}
			}
		}
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// SelectedPR returns the currently focused pull request in the table.
func (m PRsModel) SelectedPR() (types.PullRequest, bool) {
	if len(m.prs) == 0 {
		return types.PullRequest{}, false
	}
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.prs) {
		return types.PullRequest{}, false
	}
	return m.prs[cursor], true
}

// View renders the table or state message.
func (m PRsModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("\n  Error loading pull requests: %v\n  Press 'r' to retry.", m.err)
	}

	if m.loading && len(m.prs) == 0 {
		return "\n  Loading pull requests..."
	}

	if len(m.prs) == 0 {
		return "\n  No open pull requests found."
	}

	return m.table.View()
}
