package scan

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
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

func hasIgnoredComponent(relPath string, cfg *config.Config) bool {
	for _, part := range strings.Split(filepath.ToSlash(relPath), "/") {
		if _, ok := cfg.IgnorePaths[part]; ok {
			return true
		}
	}
	return false
}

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
