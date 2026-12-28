package views

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DefaultRepoLabels provides standard GitHub labels when repo labels are not separately hydrated.
var DefaultRepoLabels = []string{
	"bug",
	"documentation",
	"duplicate",
	"enhancement",
	"good first issue",
	"help wanted",
	"invalid",
	"question",
	"ui",
	"wontfix",
}

// LabelModal provides an interactive coordinate-aware overlay for viewing and toggling item labels.
type LabelModal struct {
	active     bool
	itemNumber int
	itemTitle  string
	itemID     string
	isPR       bool
	labels     []string
	matches    []string
	query      string
	Searching  bool
	selected   map[string]bool
	cursor     int
	width      int
	height     int
}

// NewLabelModal constructs an inactive label modal.
func NewLabelModal() LabelModal {
	return LabelModal{
		selected: make(map[string]bool),
	}
}

// Active reports whether the modal overlay is currently open.
func (m LabelModal) Active() bool {
	return m.active
}

// ItemNumber returns the number of the item currently being edited.
func (m LabelModal) ItemNumber() int {
	return m.itemNumber
}

// ItemID returns the GraphQL node ID of the item currently being edited.
func (m LabelModal) ItemID() string {
	return m.itemID
}

// IsPR reports whether the target item is a pull request.
func (m LabelModal) IsPR() bool {
	return m.isPR
}

// Open activates the modal for a specific issue or pull request.
func (m *LabelModal) Open(number int, title string, itemID string, isPR bool, currentLabels []string) {
	m.active = true
	m.Searching = false
	m.query = ""
	m.itemNumber = number
	m.itemTitle = title
	m.itemID = itemID
	m.isPR = isPR
	m.SetLabels(DefaultRepoLabels, currentLabels)
}

// Close dismisses the modal overlay without applying uncommitted changes.
func (m *LabelModal) Close() {
	m.active = false
}

// SelectedLabels returns the slice of currently checked label names.
func (m LabelModal) SelectedLabels() []string {
	var checked []string
	for _, l := range m.labels {
		if m.selected[l] {
			checked = append(checked, l)
		}
	}
	return checked
}

// SetDimensions updates the viewport bounding box available for modal placement.
func (m *LabelModal) SetDimensions(width, height int) {
	m.width = width
	m.height = height
}

// Update handles navigation and toggling keystrokes within the modal.
func (m LabelModal) Update(msg tea.Msg) (LabelModal, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if m.Searching {
			switch keyMsg.Type {
			case tea.KeyEscape:
				m.Searching = false
				m.query = ""
			case tea.KeyEnter:
				if len(m.matches) > 0 {
					m.toggle()
					m.Searching = false
				}
				return m, nil
			case tea.KeyUp, tea.KeyDown:
			// Use the same wraparound navigation as the unfiltered list.
			case tea.KeyBackspace:
				if chars := []rune(m.query); len(chars) > 0 {
					m.query = string(chars[:len(chars)-1])
				}
			case tea.KeyRunes:
				m.query += string(keyMsg.Runes)
			case tea.KeySpace:
				m.query += " "
			}
			if keyMsg.Type != tea.KeyUp && keyMsg.Type != tea.KeyDown {
				m.filter()
				return m, nil
			}
		}
		switch keyMsg.String() {
		case "/":
			m.Searching = true
		case "esc":
			if m.query != "" {
				m.query = ""
				m.filter()
			} else {
				m.Close()
			}
		case "up", "k":
			if len(m.matches) > 0 {
				m.cursor = (m.cursor + len(m.matches) - 1) % len(m.matches)
			}
		case "down", "j":
			if len(m.matches) > 0 {
				m.cursor = (m.cursor + 1) % len(m.matches)
			}
		case " ", "enter":
			m.toggle()
		}
	}
	return m, nil
}

func (m *LabelModal) toggle() {
	if len(m.matches) > 0 {
		name := m.matches[m.cursor]
		m.selected[name] = !m.selected[name]
	}
}

func (m *LabelModal) filter() {
	m.cursor = 0
	m.matches = nil
	query := strings.ToLower(m.query)
	for _, name := range m.labels {
		if strings.Contains(strings.ToLower(name), query) {
			m.matches = append(m.matches, name)
		}
	}
}

// RenderOverlay renders the centered modal box using lipgloss.Place.
func (m LabelModal) RenderOverlay(width, height int) string {
	if !m.active {
		return ""
	}

	boxBorder := lipgloss.RoundedBorder()
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#cba6f7")).
		MarginBottom(1)

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6c7086")).
		MarginBottom(1)

	cursorStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#89b4fa"))

	checkedStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#a6e3a1"))

	normalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#cdd6f4"))

	itemType := "Issue"
	if m.isPR {
		itemType = "PR"
	}

	titleText := fmt.Sprintf("Manage Labels: %s #%d", itemType, m.itemNumber)
	if m.itemTitle != "" {
		displayTitle := m.itemTitle
		if len(displayTitle) > 30 {
			displayTitle = displayTitle[:27] + "..."
		}
		titleText += fmt.Sprintf(" (%s)", displayTitle)
	}

	var lines []string
	lines = append(lines, titleStyle.Render(titleText))
	if m.Searching {
		lines = append(lines, hintStyle.Render("↑↓ move • Enter toggle • Esc clear"))
	} else if m.query != "" {
		lines = append(lines, "/ "+m.query, hintStyle.Render("Space: toggle • s: save • Esc: clear"))
	} else {
		lines = append(lines, hintStyle.Render("/ Search  Space: toggle  s: save  Esc: close"))
	}
	if len(m.matches) == 0 && m.query != "" {
		lines = append(lines, "No matching labels")
	}

	maxVisible := min(8, max(1, height-len(lines)-7))
	startIdx := 0
	if m.cursor >= maxVisible {
		startIdx = m.cursor - maxVisible + 1
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.matches) {
		endIdx = len(m.matches)
	}

	for i := startIdx; i < endIdx; i++ {
		l := m.matches[i]
		box := "[ ]"
		if m.selected[l] {
			box = checkedStyle.Render("[x]")
		}

		line := fmt.Sprintf("%s %s", box, l)
		if i == m.cursor {
			line = cursorStyle.Render("> " + line)
		} else {
			line = normalStyle.Render("  " + line)
		}
		lines = append(lines, line)
	}

	dialogWidth := 50
	if width < 54 {
		dialogWidth = width - 4
		if dialogWidth < 20 {
			dialogWidth = 20
		}
	}

	modalBox := lipgloss.NewStyle().
		Border(boxBorder).
		BorderForeground(colorMauve).
		Padding(1, 2).
		Width(dialogWidth).
		Render(strings.Join(lines, "\n"))

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		modalBox,
	)
}

func (m *LabelModal) SetLabels(available, selected []string) {
	m.selected = make(map[string]bool)
	all := make(map[string]bool)
	for _, name := range available {
		all[name] = true
	}
	for _, name := range selected {
		all[name] = true
		m.selected[name] = true
	}
	m.labels = nil
	for name := range all {
		m.labels = append(m.labels, name)
	}
	sort.Strings(m.labels)
	m.filter()
}

func (m LabelModal) SearchQuery() string { return m.query }
