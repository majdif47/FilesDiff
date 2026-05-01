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
