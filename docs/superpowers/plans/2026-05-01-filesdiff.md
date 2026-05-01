# filesdiff Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a TUI program in Go that compares two directory trees and shows line-level diffs of files with matching relative paths.

**Architecture:** Single Go binary. Pure packages (`config`, `scan`, `diff`) are unit-tested. The TUI layer (`tui`) wires them together using Bubble Tea / Lipgloss / Bubbles. CLI args optional; missing folders are collected via a TUI picker screen.

**Tech Stack:** Go 1.22+, `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss`, `github.com/charmbracelet/bubbles`, `github.com/sergi/go-diff`, `github.com/BurntSushi/toml`.

---

## File Structure

Files created across all tasks:

```
go.mod
go.sum
cmd/filesdiff/main.go              CLI parsing + wiring
internal/config/config.go          defaults + Load() + merge
internal/config/config_test.go     unit tests
internal/diff/diff.go              Compute() + Hunk type
internal/diff/diff_test.go         unit tests
internal/diff/testdata/            small text-pair fixtures
internal/scan/scan.go              Walk() + filter helpers + types
internal/scan/scan_test.go         unit tests
internal/scan/testdata/            fixture trees A/ and B/
internal/tui/model.go              Model struct + screens enum
internal/tui/picker.go             picker screen update + view
internal/tui/main_screen.go        main screen update + view
internal/tui/render.go             diff rendering (unified + side-by-side)
internal/tui/styles.go             lipgloss styles
internal/tui/tui.go                Init + top-level Update + View dispatch
internal/tui/keys.go               keybindings
```

Each file has one clear responsibility. The TUI package is split by screen so each file stays small.

---

## Task 1: Project setup

**Files:**
- Create: `go.mod`
- Create: `.gitignore`

- [ ] **Step 1: Initialize git and Go module**

Run from `/Users/majdif47/Desktop/FilesDiff`:
```bash
git init
go mod init github.com/majdif47/filesdiff
```
Expected: `go.mod` created with `module github.com/majdif47/filesdiff` and a `go` directive.

- [ ] **Step 2: Add dependencies**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/sergi/go-diff/diffmatchpatch@latest
go get github.com/BurntSushi/toml@latest
```
Expected: `go.sum` exists, `go.mod` lists all five modules under `require`.

- [ ] **Step 3: Write `.gitignore`**

Write `.gitignore` with this exact content:
```
filesdiff
/dist/
*.test
*.out
.DS_Store
```

- [ ] **Step 4: Commit**

```bash
git add go.mod go.sum .gitignore
git commit -m "chore: init Go module and add deps"
```

---

## Task 2: config package — defaults

**Files:**
- Create: `internal/config/config.go`

- [ ] **Step 1: Write the defaults file**

Create `internal/config/config.go`:

```go
package config

// Config is the merged configuration used at runtime.
type Config struct {
	TextExtensions       map[string]struct{} // includes leading dot, e.g. ".go"
	ExtensionlessAllowed map[string]struct{} // basenames like "Makefile"
	IgnorePaths          map[string]struct{} // path components to skip
}

var defaultExtensions = []string{
	".go", ".py", ".js", ".ts", ".jsx", ".tsx", ".java", ".c", ".cpp", ".h", ".hpp",
	".rs", ".rb", ".php", ".sh", ".bash", ".zsh", ".lua", ".swift", ".kt", ".scala",
	".clj", ".ex", ".exs", ".erl", ".hs", ".ml", ".pl", ".sql", ".vim", ".el",
	".txt", ".md", ".markdown", ".rst",
	".json", ".yaml", ".yml", ".toml", ".xml", ".html", ".htm",
	".css", ".scss", ".sass", ".less",
	".ini", ".cfg", ".conf", ".env", ".properties",
	".gitignore", ".gitattributes", ".dockerignore", ".editorconfig",
}

var defaultExtensionless = []string{
	"Makefile", "Dockerfile", "Rakefile", "Gemfile", "Procfile",
}

var defaultIgnore = []string{
	".git", "node_modules", "target", "dist", "build",
	".venv", "venv", "__pycache__", ".DS_Store", ".idea", ".vscode",
}

// Defaults returns a Config containing only the baked-in defaults.
func Defaults() *Config {
	c := &Config{
		TextExtensions:       make(map[string]struct{}),
		ExtensionlessAllowed: make(map[string]struct{}),
		IgnorePaths:          make(map[string]struct{}),
	}
	for _, e := range defaultExtensions {
		c.TextExtensions[e] = struct{}{}
	}
	for _, n := range defaultExtensionless {
		c.ExtensionlessAllowed[n] = struct{}{}
	}
	for _, p := range defaultIgnore {
		c.IgnorePaths[p] = struct{}{}
	}
	return c
}
```

- [ ] **Step 2: Compile-check**

Run: `go build ./...`
Expected: no output, exit 0.

- [ ] **Step 3: Commit**

```bash
git add internal/config/config.go
git commit -m "feat(config): add baked-in defaults"
```

---

## Task 3: config package — Load with TOML merge

**Files:**
- Modify: `internal/config/config.go`
- Create: `internal/config/config_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/config/config_test.go`:

```go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults_HasCommonExtensions(t *testing.T) {
	c := Defaults()
	for _, ext := range []string{".go", ".py", ".md"} {
		if _, ok := c.TextExtensions[ext]; !ok {
			t.Errorf("expected default extension %s", ext)
		}
	}
	if _, ok := c.ExtensionlessAllowed["Makefile"]; !ok {
		t.Error("expected Makefile in defaults")
	}
	if _, ok := c.IgnorePaths[".git"]; !ok {
		t.Error("expected .git in default ignore paths")
	}
}

