package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

// renderCacheKey uniquely identifies a rendered diff view for a given file.
// View toggles (mode/context/ws) are part of the key so toggling redraws use
// previously-cached output instead of recomputing.
type renderCacheKey struct {
	relPath string
	mode    diffMode
	ctx     int
	ws      bool
}

type renderResult struct {
	body  string
	hunks []int
}

type renderCompletedMsg struct {
	key    renderCacheKey
	result renderResult
}

// renderInputs is a snapshot of everything needed to render a diff body in a
// goroutine without touching the live Model.
type renderInputs struct {
	rootA, rootB string
	relPath      string
	status       scan.FileStatus
	hunks        []diff.Hunk // nil for StatusOnlyA/B
	width        int
	mode         diffMode
	ctx          int
	ws           bool
}

func (i renderInputs) key() renderCacheKey {
	return renderCacheKey{relPath: i.relPath, mode: i.mode, ctx: i.ctx, ws: i.ws}
}

func runRenderCmd(in renderInputs) tea.Cmd {
	return func() tea.Msg {
		body, offsets := computeDiffBody(in)
		return renderCompletedMsg{
			key:    in.key(),
			result: renderResult{body: body, hunks: offsets},
		}
	}
}

// renderLoadingPlaceholder returns the body shown in the diff pane while a
// render is in progress.
func renderLoadingPlaceholder(spinView, relPath string) string {
	header := lipgloss.NewStyle().
		Foreground(colFgMuted).
		Render("rendering " + relPath)
	body := lipgloss.NewStyle().
		Foreground(colAccent3).
		Bold(true).
		Render(spinView + "  computing diff …")
	return lipgloss.JoinVertical(lipgloss.Left, "", "  "+header, "", "  "+body)
}
