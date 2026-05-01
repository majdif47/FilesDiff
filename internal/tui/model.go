package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"

	"github.com/majdif47/filesdiff/internal/config"
	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

var _ = scan.StatusBoth // keep scan import even if its only use is via constants below

type screen int

const (
	screenPicker screen = iota
	screenLoading
	screenMain
)

type pane int

const (
	paneList pane = iota
	paneDiff
)

type diffMode int

const (
	modeUnified diffMode = iota
	modeSideBySide
)

type listItem struct {
	Entry     scan.Entry
	Identical *bool
	Adds      int
	Dels      int
}

func (i listItem) FilterValue() string { return i.Entry.RelPath }

type Model struct {
	cfg  *config.Config
	scan *scan.ScanResult

	screen   screen
	focused  pane
	diffMode diffMode

	inputA      textinput.Model
	inputB      textinput.Model
	inputActive int
	pickerErr   string

	list      list.Model
	viewport  viewport.Model
	diffCache map[string][]diff.Hunk
	statusMsg string

	width, height int
	pendingInit   bool

	// Loading state
	spinner    spinner.Model
	loadingA   string
	loadingB   string
	loadingMsg string

	// Render cache for the diff pane. Keyed by (relPath + view options) so
	// re-toggling between modes/contexts re-uses prior renders. pendingRender
	// holds the key currently being rendered, used to discard stale results
	// when the user navigates away mid-render.
	renderCache    map[renderCacheKey]renderResult
	pendingRender  *renderCacheKey
	renderSpinning bool

	pending  *pendingAction
	showHelp bool

	// View toggles
	statusFilter statusFilterMode // f cycles
	contextLines int              // c cycles: 0, 3, -1 (∞)
	ignoreWs     bool             // w toggles

	// allItems is the master list (ignoring statusFilter). The bubbles list
	// shows a filtered subset. Mutations go through allItems → syncListFilter.
	allItems []list.Item

	// Aggregate stats across the comparison, computed at initMainScreen.
	totalAdds int
	totalDels int

	// hunkLines tracks the y-offsets in the rendered diff content where each
	// hunk (run of contiguous +/- lines) starts. Used by n/N navigation.
	hunkLines []int
}

type statusFilterMode int

const (
	filterAll statusFilterMode = iota
	filterChanged
	filterOnlyA
	filterOnlyB
)

type pendingAction struct {
	src, dst string
	relPath  string
	label    string // e.g., "A → B"
}