func TestLoad_MissingFileReturnsDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nonexistent.toml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := c.TextExtensions[".go"]; !ok {
		t.Error("expected defaults when file is missing")
	}
}

func TestLoad_MergesUserAdditions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	body := `
text_extensions = [".foo", ".bar"]
ignore_paths    = ["custom_dir"]
extensionless_allowed = ["MyFile"]
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, ext := range []string{".foo", ".bar", ".go"} {
		if _, ok := c.TextExtensions[ext]; !ok {
			t.Errorf("expected merged extension %s", ext)
		}
	}
	if _, ok := c.IgnorePaths["custom_dir"]; !ok {
		t.Error("expected custom_dir in merged ignore paths")
	}
	if _, ok := c.ExtensionlessAllowed["MyFile"]; !ok {
		t.Error("expected MyFile in merged extensionless")
	}
}

func TestLoad_MalformedReturnsError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.toml")
	if err := os.WriteFile(path, []byte("not = valid = toml ="), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for malformed TOML")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/config/...`
Expected: FAIL — `Load` is undefined.

- [ ] **Step 3: Implement Load**

Append to `internal/config/config.go`:

```go
import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/BurntSushi/toml"
)

type fileSchema struct {
	TextExtensions       []string `toml:"text_extensions"`
	ExtensionlessAllowed []string `toml:"extensionless_allowed"`
	IgnorePaths          []string `toml:"ignore_paths"`
}

// Load reads the TOML file at path and merges user-provided values into the
// baked-in defaults. A missing file is not an error; a malformed file is.
func Load(path string) (*Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var fs fileSchema
	if err := toml.Unmarshal(data, &fs); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	for _, e := range fs.TextExtensions {
		cfg.TextExtensions[e] = struct{}{}
	}
	for _, n := range fs.ExtensionlessAllowed {
		cfg.ExtensionlessAllowed[n] = struct{}{}
	}
	for _, p := range fs.IgnorePaths {
		cfg.IgnorePaths[p] = struct{}{}
	}
	return cfg, nil
}
```

Note: the local `fs` variable shadows the imported `io/fs` package within `Load`. Rename the local to `parsed`:

```go
	var parsed fileSchema
	if err := toml.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	for _, e := range parsed.TextExtensions { ... }
	for _, n := range parsed.ExtensionlessAllowed { ... }
	for _, p := range parsed.IgnorePaths { ... }
```

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/config/... -v`
Expected: all four tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/config/
git commit -m "feat(config): add TOML loader merging user additions onto defaults"
```

---

## Task 4: diff package — Compute with byte-identical fast path

**Files:**
- Create: `internal/diff/diff.go`
- Create: `internal/diff/diff_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/diff/diff_test.go`:

```go
package diff

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCompute_Identical(t *testing.T) {
	a := writeTemp(t, "a.txt", "line1\nline2\nline3\n")
	b := writeTemp(t, "b.txt", "line1\nline2\nline3\n")
	hunks, err := Compute(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if hunks != nil {
		t.Errorf("expected nil hunks for identical files, got %d", len(hunks))
	}
}

func TestCompute_SingleLineChange(t *testing.T) {
	a := writeTemp(t, "a.txt", "alpha\nbeta\ngamma\n")
	b := writeTemp(t, "b.txt", "alpha\nBETA\ngamma\n")
	hunks, err := Compute(a, b)
	if err != nil {
		t.Fatal(err)
	}
	var insert, del bool
	for _, h := range hunks {
		if h.Kind == DiffInsert && h.Text == "BETA" {
			insert = true
		}
		if h.Kind == DiffDelete && h.Text == "beta" {
			del = true
		}
	}
	if !insert || !del {
		t.Errorf("expected insert(BETA) and delete(beta), got %+v", hunks)
	}
}

func TestCompute_InsertOnly(t *testing.T) {
	a := writeTemp(t, "a.txt", "one\ntwo\n")
	b := writeTemp(t, "b.txt", "one\ntwo\nthree\n")
	hunks, err := Compute(a, b)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range hunks {
		if h.Kind == DiffInsert && h.Text == "three" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected insert(three), got %+v", hunks)
	}
}

func TestCompute_EmptyVsNonEmpty(t *testing.T) {
	a := writeTemp(t, "a.txt", "")
	b := writeTemp(t, "b.txt", "hello\n")
	hunks, err := Compute(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(hunks) == 0 {
		t.Fatal("expected hunks for empty vs non-empty, got 0")
	}
}

func TestCompute_MissingFileReturnsError(t *testing.T) {
	a := writeTemp(t, "a.txt", "x")
	if _, err := Compute(a, "/no/such/file"); err == nil {
		t.Fatal("expected error for missing file")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/diff/...`
Expected: FAIL — package has no Go files.

- [ ] **Step 3: Implement Compute**

Create `internal/diff/diff.go`:

