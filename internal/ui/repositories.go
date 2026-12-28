package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/victoriacheng15/octodeck/internal/api"
	"github.com/victoriacheng15/octodeck/internal/types"
)

type openRepositories struct{}
type checkRepository struct{ Repo types.RepoContext }
type repositoryChecked struct {
	ctx  context.Context
	repo types.RepoContext
	err  error
}
type repositoriesLoaded struct {
	ctx  context.Context
	page api.RepositoryPage
	err  error
}

type repoPicker struct {
	ctx                 context.Context
	cancel              context.CancelFunc
	pagesLoaded, offset int
	more                bool
	loading, searching  bool
	err                 error
	query               string
	all, matches        []types.RepoContext
	cursor              int
}

func (m *RootModel) openRepositories() tea.Cmd {
	if m.picker != nil {
		m.picker.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.picker = &repoPicker{ctx: ctx, cancel: cancel, more: true}
	return m.loadPickerPage()
}

// Fetch only until the requested result page is full. All queries share
// the same ordered source pages, so edits can reuse an in-flight read.
func (m RootModel) loadPickerPage() tea.Cmd {
	p := m.picker
	if p.loading || !p.more || p.err != nil || len(p.matches) >= p.offset+api.RepositoryPageSize {
		return nil
	}
	p.loading = true
	ctx, page, client := p.ctx, p.pagesLoaded+1, m.Client
	return func() tea.Msg {
		result, err := client.ListRepositories(ctx, page)
		return repositoriesLoaded{ctx, result, err}
	}
}

func (p repoPicker) visibleMatches() []types.RepoContext {
	return p.matches[p.offset:min(len(p.matches), p.offset+api.RepositoryPageSize)]
}

func (p *repoPicker) filter() {
	p.cursor = 0
	p.offset = 0
	p.matches = nil
	p.appendMatches(p.all)
}

func (p *repoPicker) appendMatches(repos []types.RepoContext) {
	query := strings.ToLower(strings.TrimSpace(p.query))
	for _, repo := range repos {
		name := strings.ToLower(repo.String())
		matched := true
		for _, letter := range query {
			_, rest, ok := strings.Cut(name, string(letter))
			if !ok {
				matched = false
				break
			}
			name = rest
		}
		if matched {
			p.matches = append(p.matches, repo)
		}
	}
}

func (m RootModel) pickerKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := m.picker
	if key.String() == "[" || key.String() == "]" {
		if key.String() == "[" && p.offset > 0 {
			p.offset -= api.RepositoryPageSize
		} else if key.String() == "]" && len(p.visibleMatches()) == api.RepositoryPageSize && (p.more || len(p.matches) > p.offset+api.RepositoryPageSize) {
			p.offset += api.RepositoryPageSize
		} else {
			return m, nil
		}
		p.cursor = 0
		return m, m.loadPickerPage()
	}
	switch key.Type {
	case tea.KeyEsc:
		if p.searching {
			p.searching = false
			p.query = ""
			p.filter()
		} else {
			p.cancel()
			m.picker = nil
		}
	case tea.KeyEnter:
		if len(p.visibleMatches()) > 0 {
			repo := p.visibleMatches()[p.cursor]
			p.cancel()
			m.picker = nil
			return m.Update(types.RepoSwitchedMsg{Repo: repo})
		}
	case tea.KeyDown:
		p.cursor = min(p.cursor+1, max(0, len(p.visibleMatches())-1))
	case tea.KeyUp:
		p.cursor = max(0, p.cursor-1)
	case tea.KeyBackspace:
		if chars := []rune(p.query); len(chars) > 0 {
			p.query = string(chars[:len(chars)-1])
			p.filter()
		}
	case tea.KeyRunes:
		if key.String() == "r" && p.err != nil {
			p.err = nil
			return m, m.loadPickerPage()
		}
		if p.searching {
			p.query += string(key.Runes)
			p.filter()
			break
		}
		switch key.String() {
		case "/":
			p.searching = true
		case "j":
			return m.pickerKey(tea.KeyMsg{Type: tea.KeyDown})
		case "k":
			return m.pickerKey(tea.KeyMsg{Type: tea.KeyUp})
		case "q":
			p.cancel()
			m.picker = nil
		}
	}
	if m.picker == nil {
		return m, nil
	}
	return m, m.loadPickerPage()
}

func (p repoPicker) view(width, height int, theme Theme) string {
	matches := p.visibleMatches()
	title := fmt.Sprintf("Repositories (%d/%d) • Page %d", len(p.matches), len(p.all), p.offset/api.RepositoryPageSize+1)
	if p.loading {
		title += " • Loading…"
	} else if p.more || len(p.matches) > p.offset+len(matches) {
		title += " • More available"
	}
	lines := []string{theme.RepoName.Render(title)}
	if p.searching {
		lines = append(lines, "/ "+p.query+"▏")
	}
	if p.err != nil {
		lines = append(lines, p.err.Error(), "Press r to retry")
	}
	if len(matches) == 0 {
		if !p.loading && p.err == nil {
			lines = append(lines, "No matching repositories")
		}
	} else {
		visible := max(1, height-len(lines))
		start := max(0, p.cursor-visible+1)
		for i := start; i < min(start+visible, len(matches)); i++ {
			name := matches[i].String()
			if i == p.cursor {
				lines = append(lines, theme.ActiveTab.Render("› "+name))
			} else {
				lines = append(lines, "   "+name)
			}
		}
	}
	return lipgloss.NewStyle().MaxWidth(max(1, width-2)).MaxHeight(height).Render(strings.Join(lines, "\n"))
}
