# filesdiff — TUI directory comparison tool

**Status:** Draft
**Date:** 2026-05-01

## Purpose

A terminal-UI program written in Go that compares two directory trees, finds files with matching relative paths, and shows line-level diffs between them. Built with Bubble Tea, Lipgloss, and Bubbles.

## User flow

1. User runs `filesdiff [dirA] [dirB]`.
2. If either path is missing, the TUI opens to a picker screen with two text inputs.
3. After both paths are valid, the TUI scans both trees and opens the main screen.
4. The user navigates a list of files (matched, only-in-A, only-in-B), selects one, and sees a diff in the lower pane.
5. User can toggle between unified and side-by-side diff views, filter the list, and quit.

## Scope

### In scope

- Recursive scan of two directory trees, matching files by **relative path** under each root.
- Filter scanned files by a hard-coded **text-extension allowlist**, extendable via config file.
- Skip a hard-coded **ignore list** of dotfiles and noise directories (`.git`, `node_modules`, `target`, `dist`, `build`, `.venv`, `__pycache__`, `.DS_Store`), extendable via config file.
- Line-level diff computation with the **Myers algorithm** via `github.com/sergi/go-diff`.
- TUI with a single-list layout, status icons per file, and a diff viewport with unified/side-by-side toggle.
- Lazy diff computation on selection, cached in the model.
- Config file at `~/.config/filesdiff/config.toml` for extending allowlist and ignore list.

### Out of scope

- Binary file diffing (skipped silently per the allowlist).
- Three-way merge / merge resolution.
- In-place editing of files.
- Following symlinks across the root boundary (symlinks are read as files; not traversed).
- Watching for filesystem changes after the initial scan.
- Cross-platform path normalization beyond what `filepath` already provides.

## Architecture

A single Go binary with the following package layout:

```
cmd/filesdiff/main.go        entry point: parse args, load config, run TUI
internal/config/             load + merge defaults with TOML config file
internal/scan/               walk both trees, classify into bothDirs/onlyA/onlyB
internal/diff/               compute line-level diff between two file paths
internal/tui/                Bubble Tea model, update, view; picker + main screens
```

### Dependencies

- `github.com/charmbracelet/bubbletea` — Elm-architecture TUI runtime.
- `github.com/charmbracelet/lipgloss` — styling.
- `github.com/charmbracelet/bubbles` — list, viewport, textinput components.
- `github.com/sergi/go-diff/diffmatchpatch` — diff algorithm.
- `github.com/BurntSushi/toml` — config file parsing.

### Data model

```go
// internal/scan
type FileStatus int
const (
    StatusBoth FileStatus = iota  // exists in both A and B
    StatusOnlyA
    StatusOnlyB
)

type Entry struct {
    RelPath string       // path relative to its root
    Status  FileStatus
}

type ScanResult struct {
    RootA    string
    RootB    string
    Entries  []Entry     // sorted by RelPath
    Warnings []string    // non-fatal issues (unreadable files, etc.)
}
```

```go
// internal/diff
type DiffKind int
const (
    DiffEqual DiffKind = iota
    DiffInsert
    DiffDelete
)

type Hunk struct {
    Kind DiffKind
    Text string  // single line, no trailing newline
}

// Compute returns nil hunks if files are byte-identical.
func Compute(pathA, pathB string) ([]Hunk, error)
```

```go
// internal/tui
type screen int
const (
    screenPicker screen = iota
    screenMain
)

type Model struct {
    screen      screen
    inputA      textinput.Model
    inputB      textinput.Model
    list        list.Model        // bubbles list of Entry
    viewport    viewport.Model    // diff display
    scan        *scan.ScanResult
    diffCache   map[string][]diff.Hunk  // keyed by RelPath
    diffMode    diffMode          // unified or sideBySide
    focused     pane              // list or diff
    statusMsg   string
    err         error
}
```

### Data flow

```
CLI args ──┐
           ├──> config.Load() ──> scan.Walk(rootA, rootB, cfg) ──> ScanResult
TOML cfg ──┘                                                          │
                                                                      ▼
                                                            tui.NewModel(scan)
                                                                      │
                                                       on enter ──────┤
                                                                      ▼
                                                       diff.Compute(a, b) → cache → viewport
```

The scan runs once at startup (synchronously, before the TUI starts) so the user sees a populated list immediately. Diffs are computed on demand and cached per `RelPath` for the lifetime of the program.

## Components

### `internal/config`

Loads `~/.config/filesdiff/config.toml`. Schema:

```toml
text_extensions = [".foo", ".bar"]   # appended to baked-in defaults
ignore_paths    = ["custom_dir"]     # appended to baked-in defaults
```

Behavior:

- If the config file is absent, use defaults only (no error).
- If the config file is malformed, exit before launching the TUI with a clear error pointing at the file.
- Defaults are constants in the package; user values are merged in (union, deduplicated).

Default text extensions: `.go .py .js .ts .jsx .tsx .java .c .cpp .h .hpp .rs .rb .php .sh .bash .zsh .lua .swift .kt .scala .clj .ex .exs .erl .hs .ml .pl .sql .vim .el .txt .md .markdown .rst .json .yaml .yml .toml .xml .html .htm .css .scss .sass .less .ini .cfg .conf .env .properties .gitignore .gitattributes .dockerignore .editorconfig`