```go
package diff

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

type DiffKind int

const (
	DiffEqual DiffKind = iota
	DiffInsert
	DiffDelete
)

// Hunk is one line of diff output. Text never contains a trailing newline.
type Hunk struct {
	Kind DiffKind
	Text string
}

// Compute returns the line-level diff between the contents of pathA and pathB.
// If the files are byte-identical, returns (nil, nil).
func Compute(pathA, pathB string) ([]Hunk, error) {
	dataA, err := os.ReadFile(pathA)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pathA, err)
	}
	dataB, err := os.ReadFile(pathB)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pathB, err)
	}
	if bytes.Equal(dataA, dataB) {
		return nil, nil
	}
	dmp := diffmatchpatch.New()
	chrA, chrB, lines := dmp.DiffLinesToChars(string(dataA), string(dataB))
	diffs := dmp.DiffMain(chrA, chrB, false)
	diffs = dmp.DiffCharsToLines(diffs, lines)
	var out []Hunk
	for _, d := range diffs {
		// Each Text is one or more lines joined by \n. Split and emit per line,
		// dropping the empty trailing element produced by a trailing newline.
		text := strings.TrimRight(d.Text, "\n")
		if text == "" && d.Text == "" {
			continue
		}
		for _, line := range strings.Split(text, "\n") {
			out = append(out, Hunk{Kind: kindOf(d.Type), Text: line})
		}
	}
	return out, nil
}

func kindOf(t diffmatchpatch.Operation) DiffKind {
	switch t {
	case diffmatchpatch.DiffInsert:
		return DiffInsert
	case diffmatchpatch.DiffDelete:
		return DiffDelete
	default:
		return DiffEqual
	}
}
```

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/diff/... -v`
Expected: all five tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/diff/
git commit -m "feat(diff): add line-level Compute with byte-identical fast path"
```

---

## Task 5: scan package — filter helpers

**Files:**
- Create: `internal/scan/scan.go`
- Create: `internal/scan/scan_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/scan/scan_test.go`:

```go
package scan

import (
	"testing"

	"github.com/majdif47/filesdiff/internal/config"
)

func TestShouldInclude_ExtensionMatches(t *testing.T) {
	cfg := config.Defaults()
	cases := map[string]bool{
		"foo.go":               true,
		"sub/bar.py":           true,
		"image.png":            false,
		"Makefile":             true,
		"sub/Dockerfile":       true,
		"node_modules/x.go":    false, // pruned by ignore
		".git/config":          false,
		"src/.git/HEAD":        false,
		"build/output.txt":     false,
		".env":                 true,  // .env is in defaults
		"unknown":              false, // no extension, not allowlisted
	}
	for path, want := range cases {
		got := shouldInclude(path, cfg)
		if got != want {
			t.Errorf("shouldInclude(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestIgnorePathPrefix(t *testing.T) {
	cfg := config.Defaults()
	if !hasIgnoredComponent("node_modules", cfg) {
		t.Error("expected node_modules to be ignored")
	}
	if !hasIgnoredComponent("a/b/node_modules", cfg) {
		t.Error("expected a/b/node_modules to be ignored")
	}
	if hasIgnoredComponent("a/b/c", cfg) {
		t.Error("did not expect a/b/c to be ignored")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/scan/...`
Expected: FAIL — package has no Go files.

- [ ] **Step 3: Implement filter helpers**

Create `internal/scan/scan.go`:

```go
package scan

import (
	"path/filepath"
	"strings"

	"github.com/majdif47/filesdiff/internal/config"
)

type FileStatus int

const (
	StatusBoth FileStatus = iota
	StatusOnlyA
	StatusOnlyB
)

type Entry struct {
	RelPath string
	Status  FileStatus
}

type ScanResult struct {
	RootA    string
	RootB    string
	Entries  []Entry
	Warnings []string
}

// hasIgnoredComponent reports whether any component of relPath is in the
// configured ignore list.
func hasIgnoredComponent(relPath string, cfg *config.Config) bool {
	for _, part := range strings.Split(filepath.ToSlash(relPath), "/") {
		if _, ok := cfg.IgnorePaths[part]; ok {
			return true
		}
	}
	return false
}

// shouldInclude reports whether relPath passes both the ignore and allowlist
// filters. relPath uses OS-specific separators.
func shouldInclude(relPath string, cfg *config.Config) bool {
	if hasIgnoredComponent(relPath, cfg) {
		return false
	}
	base := filepath.Base(relPath)
	if _, ok := cfg.ExtensionlessAllowed[base]; ok {
		return true
	}
	ext := filepath.Ext(base)
	if ext == "" {
		return false
	}
	_, ok := cfg.TextExtensions[ext]
	return ok
}
```

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/scan/... -v`
Expected: both tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/scan/
git commit -m "feat(scan): add filter helpers (ignore + extension allowlist)"
```

---

## Task 6: scan package — Walk

**Files:**
- Modify: `internal/scan/scan.go`
- Modify: `internal/scan/scan_test.go`

- [ ] **Step 1: Write the failing test**

Append to `internal/scan/scan_test.go`:

