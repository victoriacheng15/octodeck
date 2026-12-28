package views

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/victoriacheng15/octodeck/internal/types"
)

func TestDetailBody(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"", "No description provided."},
		{"**first**\x1b[2J\x07", "first"},
	} {
		m := NewDetailModel("Issue", types.ItemDetail{})
		m.SetDimensions(80, 13)
		m.SetDetail(types.ItemDetail{Body: tc.body})
		if !strings.Contains(StripANSI(m.View()), tc.want) || strings.Contains(m.View(), "\x1b[2J") || strings.Contains(m.View(), "\x07") {
			t.Fatal(m.View())
		}
	}
	m := NewDetailModel("PR", types.ItemDetail{})
	m.SetDimensions(80, 13)
	m.SetDetail(types.ItemDetail{Body: strings.Repeat("paragraph\n\n", 30) + "last line"})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("G")})
	if !strings.Contains(StripANSI(m.View()), "last line") {
		t.Fatal(m.View())
	}
}

func TestDetailPullRequestLinks(t *testing.T) {
	m := NewDetailModel("Issue", types.ItemDetail{})
	link := "https://github.com/team/project/pull/42"
	m.SetDetail(types.ItemDetail{PullRequestURLs: []string{link, "https://invalid.test/\x07"}})
	output := StripANSI(m.View())
	if !strings.Contains(output, link) || strings.Contains(output, "invalid.test") {
		t.Fatal(output)
	}
}
