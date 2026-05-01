package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/majdif47/filesdiff/internal/scan"
)

func filterItems(items []list.Item, mode statusFilterMode) []list.Item {
	if mode == filterAll {
		return items
	}
	out := make([]list.Item, 0, len(items))
	for _, it := range items {
		li, ok := it.(listItem)
		if !ok {
			continue
		}
		if matchesStatusFilter(li, mode) {
			out = append(out, it)
		}
	}
	return out
}

func matchesStatusFilter(li listItem, mode statusFilterMode) bool {
	switch mode {
	case filterAll:
		return true
	case filterChanged:
		return li.Entry.Status == scan.StatusBoth
	case filterOnlyA:
		return li.Entry.Status == scan.StatusOnlyA
	case filterOnlyB:
		return li.Entry.Status == scan.StatusOnlyB
	}
	return true
}

func cycleStatusFilter(m *Model) tea.Cmd {
	m.statusFilter = (m.statusFilter + 1) % 4
	syncListFromAll(m)
	cmd := refreshDiff(m)
	m.statusMsg = "filter: " + statusFilterLabel(m.statusFilter)
	return cmd
}

func statusFilterLabel(mode statusFilterMode) string {
	switch mode {
	case filterChanged:
		return "changed"
	case filterOnlyA:
		return "only A"
	case filterOnlyB:
		return "only B"
	default:
		return "all"
	}
}

func cycleContext(m *Model) tea.Cmd {
	switch m.contextLines {
	case 0:
		m.contextLines = 5
	case 5:
		m.contextLines = 10
	case 10:
		m.contextLines = 25
	default:
		m.contextLines = 0
	}
	if m.contextLines == 0 {
		m.statusMsg = "context: none"
	} else {
		m.statusMsg = fmt.Sprintf("context: %d lines", m.contextLines)
	}
	return refreshDiff(m)
}

// syncListFromAll rebuilds the visible list from m.allItems with the current
// status filter applied.
func syncListFromAll(m *Model) {
	m.list.SetItems(filterItems(m.allItems, m.statusFilter))
}