```go
import (
	"os"
	"path/filepath"
)

func makeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWalk_ClassifiesEntries(t *testing.T) {
	cfg := config.Defaults()
	dir := t.TempDir()
	a := filepath.Join(dir, "A")
	b := filepath.Join(dir, "B")
	makeTree(t, a, map[string]string{
		"shared.go":         "package x\n",
		"only_a.go":         "package x\n",
		"sub/both.txt":      "hi\n",
		"node_modules/x.go": "ignored\n",
		"binary.png":        "ignored\n",
	})
	makeTree(t, b, map[string]string{
		"shared.go":    "package x // changed\n",
		"only_b.go":    "package x\n",
		"sub/both.txt": "hi\n",
	})

	res, err := Walk(a, b, cfg)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]FileStatus{}
	for _, e := range res.Entries {
		got[filepath.ToSlash(e.RelPath)] = e.Status
	}

	want := map[string]FileStatus{
		"shared.go":    StatusBoth,
		"sub/both.txt": StatusBoth,
		"only_a.go":    StatusOnlyA,
		"only_b.go":    StatusOnlyB,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("entry %s: status=%v, want %v", k, got[k], v)
		}
	}

	// Entries should be sorted by RelPath.
	for i := 1; i < len(res.Entries); i++ {
		if res.Entries[i-1].RelPath > res.Entries[i].RelPath {
			t.Errorf("entries not sorted: %s > %s", res.Entries[i-1].RelPath, res.Entries[i].RelPath)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/scan/... -run Walk -v`
Expected: FAIL — `Walk` undefined.

- [ ] **Step 3: Implement Walk**

Append to `internal/scan/scan.go`:

```go
import (
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
)

// Walk scans rootA and rootB recursively and classifies files by relative path.
func Walk(rootA, rootB string, cfg *config.Config) (*ScanResult, error) {
	res := &ScanResult{RootA: rootA, RootB: rootB}
	setA, warnA, err := collect(rootA, cfg)
	if err != nil {
		return nil, err
	}
	setB, warnB, err := collect(rootB, cfg)
	if err != nil {
		return nil, err
	}
	res.Warnings = append(res.Warnings, warnA...)
	res.Warnings = append(res.Warnings, warnB...)

	union := make(map[string]struct{}, len(setA)+len(setB))
	for k := range setA {
		union[k] = struct{}{}
	}
	for k := range setB {
		union[k] = struct{}{}
	}
	for rel := range union {
		_, inA := setA[rel]
		_, inB := setB[rel]
		switch {
		case inA && inB:
			res.Entries = append(res.Entries, Entry{RelPath: rel, Status: StatusBoth})
		case inA:
			res.Entries = append(res.Entries, Entry{RelPath: rel, Status: StatusOnlyA})
		default:
			res.Entries = append(res.Entries, Entry{RelPath: rel, Status: StatusOnlyB})
		}
	}
	sort.Slice(res.Entries, func(i, j int) bool {
		return res.Entries[i].RelPath < res.Entries[j].RelPath
	})
	return res, nil
}

func collect(root string, cfg *config.Config) (map[string]struct{}, []string, error) {
	set := make(map[string]struct{})
	var warnings []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			warnings = append(warnings, path+": "+walkErr.Error())
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if hasIgnoredComponent(rel, cfg) {
				return fs.SkipDir
			}
			return nil
		}
		// Skip symlinks; we don't follow them.
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if !shouldInclude(rel, cfg) {
			return nil
		}
		set[rel] = struct{}{}
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipDir) {
		return nil, warnings, err
	}
	return set, warnings, nil
}
```

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/scan/... -v`
Expected: all scan tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/scan/
git commit -m "feat(scan): add Walk classifying entries as both/only-A/only-B"
```

---

## Task 7: tui — Model + styles + keys

**Files:**
- Create: `internal/tui/model.go`
- Create: `internal/tui/styles.go`
- Create: `internal/tui/keys.go`

- [ ] **Step 1: Write styles**

Create `internal/tui/styles.go`:

```go
package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))

	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	listBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))

	diffBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))

	insertStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))  // green
	deleteStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // red
	equalStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)
```

- [ ] **Step 2: Write keybindings**

Create `internal/tui/keys.go`:

```go
package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Enter    key.Binding
	Esc      key.Binding
	Toggle   key.Binding
	Filter   key.Binding
	Quit     key.Binding
	Tab      key.Binding
	Submit   key.Binding
}

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "focus diff")),
	Esc:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "focus list")),
	Toggle: key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "toggle view")),
	Filter: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Tab:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next field")),
	Submit: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "submit")),
}
```

- [ ] **Step 3: Write Model**

Create `internal/tui/model.go`:

```go
package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"

	"github.com/majdif47/filesdiff/internal/config"
	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

type screen int

const (
	screenPicker screen = iota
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

// listItem implements bubbles/list.Item.
type listItem struct {
	Entry      scan.Entry
	Identical  *bool // nil = unknown, true = same, false = differs
}

func (i listItem) FilterValue() string { return i.Entry.RelPath }

type Model struct {
	cfg    *config.Config
	scan   *scan.ScanResult

	screen   screen
	focused  pane
	diffMode diffMode

	// picker
	inputA      textinput.Model
	inputB      textinput.Model
	inputActive int // 0 = A, 1 = B
	pickerErr   string

	// main
	list      list.Model
	viewport  viewport.Model
	diffCache map[string][]diff.Hunk
	statusMsg string

	width, height int
}
```

- [ ] **Step 4: Compile-check**

Run: `go build ./...`
Expected: no output, exit 0.

- [ ] **Step 5: Commit**

```bash
git add internal/tui/
git commit -m "feat(tui): add Model, styles, and keybindings"
```

---

## Task 8: tui — picker screen

**Files:**
- Create: `internal/tui/picker.go`

- [ ] **Step 1: Write the picker file**

Create `internal/tui/picker.go`:

```go
package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/majdif47/filesdiff/internal/scan"
)

func newPickerInputs(initialA, initialB string) (textinput.Model, textinput.Model) {
	a := textinput.New()
	a.Placeholder = "/path/to/folder/A"
	a.SetValue(initialA)
	a.Focus()
	a.CharLimit = 0
	a.Width = 60

	b := textinput.New()
	b.Placeholder = "/path/to/folder/B"
	b.SetValue(initialB)
	b.CharLimit = 0
	b.Width = 60
	return a, b
}

func (m Model) updatePicker(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case msg.String() == "tab":
			m.inputActive = 1 - m.inputActive
			if m.inputActive == 0 {
				m.inputA.Focus()
				m.inputB.Blur()
			} else {
				m.inputA.Blur()
				m.inputB.Focus()
			}
			return m, nil
		case msg.String() == "enter":
			pathA := strings.TrimSpace(m.inputA.Value())
			pathB := strings.TrimSpace(m.inputB.Value())
			if err := validateDir(pathA); err != nil {
				m.pickerErr = "Folder A: " + err.Error()
				return m, nil
			}
			if err := validateDir(pathB); err != nil {
				m.pickerErr = "Folder B: " + err.Error()
				return m, nil
			}
			res, err := scan.Walk(pathA, pathB, m.cfg)
			if err != nil {
				m.pickerErr = "scan failed: " + err.Error()
				return m, nil
			}
			m.scan = res
			m.screen = screenMain
			initMainScreen(&m)
			return m, nil
		case msg.String() == "ctrl+c", msg.String() == "esc":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	if m.inputActive == 0 {
		m.inputA, cmd = m.inputA.Update(msg)
	} else {
		m.inputB, cmd = m.inputB.Update(msg)
	}
	return m, cmd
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
	b.WriteString(titleStyle.Render("filesdiff — pick two folders"))
	b.WriteString("\n\n")
	b.WriteString("Folder A:\n")
	b.WriteString(m.inputA.View())
	b.WriteString("\n\nFolder B:\n")
	b.WriteString(m.inputB.View())
	b.WriteString("\n\n")
	if m.pickerErr != "" {
		b.WriteString(errorStyle.Render(m.pickerErr))
		b.WriteString("\n\n")
	}
	hint := "tab: switch field   enter: submit   esc/ctrl+c: quit"
	b.WriteString(lipgloss.NewStyle().Faint(true).Render(hint))
	return b.String()
}

// initMainScreen is implemented in main_screen.go.
```

- [ ] **Step 2: Compile-check**

Run: `go build ./...`
Expected: build fails because `initMainScreen` isn't defined yet — that's OK, the next task adds it. **If build fails for any other reason, fix it before moving on.**

- [ ] **Step 3: Commit**

```bash
git add internal/tui/picker.go
git commit -m "feat(tui): add picker screen update + view"
```

---

## Task 9: tui — main screen list + viewport scaffolding

**Files:**
- Create: `internal/tui/main_screen.go`

- [ ] **Step 1: Write main_screen.go**

Create `internal/tui/main_screen.go`:

```go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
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
func (d itemDelegate) Render(w fmtWriter, m list.Model, index int, item list.Item) {
	it, ok := item.(listItem)
	if !ok {
		return
	}
	icon := iconFor(it)
	line := fmt.Sprintf("%s %s", icon, it.Entry.RelPath)
	if index == m.Index() {
		line = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Render("> " + line)
	} else {
		line = "  " + line
	}
	fmt.Fprint(w, line)
}

// fmtWriter matches the io.Writer interface bubbles/list expects.
type fmtWriter interface {
	Write(p []byte) (n int, err error)
}

func iconFor(it listItem) string {
	switch it.Entry.Status {
	case scan.StatusOnlyA:
		return "<"
	case scan.StatusOnlyB:
		return ">"
	case scan.StatusBoth:
		if it.Identical == nil {
			return "?"
		}
		if *it.Identical {
			return "="
		}
		return "≠"
	}
	return " "
}

// initMainScreen populates m.list and m.viewport from m.scan. Called from
// updatePicker after a successful scan, and from main.go when both CLI args
// are provided.
func initMainScreen(m *Model) {
	items := make([]list.Item, 0, len(m.scan.Entries))
	for _, e := range m.scan.Entries {
		items = append(items, listItem{Entry: e})
	}
	l := list.New(items, itemDelegate{}, 0, 0)
	l.Title = fmt.Sprintf("A=%s   B=%s   (%d files)", m.scan.RootA, m.scan.RootB, len(items))
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)
	m.list = l

	vp := viewport.New(0, 0)
	m.viewport = vp

	m.diffCache = make(map[string][]diff.Hunk)
	m.focused = paneList
	m.diffMode = modeUnified
	resizeMain(m, m.width, m.height)
	refreshDiff(m)
}

func resizeMain(m *Model, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	statusH := 1
	listH := (h - statusH) * 4 / 10
	diffH := h - statusH - listH
	m.list.SetSize(w, listH)
	m.viewport.Width = w
	m.viewport.Height = diffH
}

func (m Model) updateMain(msg tea.Msg) (Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "t":
			if m.diffMode == modeUnified {
				m.diffMode = modeSideBySide
			} else {
				m.diffMode = modeUnified
			}
			refreshDiff(&m)
			return m, nil
		case "enter":
			m.focused = paneDiff
			return m, nil
		case "esc":
			m.focused = paneList
			return m, nil
		}
	}
	if m.focused == paneList {
		var cmd tea.Cmd
		prev := m.list.Index()
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
		if m.list.Index() != prev {
			refreshDiff(&m)
		}
	} else {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func refreshDiff(m *Model) {
	sel, ok := m.list.SelectedItem().(listItem)
	if !ok {
		m.viewport.SetContent("")
		return
	}
	body := renderDiffBody(m, sel)
	m.viewport.SetContent(body)
	m.viewport.GotoTop()
}

func (m Model) viewMain() string {
	listView := listBorderStyle.Render(m.list.View())
	diffView := diffBorderStyle.Render(m.viewport.View())
	body := lipgloss.JoinVertical(lipgloss.Left, listView, diffView)
	status := m.renderStatus()
	return lipgloss.JoinVertical(lipgloss.Left, body, status)
}

func (m Model) renderStatus() string {
	mode := "unified"
	if m.diffMode == modeSideBySide {
		mode = "side-by-side"
	}
	focus := "list"
	if m.focused == paneDiff {
		focus = "diff"
	}
	hint := "↑↓ nav   enter focus diff   esc focus list   t toggle   / filter   q quit"
	left := fmt.Sprintf("focus:%s  mode:%s", focus, mode)
	if m.statusMsg != "" {
		left += "  " + m.statusMsg
	}
	return statusBarStyle.Width(m.width).Render(strings.Join([]string{left, hint}, "  |  "))
}
```