Default extensionless filenames (matched by basename): `Makefile Dockerfile Rakefile Gemfile Procfile`

Default ignore paths (matched as path component anywhere in the relative path): `.git node_modules target dist build .venv venv __pycache__ .DS_Store .idea .vscode`

### `internal/scan`

```go
func Walk(rootA, rootB string, cfg *config.Config) (*ScanResult, error)
```

Algorithm:

1. Walk `rootA` with `filepath.WalkDir`, collecting relative paths that pass the filter (extension allowlist + ignore list + not a directory + not a symlink to a directory).
2. Walk `rootB` the same way.
3. Build the union of relative paths, classify each as `StatusBoth` / `StatusOnlyA` / `StatusOnlyB`, sort lexicographically, return.

Filter rules:

- **Ignore-list match**: any path component in `cfg.IgnorePaths` skips the entry (and prunes the directory if it's a dir).
- **Allowlist match**: file is included only if its extension OR basename appears in the allowlist. Files with no match are skipped.
- **Read errors during walk**: log to a slice in `ScanResult.Warnings`; do not abort.

### `internal/diff`

```go
func Compute(pathA, pathB string) ([]Hunk, error)
```

- Reads both files (small enough to fit in memory; no streaming for v1).
- Returns `nil, nil` if byte-identical (fast path: compare sizes, then bytes).
- Otherwise runs `diffmatchpatch.DiffMain` on a line-array representation (using `DiffLinesToChars` + `DiffCharsToLines` to get line-level granularity).
- Returns `[]Hunk` ready for the TUI to render.

### `internal/tui`

Two screens, one model.

**Picker screen** (`screen == screenPicker`):

- Shown only when CLI args are missing or invalid.
- Two `textinput.Model` fields stacked vertically with labels "Folder A" and "Folder B".
- `tab` cycles focus, `enter` submits.
- On submit: validate both paths exist and are directories; on success, run scan and switch to main screen. On failure, show error inline.

**Main screen** (`screen == screenMain`):

- Two-pane layout split horizontally: list on top (~40% height), diff viewport below (~60% height).
- Status bar at the bottom showing current file path, diff mode, and key hints.
- List items: `<icon> <relpath>` where icon is `=` (StatusBoth, identical), `≠` (StatusBoth, different), `<` (StatusOnlyA), `>` (StatusOnlyB). Determining `=` vs `≠` requires reading both files, so for v1 all StatusBoth entries render with a neutral `?` icon until first selection, after which the icon resolves to `=` or `≠` based on the cached diff result.
- Diff pane behavior depends on selected entry's status:
  - `StatusBoth` identical → "Files are identical."
  - `StatusBoth` different → rendered diff (unified or side-by-side per `diffMode`).
  - `StatusOnlyA` → file contents from A, prefixed with "Only in A:".
  - `StatusOnlyB` → file contents from B, prefixed with "Only in B:".

**Keybindings:**

| Key            | Action                                        |
| -------------- | --------------------------------------------- |
| `↑` / `k`      | List: previous item                           |
| `↓` / `j`      | List: next item                               |
| `enter`        | Focus diff pane                               |
| `esc`          | Focus list pane                               |
| `t`            | Toggle unified ↔ side-by-side                 |
| `/`            | Filter list (powered by `bubbles/list` filter) |
| `q` / `ctrl+c` | Quit                                          |

## Error handling

| Condition                                     | Behavior                                                           |
| --------------------------------------------- | ------------------------------------------------------------------ |
| Folder arg points to a non-existent path      | Exit before TUI with stderr message and non-zero status            |
| Folder arg points to a file, not a directory  | Exit before TUI with stderr message and non-zero status            |
| Config file malformed                         | Exit before TUI with stderr message naming the parse error         |
| Individual file unreadable during scan        | Skip, append to `ScanResult.Warnings`, show count in status bar    |
| Individual file unreadable during diff        | Show error in diff pane, do not crash; let user pick another file  |
| Empty match set (no files passed the filter)  | Main screen renders with "No matching files." in the list pane     |
| Both folders identical (no differences)       | List populates as normal; status bar can note "All files identical" |

## Testing

- **`internal/scan`**: table-driven tests over `testdata/` fixture trees. Cases: identical trees, only-in-A, only-in-B, mixed, ignore-list pruning, extension filtering, extensionless-filename matching, unreadable file handling.
- **`internal/diff`**: table-driven tests with string-pair inputs (write to temp files): identical, single-line change, insert-only, delete-only, large file with many small changes, empty file vs non-empty, byte-identical fast path.
- **`internal/config`**: table-driven tests: no file present, valid file, malformed file, defaults-only, defaults + user additions, deduplication.
- **`internal/tui`**: keep thin. Test `Update` transitions via direct message dispatch (e.g., synthesize a `tea.KeyMsg` and assert resulting model state). View rendering not unit-tested; verified manually.

## Build & run

- `go build -o filesdiff ./cmd/filesdiff`
- `./filesdiff ./dirA ./dirB`
- `./filesdiff` (opens picker)
- `./filesdiff ./dirA` (opens picker pre-filled with A)

## Open questions

None at design time. Any layout/keybinding tweaks can be addressed in implementation review.
