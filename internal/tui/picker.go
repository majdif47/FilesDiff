package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func newPickerInputs(initialA, initialB string) (textinput.Model, textinput.Model) {
	a := textinput.New()
	a.Placeholder = "/path/to/folder/A"
	a.SetValue(initialA)
	a.Focus()
	a.CharLimit = 0
	a.Width = 60
	configureSuggestions(&a)
	a.SetSuggestions(pathSuggestions(initialA))

	b := textinput.New()
	b.Placeholder = "/path/to/folder/B"
	b.SetValue(initialB)
	b.CharLimit = 0
	b.Width = 60
	configureSuggestions(&b)
	b.SetSuggestions(pathSuggestions(initialB))
	return a, b
}

// configureSuggestions enables suggestion display and rebinds the accept key
// from the default `tab` (which we use for field switching) to right-arrow
// and ctrl+f.
func configureSuggestions(ti *textinput.Model) {
	ti.ShowSuggestions = true
	ti.KeyMap.AcceptSuggestion = key.NewBinding(key.WithKeys("right", "ctrl+f"))
	ti.KeyMap.NextSuggestion = key.NewBinding(key.WithKeys("ctrl+n", "down"))
	ti.KeyMap.PrevSuggestion = key.NewBinding(key.WithKeys("ctrl+p", "up"))
}

func (m Model) updatePicker(msg tea.Msg) (Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "tab":
			m.inputActive = 1 - m.inputActive
			if m.inputActive == 0 {
				m.inputA.Focus()
				m.inputB.Blur()
			} else {
				m.inputA.Blur()
				m.inputB.Focus()
			}
			return m, nil
		case "enter":
			pathA := expandTilde(strings.TrimSpace(m.inputA.Value()))
			pathB := expandTilde(strings.TrimSpace(m.inputB.Value()))
			if err := validateDir(pathA); err != nil {
				m.pickerErr = "Folder A: " + err.Error()
				return m, nil
			}
			if err := validateDir(pathB); err != nil {
				m.pickerErr = "Folder B: " + err.Error()
				return m, nil
			}
			m.loadingA = pathA
			m.loadingB = pathB
			m.spinner = newSpinner()
			m.screen = screenLoading
			return m, tea.Batch(m.spinner.Tick, runScanCmd(m.cfg, pathA, pathB))
		case "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	if m.inputActive == 0 {
		m.inputA, cmd = m.inputA.Update(msg)
		m.inputA.SetSuggestions(pathSuggestions(m.inputA.Value()))
	} else {
		m.inputB, cmd = m.inputB.Update(msg)
		m.inputB.SetSuggestions(pathSuggestions(m.inputB.Value()))
	}
	return m, cmd
}

// pathSuggestions returns directory paths that match the current input,
// preserving the user's prefix style (tilde, relative, absolute). Always
// suggests directories only — files are excluded.
func pathSuggestions(input string) []string {
	if input == "" {
		return nil
	}

	var realParent, displayPrefix, matchPrefix string

	if strings.HasSuffix(input, "/") {
		realParent = expandTilde(input)
		displayPrefix = input
		matchPrefix = ""
	} else {
		idx := strings.LastIndex(input, "/")
		if idx == -1 {
			realParent = "."
			displayPrefix = ""
			matchPrefix = input
		} else {
			displayPrefix = input[:idx+1]
			realParent = expandTilde(displayPrefix)
			matchPrefix = input[idx+1:]
		}
	}

	entries, err := os.ReadDir(realParent)
	if err != nil {
		return nil
	}

	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		// Hide dotfiles unless the user explicitly typed a leading dot.
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(matchPrefix, ".") {
			continue
		}
		if matchPrefix != "" && !strings.HasPrefix(name, matchPrefix) {
			continue
		}
		out = append(out, displayPrefix+name+"/")
	}
	sort.Strings(out)
	return out
}

func expandTilde(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

func validateDir(p string) error {
	if p == "" {
		return fmt.Errorf("path is empty")
	}
	info, err := os.Stat(p)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory")
	}
	return nil
}

func (m Model) viewPicker() string {
	var b strings.Builder
	b.WriteString(brandTitle())
	b.WriteString("\n")
	b.WriteString(pickerHint.Render("  pick two folders to compare"))
	b.WriteString("\n\n")
	b.WriteString(pickerLabel.Render("Folder A"))
	b.WriteString("\n")
	b.WriteString(m.inputA.View())
	b.WriteString("\n\n")
	b.WriteString(pickerLabel.Render("Folder B"))
	b.WriteString("\n")
	b.WriteString(m.inputB.View())
	b.WriteString("\n")
	if m.pickerErr != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render("✘ " + m.pickerErr))
		b.WriteString("\n")
	}
	body := b.String()
	hint := pickerHint.Render("→/ctrl+f accept suggestion · tab switch field · enter submit · esc/ctrl+c quit")
	panel := pickerPanel.Width(64).Render(body)
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			lipgloss.JoinVertical(lipgloss.Left, panel, "", hint))
	}
	return lipgloss.JoinVertical(lipgloss.Left, panel, "", hint)
}