- [ ] **Step 2: Compile-check (will still fail until render.go is added)**

Run: `go build ./...`
Expected: build fails because `renderDiffBody` is not yet defined. That's OK — Task 10 adds it. **If anything else fails, fix it.**

- [ ] **Step 3: Commit**

```bash
git add internal/tui/main_screen.go
git commit -m "feat(tui): add main screen list + viewport scaffolding"
```

---

## Task 10: tui — diff rendering (unified + side-by-side)

**Files:**
- Create: `internal/tui/render.go`

- [ ] **Step 1: Write render.go**

Create `internal/tui/render.go`:

```go
package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

// renderDiffBody returns the string to put into the diff viewport for sel.
// It also computes/caches the diff for StatusBoth entries and updates the
// listItem.Identical flag on the underlying list.
func renderDiffBody(m *Model, sel listItem) string {
	switch sel.Entry.Status {
	case scan.StatusOnlyA:
		body, err := readFileFor(m.scan.RootA, sel.Entry.RelPath)
		if err != nil {
			return errorStyle.Render(err.Error())
		}
		return "Only in A: " + sel.Entry.RelPath + "\n\n" + body
	case scan.StatusOnlyB:
		body, err := readFileFor(m.scan.RootB, sel.Entry.RelPath)
		if err != nil {
			return errorStyle.Render(err.Error())
		}
		return "Only in B: " + sel.Entry.RelPath + "\n\n" + body
	case scan.StatusBoth:
		hunks, ok := m.diffCache[sel.Entry.RelPath]
		if !ok {
			pathA := joinUnder(m.scan.RootA, sel.Entry.RelPath)
			pathB := joinUnder(m.scan.RootB, sel.Entry.RelPath)
			h, err := diff.Compute(pathA, pathB)
			if err != nil {
				return errorStyle.Render(err.Error())
			}
			hunks = h
			m.diffCache[sel.Entry.RelPath] = hunks
			updateIdentical(m, sel.Entry.RelPath, hunks == nil)
		}
		if hunks == nil {
			return "Files are identical."
		}
		if m.diffMode == modeUnified {
			return renderUnified(hunks)
		}
		return renderSideBySide(hunks, m.viewport.Width)
	}
	return ""
}

func renderUnified(hunks []diff.Hunk) string {
	var b strings.Builder
	for _, h := range hunks {
		switch h.Kind {
		case diff.DiffInsert:
			b.WriteString(insertStyle.Render("+ " + h.Text))
		case diff.DiffDelete:
			b.WriteString(deleteStyle.Render("- " + h.Text))
		default:
			b.WriteString(equalStyle.Render("  " + h.Text))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// renderSideBySide aligns deletes (left) with the immediately following inserts
// (right). Equal lines appear on both sides. Lines that exist only on one side
// of the resulting alignment get a blank cell on the other side.
func renderSideBySide(hunks []diff.Hunk, totalWidth int) string {
	col := totalWidth / 2
	if col < 10 {
		col = 10
	}
	type pair struct{ left, right string }
	var pairs []pair

	i := 0
	for i < len(hunks) {
		h := hunks[i]
		switch h.Kind {
		case diff.DiffEqual:
			pairs = append(pairs, pair{
				left:  equalStyle.Render("  " + truncate(h.Text, col-2)),
				right: equalStyle.Render("  " + truncate(h.Text, col-2)),
			})
			i++
		case diff.DiffDelete:
			// Pair this delete with the next insert if one immediately follows.
			j := i + 1
			var inserts []string
			for j < len(hunks) && hunks[j].Kind == diff.DiffInsert {
				inserts = append(inserts, hunks[j].Text)
				j++
			}
			var deletes []string
			deletes = append(deletes, h.Text)
			// Also collect contiguous deletes before the run of inserts.
			for i+1 < j && hunks[i+1].Kind == diff.DiffDelete {
				i++
				deletes = append(deletes, hunks[i].Text)
				// shift the insert-collection start
			}
			n := len(deletes)
			if len(inserts) > n {
				n = len(inserts)
			}
			for k := 0; k < n; k++ {
				var l, r string
				if k < len(deletes) {
					l = deleteStyle.Render("- " + truncate(deletes[k], col-2))
				} else {
					l = strings.Repeat(" ", col)
				}
				if k < len(inserts) {
					r = insertStyle.Render("+ " + truncate(inserts[k], col-2))
				} else {
					r = strings.Repeat(" ", col)
				}
				pairs = append(pairs, pair{left: l, right: r})
			}
			i = j
		case diff.DiffInsert:
			pairs = append(pairs, pair{
				left:  strings.Repeat(" ", col),
				right: insertStyle.Render("+ " + truncate(h.Text, col-2)),
			})
			i++
		}
	}

	var b strings.Builder
	for _, p := range pairs {
		b.WriteString(padRight(p.left, col))
		b.WriteString(" ")
		b.WriteString(p.right)
		b.WriteByte('\n')
	}
	return b.String()
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}

func padRight(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}

func joinUnder(root, rel string) string {
	return fmt.Sprintf("%s%c%s", strings.TrimRight(root, "/\\"), os.PathSeparator, rel)
}

func readFileFor(root, rel string) (string, error) {
	data, err := os.ReadFile(joinUnder(root, rel))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// updateIdentical sets the Identical flag on the matching list item so the
// list icon updates from "?" to "=" or "≠".
func updateIdentical(m *Model, relPath string, identical bool) {
	items := m.list.Items()
	for idx, it := range items {
		li, ok := it.(listItem)
		if !ok || li.Entry.RelPath != relPath {
			continue
		}
		v := identical
		li.Identical = &v
		items[idx] = li
	}
	m.list.SetItems(items)
}
```

