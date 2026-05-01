package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	it, ok := item.(listItem)
	if !ok {
		return
	}
	icon := iconFor(it)
	stat := statBadge(it)

	maxW := m.Width()
	if maxW <= 0 {
		maxW = 80
	}
	reserved := 5 + lipgloss.Width(stat) + 1
	pathW := maxW - reserved
	if pathW < 10 {
		pathW = 10
	}
	path := truncate(it.Entry.RelPath, pathW)
	pathPad := strings.Repeat(" ", pathW-lipgloss.Width(path))

	selected := index == m.Index()
	var bar string
	if selected {
		bar = selectedBarStyle.Render("▎")
	} else {
		bar = " "
	}

	core := fmt.Sprintf(" %s %s%s %s", icon, path, pathPad, stat)
	if selected {
		core = selectedRowStyle.Render(core)
	} else {
		core = rowStyle.Render(core)
	}
	fmt.Fprint(w, bar+core)
}

func iconFor(it listItem) string {
	switch it.Entry.Status {
	case scan.StatusOnlyA:
		return iconOnlyAStyle.Render("◀ ")
	case scan.StatusOnlyB:
		return iconOnlyBStyle.Render("▶ ")
	case scan.StatusBoth:
		if it.Identical == nil {
			return iconUnknownSty.Render("• ")
		}
		if *it.Identical {
			return iconEqualStyle.Render("≡ ")
		}
		return iconDiffStyle.Render("≠ ")
	}
	return "  "
}

func statBadge(it listItem) string {
	if it.Identical == nil {
		return ""
	}
	if it.Adds == 0 && it.Dels == 0 {
		return ""
	}
	add := statAddStyle.Render(fmt.Sprintf("+%d", it.Adds))
	del := statDelStyle.Render(fmt.Sprintf("-%d", it.Dels))
	return add + " " + del
}

func initMainScreen(m *Model) {
	m.diffCache = make(map[string][]diff.Hunk)

	type stat struct{ adds, dels int }
	stats := make(map[string]stat)

	visible := make([]scan.Entry, 0, len(m.scan.Entries))
	for _, e := range m.scan.Entries {
		if e.Status != scan.StatusBoth {
			visible = append(visible, e)
			continue
		}
		hunks, err := diff.Compute(
			joinUnder(m.scan.RootA, e.RelPath),
			joinUnder(m.scan.RootB, e.RelPath),
		)
		if err != nil {
			// Keep it visible so the user can see the error in the diff pane.
			visible = append(visible, e)
			continue
		}
		if hunks == nil {
			continue // identical — hide
		}
		m.diffCache[e.RelPath] = hunks
		a, d := countChanges(hunks)
		stats[e.RelPath] = stat{a, d}
		m.totalAdds += a
		m.totalDels += d
		visible = append(visible, e)
	}

	items := make([]list.Item, 0, len(visible))
	for _, e := range visible {
		it := listItem{Entry: e}
		if e.Status == scan.StatusBoth {
			f := false
			it.Identical = &f
			s := stats[e.RelPath]
			it.Adds = s.adds
			it.Dels = s.dels
		}
		items = append(items, it)
	}
	m.allItems = items
	l := list.New(filterItems(items, m.statusFilter), itemDelegate{}, 0, 0)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowTitle(false)
	l.SetFilteringEnabled(true)
	l.Styles.NoItems = lipgloss.NewStyle().Foreground(colFgMuted).Padding(1, 2)
	m.list = l

	vp := viewport.New(0, 0)
	m.viewport = vp

	if m.renderCache == nil {
		m.renderCache = make(map[renderCacheKey]renderResult)
	}
	if m.spinner.ID() == 0 {
		m.spinner = newSpinner()
	}
	m.focused = paneList
	m.diffMode = modeUnified
	resizeMain(m, m.width, m.height)
}

// initMainScreen does NOT itself trigger a render; callers should chain with
// initialRenderCmd to fetch the first diff.
func initialRenderCmd(m *Model) tea.Cmd {
	return refreshDiff(m)
}

