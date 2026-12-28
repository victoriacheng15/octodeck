package views

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victoriacheng15/octodeck/internal/types"
)

// LogsModel provides a scrollable, line-numbered viewport for inspecting Actions job logs.
type LogsModel struct {
	viewport   viewport.Model
	Path       string
	Searching  bool
	query      string
	matches    []int
	match      int
	jobID      int64
	jobName    string
	rawContent string
	lines      []string
	loading    bool
	err        error
	width      int
	height     int
}

// NewLogsModel constructs an empty LogsModel initialized with a 80x20 viewport.
func NewLogsModel() LogsModel {
	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().Padding(0, 1)

	return LogsModel{
		viewport: vp,
		loading:  false,
		width:    80,
		height:   20,
	}
}

// SetDimensions sets viewport width and height responsively.
func (m *LogsModel) SetDimensions(width, height int) {
	m.width = width
	m.height = height

	contentHeight := height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}

	m.viewport.Width = width - 2
	m.viewport.Height = contentHeight
}

// SetLoading flags the viewer as fetching logs for a specific job.
func (m *LogsModel) SetLoading(jobID int64, jobName string) {
	m.jobID = jobID
	m.jobName = jobName
	m.Searching = false
	m.query = ""
	m.matches = nil
	m.loading = true
	m.err = nil
	m.rawContent = ""
	m.lines = nil
}

// JobName returns the active job name.
func (m LogsModel) JobName() string {
	return m.jobName
}

// SetLogs parses, sanitizes, numbers, and sets plain-text log content in the viewport.
func (m *LogsModel) SetLogs(jobID int64, jobName, content string) {
	m.jobID = jobID
	m.jobName = jobName
	m.rawContent = content
	m.loading = false
	m.err = nil

	sanitizedLines := SanitizeLogs(content)
	m.lines = sanitizedLines

	totalLines := len(sanitizedLines)
	if totalLines == 0 {
		m.viewport.SetContent("  (No log output available for this job)")
		return
	}

	gutterWidth := len(strconv.Itoa(totalLines))
	if gutterWidth < 2 {
		gutterWidth = 2
	}

	numStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#6c7086"))
	barStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#313244"))

	var formatted []string
	formatStr := fmt.Sprintf("%%%dd ", gutterWidth)
	bar := barStyle.Render("│ ")

	for i, line := range sanitizedLines {
		lineNum := numStyle.Render(fmt.Sprintf(formatStr, i+1))
		formatted = append(formatted, lineNum+bar+line)
	}

	m.viewport.SetContent(strings.Join(formatted, "\n"))
	m.viewport.GotoTop()
}

// SetError updates the viewer error banner.
func (m *LogsModel) SetError(err error) {
	m.err = err
	m.loading = false
}

// Update processes viewport scrolling, navigation, and exit keys.
func (m LogsModel) Update(msg tea.Msg) (LogsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.Searching {
			switch msg.Type {
			case tea.KeyEsc:
				m.Searching = false
				m.query = ""
			case tea.KeyEnter:
				m.Searching = false
				m.findMatches()
			case tea.KeyBackspace:
				if chars := []rune(m.query); len(chars) > 0 {
					m.query = string(chars[:len(chars)-1])
				}
			case tea.KeySpace:
				m.query += " "
			case tea.KeyRunes:
				m.query += string(msg.Runes)
			}
			return m, nil
		}
		switch msg.String() {
		case "/":
			if m.loading || m.err != nil {
				return m, nil
			}
			m.Searching = true
			m.query = ""
			m.matches = nil
			return m, nil
		case "n", "N":
			if len(m.matches) > 0 {
				step := 1
				if msg.String() == "N" {
					step = -1
				}
				m.match = (m.match + step + len(m.matches)) % len(m.matches)
				m.viewport.SetYOffset(m.matches[m.match])
			}
			return m, nil
		case "esc", "q":
			return m, func() tea.Msg {
				return types.NavigateMsg{Target: types.ViewWorkflows}
			}
		case "g":
			m.viewport.GotoTop()
			return m, nil
		case "G":
			m.viewport.GotoBottom()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// View renders the log header and scrollable viewport.
func (m LogsModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("\n  Error loading job logs: %v\n  Press Esc to return.", m.err)
	}

	if m.loading {
		return fmt.Sprintf("\n  Fetching logs for job %s (#%d)...", m.jobName, m.jobID)
	}

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#cba6f7")).
		Bold(true).
		Padding(0, 1)

	dimStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6c7086"))

	title := fmt.Sprintf("Logs > %s (#%d) [%d lines]", m.jobName, m.jobID, len(m.lines))
	if m.Path != "" {
		title = m.Path + " → " + m.jobName
	}
	hints := fmt.Sprintf(" (%d%%)", int(m.viewport.ScrollPercent()*100))
	if m.Searching {
		hints = " Enter search • Esc cancel"
	} else if m.query != "" {
		hints = " No matches"
		if len(m.matches) > 0 {
			hints = fmt.Sprintf(" %d/%d • line %d • n/N", m.match+1, len(m.matches), m.matches[m.match]+1)
		}
	}
	header := headerStyle.MaxWidth(max(1, m.width-lipgloss.Width(hints)-2)).Render(title) + dimStyle.Render(hints)
	return header + "\n" + m.viewport.View()
}

func (m *LogsModel) findMatches() {
	m.matches = nil
	m.match = 0
	if m.query == "" {
		return
	}
	query := strings.ToLower(m.query)
	for i, line := range m.lines {
		if strings.Contains(strings.ToLower(line), query) {
			m.matches = append(m.matches, i)
		}
	}
	if len(m.matches) > 0 {
		m.viewport.SetYOffset(m.matches[0])
	}
}

func (m LogsModel) SearchQuery() string { return m.query }