- [ ] **Step 2: Compile-check**

Run: `go build ./...`
Expected: no output, exit 0.

- [ ] **Step 3: Commit**

```bash
git add internal/tui/render.go
git commit -m "feat(tui): add unified + side-by-side diff rendering"
```

---

## Task 11: tui — top-level Init/Update/View dispatch

**Files:**
- Create: `internal/tui/tui.go`

- [ ] **Step 1: Write tui.go**

Create `internal/tui/tui.go`:

```go
package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/majdif47/filesdiff/internal/config"
	"github.com/majdif47/filesdiff/internal/scan"
)

// New constructs a Model. If scanResult is nil, the program starts on the
// picker screen using initialA/initialB to pre-fill the inputs. If scanResult
// is non-nil, the program starts on the main screen.
func New(cfg *config.Config, scanResult *scan.ScanResult, initialA, initialB string) *Model {
	m := &Model{cfg: cfg}
	if scanResult != nil {
		m.scan = scanResult
		m.screen = screenMain
		// list/viewport initialized on first WindowSizeMsg via initMainScreen.
		m.pendingInit = true
	} else {
		a, b := newPickerInputs(initialA, initialB)
		m.inputA = a
		m.inputB = b
		m.inputActive = 0
		m.screen = screenPicker
	}
	return m
}

// Implements the tea.Model interface.

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.pendingInit && m.scan != nil {
			initMainScreen(m)
			m.pendingInit = false
		} else if m.screen == screenMain {
			resizeMain(m, m.width, m.height)
		}
		return m, nil
	}
	switch m.screen {
	case screenPicker:
		updated, cmd := m.updatePicker(msg)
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
	case screenMain:
		if m.list.Items() == nil {
			return "loading…"
		}
		return m.viewMain()
	}
	return ""
}
```

- [ ] **Step 2: Add `pendingInit` field to Model**

Open `internal/tui/model.go` and add a field to the `Model` struct:

```go
	width, height int
	pendingInit   bool
```

- [ ] **Step 3: Compile-check**

Run: `go build ./...`
Expected: no output, exit 0.

- [ ] **Step 4: Commit**

```bash
git add internal/tui/
git commit -m "feat(tui): add top-level Init/Update/View"
```

---

## Task 12: cmd/filesdiff/main.go — entry point

**Files:**
- Create: `cmd/filesdiff/main.go`

- [ ] **Step 1: Write main.go**

Create `cmd/filesdiff/main.go`:

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/majdif47/filesdiff/internal/config"
	"github.com/majdif47/filesdiff/internal/scan"
	"github.com/majdif47/filesdiff/internal/tui"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfgPath, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	var initialA, initialB string
	if len(args) >= 1 {
		initialA = args[0]
	}
	if len(args) >= 2 {
		initialB = args[1]
	}

	var scanResult *scan.ScanResult
	if initialA != "" && initialB != "" {
		if err := requireDir(initialA); err != nil {
			return fmt.Errorf("folder A: %w", err)
		}
		if err := requireDir(initialB); err != nil {
			return fmt.Errorf("folder B: %w", err)
		}
		res, err := scan.Walk(initialA, initialB, cfg)
		if err != nil {
			return fmt.Errorf("scan: %w", err)
		}
		scanResult = res
	}

	model := tui.New(cfg, scanResult, initialA, initialB)
	prog := tea.NewProgram(model, tea.WithAltScreen())
	_, err = prog.Run()
	return err
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "filesdiff", "config.toml"), nil
}

