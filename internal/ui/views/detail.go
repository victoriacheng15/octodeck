package views

import (
	"fmt"
	"net/url"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/victoriacheng15/octodeck/internal/types"
)

type DetailModel struct {
	viewport viewport.Model
	item     types.ItemDetail
	kind     string
	loading  bool
	Err      error
}

func NewDetailModel(kind string, item types.ItemDetail) *DetailModel {
	return &DetailModel{kind: kind, item: item, loading: true, viewport: viewport.New(78, 12)}
}

func cleanDetail(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, StripANSI(text))
}

func (m *DetailModel) SetDimensions(width, height int) {
	m.viewport.Height = max(1, height-1)
	width = max(1, width-2)
	if width != m.viewport.Width {
		m.viewport.Width = width
		if !m.loading {
			m.renderBody()
		}
	}
	m.viewport.SetYOffset(m.viewport.YOffset)
}

func (m *DetailModel) SetDetail(detail types.ItemDetail) {
	m.item = detail
	m.loading = false
	m.renderBody()
	m.viewport.GotoTop()
}

func (m *DetailModel) renderBody() {
	body := cleanDetail(m.item.Body)
	if strings.TrimSpace(body) == "" {
		body = "No description provided."
	}
	renderer, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(max(10, m.viewport.Width-2)))
	if err == nil {
		if rendered, err := renderer.Render(body); err == nil {
			body = strings.Trim(rendered, "\n")
		}
	}
	author := cleanDetail(m.item.Author)
	if author == "" {
		author = "unknown"
	}
	metadata := " @" + author
	if len(m.item.Labels) > 0 {
		metadata += "   •   " + cleanDetail(strings.Join(m.item.Labels, " · "))
	}
	meta := lipgloss.NewStyle().Foreground(colorGreen).Render(metadata)
	linkStyle := lipgloss.NewStyle().Foreground(colorBlue).Underline(true)
	for _, link := range m.item.PullRequestURLs {
		parsed, err := url.Parse(link)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || cleanDetail(link) != link {
			continue
		}
		meta += "\n PR  " + ansi.SetHyperlink(link) + linkStyle.Render(link) + ansi.ResetHyperlink()
	}
	if m.item.LinksUnavailable {
		meta += "\n Linked PRs unavailable"
	}
	m.viewport.SetContent(ansi.Hardwrap(meta+"\n\n"+body, m.viewport.Width, true))
}

func (m *DetailModel) Update(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "g":
			m.viewport.GotoTop()
			return nil
		case "G":
			m.viewport.GotoBottom()
			return nil
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return cmd
}

func (m DetailModel) View() string {
	title := fmt.Sprintf(" %s #%d  %s", m.kind, m.item.Number, cleanDetail(m.item.Title))
	header := lipgloss.NewStyle().Bold(true).Foreground(colorMauve).MaxWidth(m.viewport.Width).MaxHeight(1).Render(title)
	if m.Err != nil {
		return header + "\n\n  " + cleanDetail(m.Err.Error()) + "\n  Press r to retry."
	}
	if m.loading {
		return header + "\n\n  Loading description…"
	}
	return header + "\n" + m.viewport.View()
}

func (m DetailModel) URL() string { return m.item.URL }
