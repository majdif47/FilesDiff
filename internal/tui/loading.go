package tui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/majdif47/filesdiff/internal/config"
	"github.com/majdif47/filesdiff/internal/scan"
)

type scanCompletedMsg struct {
	result *scan.ScanResult
	err    error
}

func newSpinner() spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color(gradientFrom))
	return s
}

func runScanCmd(cfg *config.Config, rootA, rootB string) tea.Cmd {
	return func() tea.Msg {
		res, err := scan.Walk(rootA, rootB, cfg)
		return scanCompletedMsg{result: res, err: err}
	}
}

func (m Model) updateLoading(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case scanCompletedMsg:
		if msg.err != nil {
			// Drop back to picker with the error.
			a, b := newPickerInputs(m.loadingA, m.loadingB)
			m.inputA = a
			m.inputB = b
			m.inputActive = 0
			m.pickerErr = "scan failed: " + msg.err.Error()
			m.screen = screenPicker
			return m, nil
		}
		m.scan = msg.result
		m.screen = screenMain
		if m.width > 0 && m.height > 0 {
			initMainScreen(&m)
			return m, initialRenderCmd(&m)
		}
		m.pendingInit = true
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) viewLoading() string {
	title := brandTitle()
	tagline := lipgloss.NewStyle().Foreground(colFgMuted).Render("scanning two trees")

	spin := m.spinner.View()
	loading := lipgloss.NewStyle().
		Foreground(colAccent3).
		Bold(true).
		Render("Scanning A and B …")

	pathStyle := lipgloss.NewStyle().Foreground(colFgMuted)
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(gradientTo)).Bold(true)
	pathRows := lipgloss.JoinVertical(lipgloss.Left,
		labelStyle.Render("A ")+pathStyle.Render(shortenPath(m.loadingA, 50)),
		labelStyle.Render("B ")+pathStyle.Render(shortenPath(m.loadingB, 50)),
	)

	body := lipgloss.JoinVertical(lipgloss.Center,
		title,
		tagline,
		"",
		spin+"  "+loading,
		"",
		pathRows,
	)

	hint := lipgloss.NewStyle().Foreground(colFgFaint).Render("press q or esc to cancel")

	stack := lipgloss.JoinVertical(lipgloss.Center, body, "", hint)

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, stack)
	}
	return stack
}
