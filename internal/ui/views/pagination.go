package views

import "fmt"
import "github.com/victoriacheng15/octodeck/internal/types"

// cursorPages records the "after" value for each visited GraphQL page.
// Commit a change only after a successful response so retries stay on the
// last displayed page.
const tablePageSize = 25

type cursorPages struct {
	totalCount int
	history    []string
	next       string
}

func (p cursorPages) Cursor() string {
	if len(p.history) == 0 {
		return ""
	}
	return p.history[len(p.history)-1]
}

func (p cursorPages) adjacent(key string) (string, bool) {
	switch key {
	case "[":
		if len(p.history) == 1 {
			return "", true
		}
		if len(p.history) > 1 {
			return p.history[len(p.history)-2], true
		}
	case "]":
		return p.next, p.next != ""
	}
	return "", false
}

func (p *cursorPages) commit(cursor string, info types.PageInfo) bool {
	p.totalCount = info.TotalCount
	p.next = ""
	if info.HasNextPage {
		p.next = info.EndCursor
	}
	if cursor == p.Cursor() {
		return false
	}
	previous, ok := p.adjacent("[")
	switch {
	case cursor == "":
		p.history = nil
	case ok && cursor == previous:
		p.history = p.history[:len(p.history)-1]
	default:
		p.history = append(p.history, cursor)
	}
	return true
}

func (p cursorPages) PageNumber() string {
	current := len(p.history) + 1
	total := (p.totalCount + tablePageSize - 1) / tablePageSize
	return fmt.Sprintf("%d/%d", current, max(current, total))
}
