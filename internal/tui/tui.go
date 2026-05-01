package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/majdif47/filesdiff/internal/config"
)

// New constructs a Model. If both rootA and rootB are non-empty, the program
// starts on the loading screen (which dispatches the scan as a tea.Cmd).
// Otherwise it starts on the picker screen.
func New(cfg *config.Config, rootA, rootB string) *Model {
	m := &Model{cfg: cfg}
	if rootA != "" && rootB != "" {
		m.loadingA = rootA
		m.loadingB = rootB
		m.spinner = newSpinner()
		m.screen = screenLoading
	} else {
		a, b := newPickerInputs(rootA, rootB)
		m.inputA = a
		m.inputB = b
		m.inputActive = 0
		m.screen = screenPicker
	}
	return m
}

func (m *Model) Init() tea.Cmd {
	if m.screen == screenLoading {
		return tea.Batch(m.spinner.Tick, runScanCmd(m.cfg, m.loadingA, m.loadingB))
	}
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if sz, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = sz.Width, sz.Height
		if m.pendingInit && m.scan != nil {
			initMainScreen(m)
			m.pendingInit = false
			return m, initialRenderCmd(m)
		}
		if m.screen == screenMain {
			resizeMain(m, m.width, m.height)
		}
		return m, nil
	}
	switch m.screen {
	case screenPicker:
		updated, cmd := m.updatePicker(msg)
		*m = updated
		return m, cmd
	case screenLoading:
		updated, cmd := m.updateLoading(msg)
		*m = updated
		return m, cmd
	case screenMain:
		updated, cmd := m.updateMain(msg)
		*m = updated
		return m, cmd
	}
	return m, nil
}

func (m *Model) View() string {
	switch m.screen {
	case screenPicker:
		return m.viewPicker()
	case screenLoading:
		return m.viewLoading()
	case screenMain:
		if m.list.Items() == nil {
			return "loading…"
		}
		return m.viewMain()
	}
	return ""
}
