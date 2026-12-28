package views

import (
	"strings"

	"github.com/charmbracelet/bubbles/table"
)

// Search moves the table cursor without changing the mapping to domain rows.
func searchRows(t *table.Model, query string, step int) bool {
	rows := t.Rows()
	query = strings.ToLower(query)
	for offset := 0; offset < len(rows); offset++ {
		index := offset
		if step != 0 {
			index = (t.Cursor() + step*(offset+1) + len(rows)) % len(rows)
		}
		if strings.Contains(strings.ToLower(strings.Join(rows[index], " ")), query) {
			t.SetCursor(index)
			return true
		}
	}
	return false
}

func (m *PRsModel) Search(query string, step int) bool    { return searchRows(&m.table, query, step) }
func (m *IssuesModel) Search(query string, step int) bool { return searchRows(&m.table, query, step) }
func (m *WorkflowsModel) Search(query string, step int) bool {
	if m.level == LevelJobs {
		return searchRows(&m.jobsTable, query, step)
	}
	return searchRows(&m.runsTable, query, step)
}