// resizeMain accounts for borders (2 cols + 2 rows per bordered panel) and
// the banner + status bar.
func resizeMain(m *Model, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	bannerH := 3 // 1 content + 2 border
	statusH := 1
	avail := h - bannerH - statusH
	if avail < 4 {
		avail = 4
	}
	listOuterH := avail*4/10
	if listOuterH < 4 {
		listOuterH = 4
	}
	diffOuterH := avail - listOuterH
	if diffOuterH < 4 {
		diffOuterH = 4
	}
	innerW := w - 2
	if innerW < 10 {
		innerW = 10
	}
	m.list.SetSize(innerW, listOuterH-2)
	m.viewport.Width = innerW
	m.viewport.Height = diffOuterH - 2
}

func (m Model) updateMain(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if m.renderSpinning {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			// Refresh placeholder with the new spinner frame.
			if sel, ok := m.list.SelectedItem().(listItem); ok && m.pendingRender != nil {
				m.viewport.SetContent(renderLoadingPlaceholder(m.spinner.View(), sel.Entry.RelPath))
			}
			return m, cmd
		}
	case renderCompletedMsg:
		// Always cache, even if the user navigated away.
		if m.renderCache == nil {
			m.renderCache = make(map[renderCacheKey]renderResult)
		}
		m.renderCache[msg.key] = msg.result
		// Apply only if it matches the still-pending key.
		if m.pendingRender != nil && *m.pendingRender == msg.key {
			m.viewport.SetContent(msg.result.body)
			m.hunkLines = msg.result.hunks
			m.viewport.GotoTop()
			m.pendingRender = nil
			m.renderSpinning = false
		}
		return m, nil
	}
	if mm, ok := msg.(tea.MouseMsg); ok {
		return m.handleMouse(mm)
	}
	if km, ok := msg.(tea.KeyMsg); ok {
		// Confirmation prompt absorbs everything until resolved.
		if m.pending != nil {
			switch km.String() {
			case "y", "Y":
				label := m.pending.label
				rel := m.pending.relPath
				cmd, err := applyPending(&m)
				if err != nil {
					m.statusMsg = "✘ " + err.Error()
				} else {
					m.statusMsg = "✔ wrote " + label + " — " + rel
				}
				m.pending = nil
				return m, cmd
			default:
				m.statusMsg = "cancelled"
				m.pending = nil
				return m, nil
			}
		}
		// Help screen absorbs all keys until dismissed.
		if m.showHelp {
			m.showHelp = false
			return m, nil
		}
		// Don't intercept keys while filtering — bubbles/list owns input then.
		if !m.list.SettingFilter() {
			switch km.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "?":
				m.showHelp = true
				return m, nil
			case "t":
				if m.diffMode == modeUnified {
					m.diffMode = modeSideBySide
				} else {
					m.diffMode = modeUnified
				}
				return m, refreshDiff(&m)
			case "enter":
				if m.focused == paneList {
					m.focused = paneDiff
					return m, nil
				}
			case "esc":
				if m.focused == paneDiff {
					m.focused = paneList
					return m, nil
				}
			case "a":
				if p := requestApply(&m, "a"); p != nil {
					m.pending = p
					m.statusMsg = ""
				}
				return m, nil
			case "b":
				if p := requestApply(&m, "b"); p != nil {
					m.pending = p
					m.statusMsg = ""
				}
				return m, nil
			case "n":
				if m.focused == paneDiff {
					jumpToHunk(&m, +1)
					return m, nil
				}
			case "N":
				if m.focused == paneDiff {
					jumpToHunk(&m, -1)
					return m, nil
				}
			case "e":
				if cmd := openInEditor(&m, "a"); cmd != nil {
					return m, cmd
				}
				return m, nil
			case "E":
				if cmd := openInEditor(&m, "b"); cmd != nil {
					return m, cmd
				}
				return m, nil
			case "f":
				return m, cycleStatusFilter(&m)
			case "c":
				return m, cycleContext(&m)
			case "w":
				m.ignoreWs = !m.ignoreWs
				if m.ignoreWs {
					m.statusMsg = "ignoring whitespace"
				} else {
					m.statusMsg = "whitespace honored"
				}
				return m, refreshDiff(&m)
			}
		}
	}
	if ec, ok := msg.(editorClosedMsg); ok {
		return m, handleEditorClosed(&m, ec)
	}
	var cmds []tea.Cmd
	if m.focused == paneList {
		var cmd tea.Cmd
		prev := m.list.Index()
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
		if m.list.Index() != prev {
			cmds = append(cmds, refreshDiff(&m))
		}
	} else {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

// handleMouse routes mouse events. Wheel scrolls go to whichever pane is
// under the cursor; left clicks set focus to the clicked pane and forward to
// the list (so it selects the clicked row).
func (m Model) handleMouse(mm tea.MouseMsg) (Model, tea.Cmd) {
	bannerH := 3
	statusH := 1
	avail := m.height - bannerH - statusH
	if avail < 4 {
		avail = 4
	}
	listOuterH := avail * 4 / 10
	if listOuterH < 4 {
		listOuterH = 4
	}
	listTop := bannerH
	listBot := bannerH + listOuterH
	inList := mm.Y >= listTop && mm.Y < listBot

	switch mm.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		if inList {
			var cmds []tea.Cmd
			var cmd tea.Cmd
			prev := m.list.Index()
			m.list, cmd = m.list.Update(mm)
			cmds = append(cmds, cmd)
			if m.list.Index() != prev {
				cmds = append(cmds, refreshDiff(&m))
			}
			return m, tea.Batch(cmds...)
		}
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(mm)
		return m, cmd
	case tea.MouseButtonLeft:
		if mm.Action == tea.MouseActionPress {
			if inList {
				m.focused = paneList
			} else {
				m.focused = paneDiff
			}
		}
		if inList {
			var cmds []tea.Cmd
			var cmd tea.Cmd
			prev := m.list.Index()
			m.list, cmd = m.list.Update(mm)
			cmds = append(cmds, cmd)
			if m.list.Index() != prev {
				cmds = append(cmds, refreshDiff(&m))
			}
			return m, tea.Batch(cmds...)
		}
	}
	return m, nil
}

