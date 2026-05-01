package tui

import "github.com/charmbracelet/lipgloss"

// Palette
var (
	colBg        = lipgloss.Color("234")
	colBgPanel   = lipgloss.Color("235")
	colBgSel     = lipgloss.Color("237")
	colFg        = lipgloss.Color("252")
	colFgMuted   = lipgloss.Color("244")
	colFgFaint   = lipgloss.Color("240")
	colAccent    = lipgloss.Color("141") // purple
	colAccent2   = lipgloss.Color("86")  // cyan
	colAccent3   = lipgloss.Color("220") // yellow
	colInsertFg  = lipgloss.Color("120")
	colDeleteFg  = lipgloss.Color("210")
	colInsertBg  = lipgloss.Color("22")
	colDeleteBg  = lipgloss.Color("52")
	colInsertBar = lipgloss.Color("28")
	colDeleteBar = lipgloss.Color("88")
	colBorder    = lipgloss.Color("238")
	colBorderHi  = lipgloss.Color("141")
)

// Banner / header
var (
	bannerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colAccent).
			Padding(0, 2).
			Foreground(colFg)

	bannerTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colAccent)

	bannerLabel = lipgloss.NewStyle().
			Foreground(colAccent2).
			Bold(true)

	bannerPath = lipgloss.NewStyle().
			Foreground(colFg)

	bannerCount = lipgloss.NewStyle().
			Foreground(colAccent3).
			Bold(true)
)

// Panels (list + diff)
var (
	listBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder)

	listBorderFocused = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder()).
				BorderForeground(colBorderHi)

	diffBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder)

	diffBorderFocused = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder()).
				BorderForeground(colBorderHi)
)

// List items
var (
	selectedBarStyle = lipgloss.NewStyle().
				Foreground(colAccent).
				Bold(true)

	selectedRowStyle = lipgloss.NewStyle().
				Background(colBgSel).
				Foreground(colFg).
				Bold(true)

	rowStyle = lipgloss.NewStyle().
			Foreground(colFg)

	rowMutedStyle = lipgloss.NewStyle().
			Foreground(colFgMuted)

	iconEqualStyle = lipgloss.NewStyle().Foreground(colFgMuted)
	iconDiffStyle  = lipgloss.NewStyle().Foreground(colAccent3).Bold(true)
	iconOnlyAStyle = lipgloss.NewStyle().Foreground(colDeleteFg).Bold(true)
	iconOnlyBStyle = lipgloss.NewStyle().Foreground(colInsertFg).Bold(true)
	iconUnknownSty = lipgloss.NewStyle().Foreground(colFgFaint)

	statAddStyle = lipgloss.NewStyle().Foreground(colInsertFg)
	statDelStyle = lipgloss.NewStyle().Foreground(colDeleteFg)
)

// Diff lines
var (
	diffInsertLine = lipgloss.NewStyle().
			Background(colInsertBg).
			Foreground(colInsertFg)

	diffDeleteLine = lipgloss.NewStyle().
			Background(colDeleteBg).
			Foreground(colDeleteFg)

	diffInsertHi = lipgloss.NewStyle().
			Background(colInsertBar).
			Foreground(lipgloss.Color("231")).
			Bold(true)

	diffDeleteHi = lipgloss.NewStyle().
			Background(colDeleteBar).
			Foreground(lipgloss.Color("231")).
			Bold(true)

	diffSeparator = lipgloss.NewStyle().
			Foreground(colFgFaint)

	diffEqualLine = lipgloss.NewStyle().
			Foreground(colFg)

	diffGutter = lipgloss.NewStyle().
			Foreground(colFgFaint)

	diffGutterAdd = lipgloss.NewStyle().
			Background(colInsertBar).
			Foreground(colFg)

	diffGutterDel = lipgloss.NewStyle().
			Background(colDeleteBar).
			Foreground(colFg)

	diffMarker = lipgloss.NewStyle().Bold(true)

	diffOnlyHeader = lipgloss.NewStyle().
			Foreground(colAccent).
			Bold(true)

	diffPathA = lipgloss.NewStyle().
			Foreground(colDeleteFg).
			Bold(true)

	diffPathB = lipgloss.NewStyle().
			Foreground(colInsertFg).
			Bold(true)

	diffPathLabel = lipgloss.NewStyle().
			Foreground(colFgMuted)

	diffIdenticalNote = lipgloss.NewStyle().
				Foreground(colFgMuted).
				Italic(true)
)

// Status bar
var (
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colFg).
			Padding(0, 1)

	statusKeySection = lipgloss.NewStyle().
				Foreground(colAccent2)

	statusModeSection = lipgloss.NewStyle().
				Background(colAccent).
				Foreground(colBg).
				Padding(0, 1).
				Bold(true)

	statusFocusSection = lipgloss.NewStyle().
				Background(colAccent2).
				Foreground(colBg).
				Padding(0, 1).
				Bold(true)

	statusInfoSection = lipgloss.NewStyle().
				Foreground(colFgMuted)

	statusDivider = lipgloss.NewStyle().
			Foreground(colFgFaint).
			SetString(" · ")

	statusGroupDivider = lipgloss.NewStyle().
				Foreground(colFgFaint).
				SetString("  ┃  ")

	// statusBadgeIdle is the chip rendered next to a toggle key when the
	// toggle is at its default state (e.g. filter=all, ctx=0, ws=off).
	statusBadgeIdle = lipgloss.NewStyle().
			Background(colBgSel).
			Foreground(colFgMuted).
			Padding(0, 1).
			Bold(true)

	// statusBadgeMode is reserved for the diff mode (t key); always shown in
	// purple since "unified" vs "side-by-side" is a preference, not a default.
	statusBadgeMode = lipgloss.NewStyle().
			Background(colAccent).
			Foreground(colBg).
			Padding(0, 1).
			Bold(true)

	// statusBadgeFilter highlights an active status filter (cyan).
	statusBadgeFilter = lipgloss.NewStyle().
				Background(colAccent2).
				Foreground(colBg).
				Padding(0, 1).
				Bold(true)

	// statusBadgeContext highlights an active context-lines value (green).
	statusBadgeContext = lipgloss.NewStyle().
				Background(lipgloss.Color("78")).
				Foreground(colBg).
				Padding(0, 1).
				Bold(true)

	// statusBadgeWsOn highlights whitespace-ignore being on (yellow/orange).
	statusBadgeWsOn = lipgloss.NewStyle().
			Background(colAccent3).
			Foreground(colBg).
			Padding(0, 1).
			Bold(true)

	// statusKeyIcon renders the small glyph next to action keys.
	statusKeyIcon = lipgloss.NewStyle().
			Foreground(colFgMuted)
)

// Picker
var (
	pickerTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colAccent).
			Padding(0, 1)

	pickerLabel = lipgloss.NewStyle().
			Foreground(colAccent2).
			Bold(true)

	pickerHint = lipgloss.NewStyle().
			Foreground(colFgMuted)

	pickerPanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colAccent).
			Padding(1, 2)

	errorStyle = lipgloss.NewStyle().
			Foreground(colDeleteFg).
			Bold(true)
)

// Help overlay
var (
	helpPanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colAccent).
			Padding(1, 3).
			Foreground(colFg)

	helpTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colAccent).
			MarginBottom(1)

	helpKey = lipgloss.NewStyle().
		Foreground(colAccent2).
		Bold(true).
		Width(12)

	helpDesc = lipgloss.NewStyle().Foreground(colFg)

	helpGroup = lipgloss.NewStyle().
			Foreground(colAccent3).
			Bold(true).
			MarginTop(1)
)
