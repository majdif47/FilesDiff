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