func refreshDiff(m *Model) tea.Cmd {
	sel, ok := m.list.SelectedItem().(listItem)
	if !ok {
		m.viewport.SetContent("")
		m.hunkLines = nil
		m.pendingRender = nil
		m.renderSpinning = false
		return nil
	}

	in := renderInputs{
		rootA:   m.scan.RootA,
		rootB:   m.scan.RootB,
		relPath: sel.Entry.RelPath,
		status:  sel.Entry.Status,
		hunks:   m.diffCache[sel.Entry.RelPath],
		width:   m.viewport.Width,
		mode:    m.diffMode,
		ctx:     m.contextLines,
		ws:      m.ignoreWs,
	}
	key := in.key()

	if cached, ok := m.renderCache[key]; ok {
		m.viewport.SetContent(cached.body)
		m.hunkLines = cached.hunks
		m.viewport.GotoTop()
		m.pendingRender = nil
		m.renderSpinning = false
		return nil
	}

	// Cache miss — show a placeholder and kick off async render.
	m.viewport.SetContent(renderLoadingPlaceholder(m.spinner.View(), sel.Entry.RelPath))
	m.viewport.GotoTop()
	m.pendingRender = &key
	m.renderSpinning = true
	return tea.Batch(m.spinner.Tick, runRenderCmd(in))
}

func (m Model) viewMain() string {
	if m.showHelp {
		return renderHelp(m.width, m.height)
	}
	banner := m.renderBanner()

	var listPanel, diffPanel string
	if m.focused == paneList {
		listPanel = listBorderFocused.Render(m.list.View())
		diffPanel = diffBorderStyle.Render(m.viewport.View())
	} else {
		listPanel = listBorderStyle.Render(m.list.View())
		diffPanel = diffBorderFocused.Render(m.viewport.View())
	}

	status := m.renderStatus()
	return lipgloss.JoinVertical(lipgloss.Left, banner, listPanel, diffPanel, status)
}

