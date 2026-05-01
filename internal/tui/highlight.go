package tui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
)

// chromaTheme is the chroma style used for syntax highlighting. "dracula" works
// well on dark terminals and matches our overall purple accent.
const chromaTheme = "dracula"

// highlightLine tokenizes a single line by language (detected from filename)
// and renders each token with its chroma foreground color combined with the
// given baseStyle (which may carry a background color and/or default fg).
//
// If filename is empty or the language can't be detected, returns
// baseStyle.Render(text) unchanged.
func highlightLine(text, filename string, baseStyle lipgloss.Style) string {
	if text == "" {
		return baseStyle.Render(text)
	}
	lexer := lexers.Match(filename)
	if lexer == nil {
		return baseStyle.Render(text)
	}
	iter, err := lexer.Tokenise(nil, text)
	if err != nil {
		return baseStyle.Render(text)
	}
	style := styles.Get(chromaTheme)
	if style == nil {
		style = styles.Fallback
	}

	var sb strings.Builder
	for _, tok := range iter.Tokens() {
		seg := strings.TrimSuffix(tok.Value, "\n")
		if seg == "" {
			continue
		}
		entry := style.Get(tok.Type)
		s := baseStyle
		if entry.Colour.IsSet() {
			s = s.Foreground(lipgloss.Color(entry.Colour.String()))
		}
		if entry.Bold == chroma.Yes {
			s = s.Bold(true)
		}
		if entry.Italic == chroma.Yes {
			s = s.Italic(true)
		}
		sb.WriteString(s.Render(seg))
	}
	return sb.String()
}

// tokenInfo carries the chroma style entry for a substring of a line.
type tokenInfo struct {
	text  string
	entry chroma.StyleEntry
}

// tokenizeLine returns chroma tokens for one line. Falls back to a single
// untyped token spanning the whole text when no lexer matches.
func tokenizeLine(text, filename string) []tokenInfo {
	if text == "" {
		return nil
	}
	lexer := lexers.Match(filename)
	if lexer == nil {
		return []tokenInfo{{text: text}}
	}
	iter, err := lexer.Tokenise(nil, text)
	if err != nil {
		return []tokenInfo{{text: text}}
	}
	style := styles.Get(chromaTheme)
	if style == nil {
		style = styles.Fallback
	}
	var out []tokenInfo
	for _, tok := range iter.Tokens() {
		seg := strings.TrimSuffix(tok.Value, "\n")
		if seg == "" {
			continue
		}
		out = append(out, tokenInfo{text: seg, entry: style.Get(tok.Type)})
	}
	return out
}

// composeTokensWithSegs walks tokens and intra-line segments in parallel,
// rendering each character-range with chroma fg + the matching diff bg
// (dim for common segments, bright for changed segments).
func composeTokensWithSegs(toks []tokenInfo, segs []intraSeg, dimBg, brightBg lipgloss.Style) string {
	if len(toks) == 0 || len(segs) == 0 {
		return ""
	}
	var sb strings.Builder
	ti, si := 0, 0
	tokOff, segOff := 0, 0
	for ti < len(toks) && si < len(segs) {
		tokLeft := len(toks[ti].text) - tokOff
		segLeft := len(segs[si].text) - segOff
		if tokLeft == 0 {
			ti++
			tokOff = 0
			continue
		}
		if segLeft == 0 {
			si++
			segOff = 0
			continue
		}
		n := tokLeft
		if segLeft < n {
			n = segLeft
		}
		chunk := toks[ti].text[tokOff : tokOff+n]

		base := dimBg
		if segs[si].isChange {
			base = brightBg
		}
		s := base
		entry := toks[ti].entry
		if entry.Colour.IsSet() {
			s = s.Foreground(lipgloss.Color(entry.Colour.String()))
		}
		if entry.Bold == chroma.Yes || segs[si].isChange {
			s = s.Bold(true)
		}
		if entry.Italic == chroma.Yes {
			s = s.Italic(true)
		}
		sb.WriteString(s.Render(chunk))
		tokOff += n
		segOff += n
	}
	return sb.String()
}
