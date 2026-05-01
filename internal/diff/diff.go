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

type Hunk struct {
	Kind DiffKind
	Text string
}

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
		text := strings.TrimRight(d.Text, "\n")
		if text == "" {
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