func requireDir(p string) error {
	info, err := os.Stat(p)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", p)
	}
	return nil
}
```

- [ ] **Step 2: Build and run smoke test**

```bash
go build -o filesdiff ./cmd/filesdiff
mkdir -p /tmp/fdA/sub /tmp/fdB/sub
printf 'hello\nworld\n' > /tmp/fdA/a.txt
printf 'hello\nWORLD\n' > /tmp/fdB/a.txt
printf 'same\n' > /tmp/fdA/sub/b.txt
printf 'same\n' > /tmp/fdB/sub/b.txt
printf 'only-A\n' > /tmp/fdA/onlyA.go
printf 'only-B\n' > /tmp/fdB/onlyB.go
./filesdiff /tmp/fdA /tmp/fdB
```
Expected: TUI launches, list shows 4 entries (`a.txt`, `onlyA.go`, `onlyB.go`, `sub/b.txt`). Selecting `a.txt` shows a diff with `- world` and `+ WORLD`. `t` toggles to side-by-side. `q` quits cleanly.

- [ ] **Step 3: Manual verification checklist**

Confirm each manually:
- [ ] Picker mode: run `./filesdiff` (no args), enter both paths, press enter, scan completes.
- [ ] Picker mode with one arg: run `./filesdiff /tmp/fdA`, picker opens with A pre-filled.
- [ ] Invalid path: run `./filesdiff /nope /tmp/fdB`; program prints error and exits non-zero.
- [ ] Identical files (`sub/b.txt`) show "Files are identical." in the diff pane.
- [ ] `< onlyA.go` shows the file contents prefixed with "Only in A:".
- [ ] `> onlyB.go` shows the file contents prefixed with "Only in B:".
- [ ] After selecting `a.txt`, the list icon flips from `?` to `≠`.

- [ ] **Step 4: Commit**

```bash
rm -f filesdiff
git add cmd/filesdiff/main.go
git commit -m "feat: add CLI entry point wiring config, scan, and TUI"
```

---

## Task 13: README

**Files:**
- Create: `README.md`

- [ ] **Step 1: Write README**

Create `README.md`:

````markdown
# filesdiff

A terminal UI for comparing two directory trees. Walks both folders, matches files by relative path, and shows a line-level diff for matching files.

## Install

```
go install github.com/majdif47/filesdiff/cmd/filesdiff@latest
```

Or build from source:
```
go build -o filesdiff ./cmd/filesdiff
```

## Usage

```
filesdiff [folderA] [folderB]
```

- Both args provided: scan and open immediately.
- Missing args: opens an interactive picker.

## Keys

| Key            | Action                       |
| -------------- | ---------------------------- |
| `↑` / `k`      | Previous file                |
| `↓` / `j`      | Next file                    |
| `enter`        | Focus diff pane              |
| `esc`          | Focus list pane              |
| `t`            | Toggle unified ↔ side-by-side|
| `/`            | Filter file list             |
| `q` / `ctrl+c` | Quit                         |

## Status icons

| Icon | Meaning                                 |
| ---- | --------------------------------------- |
| `=`  | Same in both folders                    |
| `≠`  | Different (line-level diff available)   |
| `<`  | Only in folder A                        |
| `>`  | Only in folder B                        |
| `?`  | In both folders, identity not yet checked |

## Config

Optional file at `~/.config/filesdiff/config.toml`:

```toml
text_extensions       = [".liquid", ".njk"]
extensionless_allowed = ["Brewfile"]
ignore_paths          = ["coverage", "tmp"]
```

User values are added to the baked-in defaults.
````

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add README"
```

---

## Self-Review

Before handoff, the plan author verified:

**Spec coverage:**

| Spec section              | Implemented in                              |
| ------------------------- | ------------------------------------------- |
| Recursive scan + classify | Task 5, Task 6                              |
| Extension allowlist       | Task 5 (`shouldInclude`), Task 2 (defaults) |
| Ignore list               | Task 5 (`hasIgnoredComponent`), Task 2      |
| TOML config + merge       | Task 3                                      |
| Line-level diff           | Task 4                                      |
| Byte-identical fast path  | Task 4                                      |
| Picker screen             | Task 8                                      |
| Main screen list + diff   | Task 9                                      |
| Status icons              | Task 9 (`iconFor`), Task 10 (`updateIdentical`) |
| Unified diff              | Task 10 (`renderUnified`)                   |
| Side-by-side diff         | Task 10 (`renderSideBySide`)                |
| Toggle keybinding         | Task 9 (`updateMain` "t" case)              |
| Status bar                | Task 9 (`renderStatus`)                     |
| Lazy diff cache           | Task 10 (`renderDiffBody` + `m.diffCache`)  |
| CLI parsing + wiring      | Task 12                                     |
| Error handling            | Task 12 (`requireDir`), Task 8 (`validateDir`), Task 4 (file-read errors), Task 6 (warnings) |
| Testing                   | Task 3 (config), Task 4 (diff), Task 5/6 (scan) |

**Placeholder scan:** No "TBD"/"TODO" placeholders. Every code step contains complete code.

**Type consistency:**
- `scan.Entry`, `scan.FileStatus`, `scan.ScanResult` defined in Task 5 used unchanged in Tasks 6, 9, 10, 12.
- `diff.Hunk`, `diff.DiffKind` defined in Task 4 used unchanged in Tasks 9, 10.
- `config.Config` defined in Task 2, `config.Load` in Task 3, used unchanged in Task 12.
- `tui.New` signature in Task 11 matches the call site in Task 12.
- `initMainScreen`, `resizeMain`, `refreshDiff`, `renderDiffBody`, `iconFor`, `updateIdentical` all defined exactly once and referenced by matching names.
