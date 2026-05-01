package tui

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/majdif47/filesdiff/internal/scan"
)

// requestApply validates that the requested copy direction is meaningful for
// the currently selected entry and returns a pendingAction to confirm. Returns
// nil if no action makes sense (e.g. pressing "b" on an Only-in-A entry).
func requestApply(m *Model, key string) *pendingAction {
	sel, ok := m.list.SelectedItem().(listItem)
	if !ok {
		return nil
	}
	rel := sel.Entry.RelPath
	srcRoot, dstRoot, label := m.scan.RootA, m.scan.RootB, "A → B"
	if key == "b" {
		srcRoot, dstRoot, label = m.scan.RootB, m.scan.RootA, "B → A"
	}

	switch sel.Entry.Status {
	case scan.StatusOnlyA:
		if key == "b" {
			m.statusMsg = "no B version to apply (file only in A)"
			return nil
		}
	case scan.StatusOnlyB:
		if key == "a" {
			m.statusMsg = "no A version to apply (file only in B)"
			return nil
		}
	}

	return &pendingAction{
		src:     joinUnder(srcRoot, rel),
		dst:     joinUnder(dstRoot, rel),
		relPath: rel,
		label:   label,
	}
}

// applyPending performs the file copy and updates the list to drop the entry
// (which is now identical) or refresh its cached diff if the copy created an
// asymmetry we couldn't predict.
func applyPending(m *Model) (tea.Cmd, error) {
	p := m.pending
	if p == nil {
		return nil, fmt.Errorf("nothing pending")
	}
	if err := copyFile(p.src, p.dst); err != nil {
		return nil, err
	}
	dropListItem(m, p.relPath)
	delete(m.diffCache, p.relPath)
	invalidateRenderCache(m, p.relPath)
	return refreshDiff(m), nil
}

// invalidateRenderCache drops every cached render for a given relPath (across
// view-mode/context/whitespace combinations) so the next refresh re-renders.
func invalidateRenderCache(m *Model, relPath string) {
	if m.renderCache == nil {
		return
	}
	for k := range m.renderCache {
		if k.relPath == relPath {
			delete(m.renderCache, k)
		}
	}
}

func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, info.Mode())
}

func dropListItem(m *Model, relPath string) {
	out := make([]list.Item, 0, len(m.allItems))
	for _, it := range m.allItems {
		li, ok := it.(listItem)
		if ok && li.Entry.RelPath == relPath {
			continue
		}
		out = append(out, it)
	}
	m.allItems = out
	syncListFromAll(m)
}