func (m Model) renderBanner() string {
	count := bannerCount.Render(fmt.Sprintf("%d files", len(m.scan.Entries)))
	a := bannerLabel.Render("A ") + bannerPath.Render(shortenPath(m.scan.RootA, 30))
	b := bannerLabel.Render("B ") + bannerPath.Render(shortenPath(m.scan.RootB, 30))
	title := brandTitle()

	parts := []string{title, "  ", a, "   ", b, "   ", count}
	if m.totalAdds > 0 || m.totalDels > 0 {
		stats := statAddStyle.Render(fmt.Sprintf("+%d", m.totalAdds)) + " " +
			statDelStyle.Render(fmt.Sprintf("-%d", m.totalDels))
		parts = append(parts, "   ", stats)
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	innerW := m.width - 2
	if innerW < 10 {
		innerW = 10
	}
	return bannerStyle.Width(innerW).Render(row)
}

func shortenPath(p string, maxW int) string {
	if lipgloss.Width(p) <= maxW {
		return p
	}
	if maxW <= 1 {
		return p[:maxW]
	}
	return "…" + p[len(p)-(maxW-1):]
}

func (m Model) renderStatus() string {
	if m.pending != nil {
		prompt := fmt.Sprintf("overwrite %s with %s's version of %s?",
			labelTarget(m.pending.label), labelSource(m.pending.label), m.pending.relPath)
		body := statusModeSection.Render("CONFIRM") + " " +
			lipgloss.NewStyle().Foreground(colAccent3).Bold(true).Render(prompt) +
			statusDivider.String() +
			statusKeySection.Render("y") + " yes · any other key cancels"
		return statusBarStyle.Render(body)
	}

	focus := "▸ LIST"
	if m.focused == paneDiff {
		focus = "▸ DIFF"
	}

	left := []string{statusFocusSection.Render(focus)}

	if m.focused == paneDiff && m.viewport.Height > 0 {
		pct := int(m.viewport.ScrollPercent() * 100)
		left = append(left, statusInfoSection.Render(fmt.Sprintf("%d%%", pct)))
	}
	if m.statusMsg != "" {
		left = append(left, statusInfoSection.Render(m.statusMsg))
	}

	navGroup := strings.Join([]string{
		statusKeySection.Render("↑↓"),
		statusKeySection.Render("↵") + statusKeyIcon.Render(" diff"),
		statusKeySection.Render("esc") + statusKeyIcon.Render(" list"),
	}, statusDivider.String())

	toggleGroup := strings.Join([]string{
		keyWithChip("t", diffModeBadge(m.diffMode), statusBadgeMode),
		keyWithChip("f", statusFilterBadge(m.statusFilter),
			ifElse(m.statusFilter != filterAll, statusBadgeFilter, statusBadgeIdle)),
		keyWithChip("c", contextBadge(m.contextLines),
			ifElse(m.contextLines > 0, statusBadgeContext, statusBadgeIdle)),
		keyWithChip("w", wsBadge(m.ignoreWs),
			ifElse(m.ignoreWs, statusBadgeWsOn, statusBadgeIdle)),
	}, statusDivider.String())

	actionGroup := strings.Join([]string{
		statusKeySection.Render("a/b") + statusKeyIcon.Render(" ⇄"),
		statusKeySection.Render("e/E") + statusKeyIcon.Render(" ✎"),
		statusKeySection.Render("n/N") + statusKeyIcon.Render(" ↧"),
	}, statusDivider.String())

	metaGroup := strings.Join([]string{
		statusKeySection.Render("?"),
		statusKeySection.Render("q"),
	}, statusDivider.String())

	body := strings.Join(left, " ") +
		statusGroupDivider.String() + navGroup +
		statusGroupDivider.String() + toggleGroup +
		statusGroupDivider.String() + actionGroup +
		statusGroupDivider.String() + metaGroup
	return statusBarStyle.Render(body)
}

// keyWithChip renders a key glyph followed by a styled value chip.
func keyWithChip(key, value string, chip lipgloss.Style) string {
	return statusKeySection.Render(key) + " " + chip.Render(value)
}

func ifElse[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}

func diffModeBadge(m diffMode) string {
	if m == modeSideBySide {
		return "side"
	}
	return "uni"
}

func statusFilterBadge(m statusFilterMode) string {
	switch m {
	case filterChanged:
		return "diff"
	case filterOnlyA:
		return "A"
	case filterOnlyB:
		return "B"
	default:
		return "all"
	}
}

func contextBadge(n int) string {
	return fmt.Sprintf("%d", n)
}

func wsBadge(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func labelSource(label string) string {
	if label == "B → A" {
		return "B"
	}
	return "A"
}

func labelTarget(label string) string {
	if label == "B → A" {
		return "A"
	}
	return "B"
}
