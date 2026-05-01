package scan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/majdif47/filesdiff/internal/config"
)

func TestShouldInclude_ExtensionMatches(t *testing.T) {
	cfg := config.Defaults()
	cases := map[string]bool{
		"foo.go":            true,
		"sub/bar.py":        true,
		"image.png":         false,
		"Makefile":          true,
		"sub/Dockerfile":    true,
		"node_modules/x.go": false,
		".git/config":       false,
		"src/.git/HEAD":     false,
		"build/output.txt":  false,
		".env":              true,
		"unknown":           false,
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

	for i := 1; i < len(res.Entries); i++ {
		if res.Entries[i-1].RelPath > res.Entries[i].RelPath {
			t.Errorf("entries not sorted: %s > %s", res.Entries[i-1].RelPath, res.Entries[i].RelPath)
		}
	}
}
