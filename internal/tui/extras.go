package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

// jumpToHunk scrolls the viewport to the next (delta=+1) or previous
// (delta=-1) hunk start in the rendered diff content.
func jumpToHunk(m *Model, delta int) {
	if len(m.hunkLines) == 0 {
		return
	}
	cur := m.viewport.YOffset
	target := cur
	if delta > 0 {
		for _, off := range m.hunkLines {
			if off > cur {
				target = off
				break
			}
		}
	} else {
		for i := len(m.hunkLines) - 1; i >= 0; i-- {
			if m.hunkLines[i] < cur {
				target = m.hunkLines[i]
				break
			}
		}
	}
	m.viewport.SetYOffset(target)
}

// editorClosedMsg is emitted after $EDITOR exits.
type editorClosedMsg struct {
	relPath string
	side    string // "a" or "b"
	err     error
}

func openInEditor(m *Model, side string) tea.Cmd {
	sel, ok := m.list.SelectedItem().(listItem)
	if !ok {
		return nil
	}
	rel := sel.Entry.RelPath

	// Validate that the requested side has a file.
	if side == "a" && sel.Entry.Status == scan.StatusOnlyB {
		m.statusMsg = "no A version (file only in B) — try E"
		return nil
	}
	if side == "b" && sel.Entry.Status == scan.StatusOnlyA {
		m.statusMsg = "no B version (file only in A) — try e"
		return nil
	}

	root := m.scan.RootA
	if side == "b" {
		root = m.scan.RootB
	}
	path := joinUnder(root, rel)

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	cmd := exec.Command(editor, path)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editorClosedMsg{relPath: rel, side: side, err: err}
	})
}

func handleEditorClosed(m *Model, msg editorClosedMsg) tea.Cmd {
	if msg.err != nil {
		m.statusMsg = "✘ editor: " + msg.err.Error()
		return nil
	}
	pathA := joinUnder(m.scan.RootA, msg.relPath)
	pathB := joinUnder(m.scan.RootB, msg.relPath)

	if !fileExists(pathA) || !fileExists(pathB) {
		invalidateRenderCache(m, msg.relPath)
		m.statusMsg = "✔ saved"
		return refreshDiff(m)
	}
	hunks, err := diff.Compute(pathA, pathB)
	if err != nil {
		m.statusMsg = "✘ recompute: " + err.Error()
		return nil
	}
	invalidateRenderCache(m, msg.relPath)
	if hunks == nil {
		dropListItem(m, msg.relPath)
		delete(m.diffCache, msg.relPath)
		m.statusMsg = "✔ saved — files now identical"
	} else {
		m.diffCache[msg.relPath] = hunks
		adds, dels := countChanges(hunks)
		f := false
		updateListFull(m, msg.relPath, &f, adds, dels)
		m.statusMsg = fmt.Sprintf("✔ saved (+%d -%d)", adds, dels)
	}
	return refreshDiff(m)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// updateListFull updates an item in place with new identity/stat values.
func updateListFull(m *Model, relPath string, identical *bool, adds, dels int) {
	for idx, it := range m.allItems {
		li, ok := it.(listItem)
		if !ok || li.Entry.RelPath != relPath {
			continue
		}
		li.Identical = identical
		li.Adds = adds
		li.Dels = dels
		m.allItems[idx] = li
	}
	syncListFromAll(m)
}

// renderHelp returns the help overlay content.
func renderHelp(width, height int) string {
	rows := []struct{ key, desc string }{
		{"navigation", ""},
		{"↑ / k", "previous file"},
		{"↓ / j", "next file"},
		{"/", "filter file list by name"},
		{"enter", "focus diff pane"},
		{"esc", "focus list pane"},
		{"n", "next change in diff (when focused)"},
		{"N", "previous change in diff (when focused)"},

		{"view", ""},
		{"t", "toggle unified ↔ side-by-side"},
		{"f", "cycle status filter (all → changed → only-A → only-B)"},
		{"c", "cycle context lines (0 → 5 → 10 → 25)"},
		{"w", "toggle whitespace-only changes"},
		{"?", "this help screen"},

		{"actions", ""},
		{"a", "overwrite B with A's version (with confirm)"},
		{"b", "overwrite A with B's version (with confirm)"},
		{"e", "open A's version in $EDITOR"},
		{"E", "open B's version in $EDITOR"},

		{"general", ""},
		{"q / ctrl+c", "quit"},
		{"any key", "dismiss this help"},
	}

	var b strings.Builder
	b.WriteString(brandTitle() + helpTitle.Render(" — keybindings"))
	b.WriteByte('\n')
	for _, r := range rows {
		if r.desc == "" {
			b.WriteString(helpGroup.Render(strings.ToUpper(r.key)))
			b.WriteByte('\n')
			continue
		}
		b.WriteString(helpKey.Render(r.key))
		b.WriteString(helpDesc.Render(r.desc))
		b.WriteByte('\n')
	}

	panel := helpPanel.Render(b.String())
	if width > 0 && height > 0 {
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, panel)
	}
	return panel
}
