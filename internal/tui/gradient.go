package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// gradientText returns text where each character is colored along a linear
// RGB interpolation from startHex to endHex. Bold by default.
func gradientText(text, startHex, endHex string, bold bool) string {
	if text == "" {
		return ""
	}
	sr, sg, sb := parseHex(startHex)
	er, eg, eb := parseHex(endHex)

	runes := []rune(text)
	n := len(runes)
	var out strings.Builder
	for i, r := range runes {
		var t float64
		if n > 1 {
			t = float64(i) / float64(n-1)
		}
		rr := int(float64(sr) + float64(er-sr)*t)
		gg := int(float64(sg) + float64(eg-sg)*t)
		bb := int(float64(sb) + float64(eb-sb)*t)
		hex := fmt.Sprintf("#%02x%02x%02x", rr, gg, bb)
		s := lipgloss.NewStyle().Foreground(lipgloss.Color(hex))
		if bold {
			s = s.Bold(true)
		}
		out.WriteString(s.Render(string(r)))
	}
	return out.String()
}

// parseHex parses a "#rrggbb" string into RGB ints. Returns zeros on error.
func parseHex(h string) (int, int, int) {
	if len(h) == 7 && h[0] == '#' {
		var r, g, b int
		fmt.Sscanf(h, "#%02x%02x%02x", &r, &g, &b)
		return r, g, b
	}
	return 0, 0, 0
}

// gradientFromTo are the project's accent gradient stops (purple → cyan).
const (
	gradientFrom = "#af87ff" // ANSI 141, purple
	gradientTo   = "#5fffd7" // ANSI 86, cyan
)

// brandTitle is the gradient-rendered "◆ filesdiff" title used across screens.
func brandTitle() string {
	return gradientText("◆ filesdiff", gradientFrom, gradientTo, true)
}
