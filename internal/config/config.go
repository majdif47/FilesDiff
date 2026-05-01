package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	TextExtensions       map[string]struct{}
	ExtensionlessAllowed map[string]struct{}
	IgnorePaths          map[string]struct{}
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

type fileSchema struct {
	TextExtensions       []string `toml:"text_extensions"`
	ExtensionlessAllowed []string `toml:"extensionless_allowed"`
	IgnorePaths          []string `toml:"ignore_paths"`
}

func Load(path string) (*Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var parsed fileSchema
	if err := toml.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	for _, e := range parsed.TextExtensions {
		cfg.TextExtensions[e] = struct{}{}
	}
	for _, n := range parsed.ExtensionlessAllowed {
		cfg.ExtensionlessAllowed[n] = struct{}{}
	}
	for _, p := range parsed.IgnorePaths {
		cfg.IgnorePaths[p] = struct{}{}
	}
	return cfg, nil
}
