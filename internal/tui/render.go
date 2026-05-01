package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/sergi/go-diff/diffmatchpatch"

	"github.com/majdif47/filesdiff/internal/diff"
	"github.com/majdif47/filesdiff/internal/scan"
)

// computeDiffBody is a pure renderer: given a snapshot of inputs it returns
// the rendered body and per-hunk y-offsets. Safe to call from a goroutine.
func computeDiffBody(in renderInputs) (string, []int) {
	switch in.status {
	case scan.StatusOnlyA:
		body, err := readFileFor(in.rootA, in.relPath)
		if err != nil {
			return errorStyle.Render(err.Error()), nil
		}
		header := diffOnlyHeader.Render("◀ Only in A: " + in.relPath)
		return header + "\n\n" + renderPlainWithGutter(body, in.relPath), nil
	case scan.StatusOnlyB:
		body, err := readFileFor(in.rootB, in.relPath)
		if err != nil {
			return errorStyle.Render(err.Error()), nil
		}
		header := diffOnlyHeader.Render("▶ Only in B: " + in.relPath)
		return header + "\n\n" + renderPlainWithGutter(body, in.relPath), nil
	case scan.StatusBoth:
		if in.hunks == nil {
			return diffIdenticalNote.Render("✓ Files are identical."), nil
		}
		header := renderPathHeader(in.rootA, in.rootB, in.relPath)
		headerLines := strings.Count(header, "\n")
		rows := flattenHunks(in.hunks)
		if in.ws {
			rows = mergeWhitespaceOnly(rows)
		}
		visible := applyContextMask(rows, in.ctx)
		var body string
		var hunkOffsets []int
		if in.mode == modeUnified {
			body, hunkOffsets = renderUnifiedRows(rows, visible, in.width, in.relPath)
		} else {
			body, hunkOffsets = renderSideBySideRows(rows, visible, in.width, in.relPath)
		}
		shifted := make([]int, 0, len(hunkOffsets))
		for _, off := range hunkOffsets {
			shifted = append(shifted, off+headerLines+1)
		}
		return header + "\n" + body, shifted
	}
	return "", nil
}

func renderPathHeader(rootA, rootB, rel string) string {
	a := diffPathLabel.Render("A ") + diffPathA.Render(joinUnder(rootA, rel))
	b := diffPathLabel.Render("B ") + diffPathB.Render(joinUnder(rootB, rel))
	return a + "\n" + b + "\n"
}

func countChanges(hunks []diff.Hunk) (adds, dels int) {
	for _, h := range hunks {
		switch h.Kind {
		case diff.DiffInsert:
			adds++
		case diff.DiffDelete:
			dels++
		}
	}
	return
}

// lineRow is a single line in the rendered diff with metadata.
type lineRow struct {
	kind diff.DiffKind
	text string
	aLn  int // 0 = no A line
	bLn  int // 0 = no B line
}

func flattenHunks(hunks []diff.Hunk) []lineRow {
	out := make([]lineRow, 0, len(hunks))
	a, b := 1, 1
	for _, h := range hunks {
		row := lineRow{kind: h.Kind, text: h.Text}
		switch h.Kind {
		case diff.DiffEqual:
			row.aLn, row.bLn = a, b
			a++
			b++
		case diff.DiffDelete:
			row.aLn = a
			a++
		case diff.DiffInsert:
			row.bLn = b
			b++
		}
		out = append(out, row)
	}
	return out
}

// mergeWhitespaceOnly converts adjacent delete/insert pairs whose text is the
// same after whitespace normalization into a single equal row.
func mergeWhitespaceOnly(rows []lineRow) []lineRow {
	out := make([]lineRow, 0, len(rows))
	i := 0
	for i < len(rows) {
		if i+1 < len(rows) &&
			rows[i].kind == diff.DiffDelete &&
			rows[i+1].kind == diff.DiffInsert &&
			normalizeWs(rows[i].text) == normalizeWs(rows[i+1].text) {
			out = append(out, lineRow{
				kind: diff.DiffEqual,
				text: rows[i+1].text,
				aLn:  rows[i].aLn,
				bLn:  rows[i+1].bLn,
			})
			i += 2
			continue
		}
		out = append(out, rows[i])
		i++
	}
	return out
}

func normalizeWs(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// applyContextMask returns a visibility mask for rows. ctx<0 = all visible,
// ctx=0 = only change rows, ctx>0 = change rows plus N rows of surrounding context.
func applyContextMask(rows []lineRow, ctx int) []bool {
	visible := make([]bool, len(rows))
	if ctx < 0 {
		for i := range visible {
			visible[i] = true
		}
		return visible
	}
	for i, r := range rows {
		if r.kind == diff.DiffEqual {
			continue
		}
		lo := i - ctx
		if lo < 0 {
			lo = 0
		}
		hi := i + ctx
		if hi >= len(rows) {
			hi = len(rows) - 1
		}
		for j := lo; j <= hi; j++ {
			visible[j] = true
		}
	}
	return visible
}

// renderUnifiedRows renders flattened rows with the visibility mask applied.
// Equal rows render plain; change rows get colored gutters and intra-line
// highlighting when paired. Hidden ranges produce a `···` separator.
func renderUnifiedRows(rows []lineRow, visible []bool, width int, filename string) (string, []int) {
	const numW = 4
	gutterW := numW + 5
	textW := width - gutterW - 2
	if textW < 10 {
		textW = 10
	}

	var b strings.Builder
	var offsets []int
	line := 0
	sawVisible := false
	gapPending := false

	emitSep := func() {
		b.WriteString(diffSeparator.Render("   ···"))
		b.WriteByte('\n')
		line++
	}

	i := 0
	for i < len(rows) {
		if !visible[i] {
			if sawVisible {
				gapPending = true
			}
			i++
			continue
		}
		if gapPending {
			emitSep()
			gapPending = false
		}
		sawVisible = true

		r := rows[i]
		if r.kind == diff.DiffEqual {
			gutter := fmt.Sprintf("   %s │ ", padNum(r.aLn, numW))
			b.WriteString(diffGutter.Render(gutter))
			body := "  " + truncate(r.text, textW)
			b.WriteString(highlightLine(body, filename, diffEqualLine))
			b.WriteByte('\n')
			line++
			i++
			continue
		}

		offsets = append(offsets, line)

		var dels, inss []lineRow
		for i < len(rows) && visible[i] && rows[i].kind == diff.DiffDelete {
			dels = append(dels, rows[i])
			i++
		}
		for i < len(rows) && visible[i] && rows[i].kind == diff.DiffInsert {
			inss = append(inss, rows[i])
			i++
		}
		if len(dels) == 0 && len(inss) == 0 {
			i++
			continue
		}

		k := 0
		for k < len(dels) || k < len(inss) {
			var intra []diffmatchpatch.Diff
			if k < len(dels) && k < len(inss) {
				intra = intraLineDiffs(dels[k].text, inss[k].text)
			}
			if k < len(dels) {
				gutter := fmt.Sprintf(" A %s │ ", padNum(dels[k].aLn, numW))
				b.WriteString(diffGutterDel.Render(gutter))
				b.WriteString(paintCompositeLine(dels[k].text, intra, "del", filename, diffDeleteLine, diffDeleteHi, "- ", textW))
				b.WriteByte('\n')
				line++
			}
			if k < len(inss) {
				gutter := fmt.Sprintf(" B %s │ ", padNum(inss[k].bLn, numW))
				b.WriteString(diffGutterAdd.Render(gutter))
				b.WriteString(paintCompositeLine(inss[k].text, intra, "ins", filename, diffInsertLine, diffInsertHi, "+ ", textW))
				b.WriteByte('\n')
				line++
			}
			k++
		}
	}
	return b.String(), offsets
}

// intraLineDiffs returns char-level diffs between two paired delete/insert
// lines. The same slice can be walked from either side: del consumers skip
// DiffInsert entries; ins consumers skip DiffDelete entries.
func intraLineDiffs(delText, insText string) []diffmatchpatch.Diff {
	dmp := diffmatchpatch.New()
	out := dmp.DiffMain(delText, insText, false)
	return dmp.DiffCleanupSemantic(out)
}

// paintCompositeLine renders one +/- line combining:
//   - chroma syntax-highlight foreground per token
//   - dim diff bg for chars that are *common* with the paired line
//   - bright diff bg + bold for chars that differ from the paired line
//
// When intra is nil (unpaired delete or insert), the whole line uses dimBg.
// Right-pads with dimBg to fill textW.
func paintCompositeLine(text string, intra []diffmatchpatch.Diff, side string, filename string, dimBg, brightBg lipgloss.Style, marker string, textW int) string {
	// Truncate visible text and decide whether to append an ellipsis.
	visText := text
	truncated := false
	if lipgloss.Width(visText) > textW {
		if textW > 1 {
			visText = visText[:textW-1]
		} else {
			visText = visText[:textW]
		}
		truncated = true
	}

	var sb strings.Builder
	sb.WriteString(dimBg.Render(marker))

	if intra == nil {
		// Unpaired — straight chroma over dim bg.
		sb.WriteString(highlightLine(visText, filename, dimBg))
	} else {
		segs := intraSegsForSide(intra, side)
		segs = clipIntraSegs(segs, len(visText))
		toks := tokenizeLine(visText, filename)
		sb.WriteString(composeTokensWithSegs(toks, segs, dimBg, brightBg))
	}

	if truncated {
		sb.WriteString(dimBg.Render("…"))
	}
	pad := textW - lipgloss.Width(visText)
	if truncated {
		pad-- // ellipsis took one column
	}
	if pad < 0 {
		pad = 0
	}
	sb.WriteString(dimBg.Render(strings.Repeat(" ", pad)))
	return sb.String()
}

type intraSeg struct {
	text     string
	isChange bool
}

func intraSegsForSide(intra []diffmatchpatch.Diff, side string) []intraSeg {
	out := make([]intraSeg, 0, len(intra))
	for _, d := range intra {
		switch d.Type {
		case diffmatchpatch.DiffEqual:
			out = append(out, intraSeg{text: d.Text, isChange: false})
		case diffmatchpatch.DiffDelete:
			if side == "del" {
				out = append(out, intraSeg{text: d.Text, isChange: true})
			}
		case diffmatchpatch.DiffInsert:
			if side == "ins" {
				out = append(out, intraSeg{text: d.Text, isChange: true})
			}
		}
	}
	return out
}

func clipIntraSegs(segs []intraSeg, totalBytes int) []intraSeg {
	used := 0
	out := make([]intraSeg, 0, len(segs))
	for _, s := range segs {
		if used+len(s.text) <= totalBytes {
			out = append(out, s)
			used += len(s.text)
			continue
		}
		rem := totalBytes - used
		if rem > 0 {
			out = append(out, intraSeg{text: s.text[:rem], isChange: s.isChange})
		}
		break
	}
	return out
}


func renderSideBySideRows(rows []lineRow, visible []bool, totalWidth int, filename string) (string, []int) {
	const numW = 4
	gutterW := numW + 3 // " ln │ "
	half := (totalWidth - 1) / 2
	textW := half - gutterW - 2
	if textW < 8 {
		textW = 8
	}

	type pair struct {
		lNum, rNum int
		lText      string
		rText      string
		lKind      diff.DiffKind
		rKind      diff.DiffKind
		intra      []diffmatchpatch.Diff
		hasL       bool
		hasR       bool
		isSep      bool
		isHunkTop  bool
	}
	var pairs []pair

	sawVisible := false
	gapPending := false

	i := 0
	for i < len(rows) {
		if !visible[i] {
			if sawVisible {
				gapPending = true
			}
			i++
			continue
		}
		if gapPending {
			pairs = append(pairs, pair{isSep: true})
			gapPending = false
		}
		sawVisible = true

		r := rows[i]
		if r.kind == diff.DiffEqual {
			pairs = append(pairs, pair{
				lNum: r.aLn, rNum: r.bLn,
				lText: r.text, rText: r.text,
				lKind: diff.DiffEqual, rKind: diff.DiffEqual,
				hasL: true, hasR: true,
			})
			i++
			continue
		}

		var dels, inss []lineRow
		for i < len(rows) && visible[i] && rows[i].kind == diff.DiffDelete {
			dels = append(dels, rows[i])
			i++
		}
		for i < len(rows) && visible[i] && rows[i].kind == diff.DiffInsert {
			inss = append(inss, rows[i])
			i++
		}

		n := len(dels)
		if len(inss) > n {
			n = len(inss)
		}
		for k := 0; k < n; k++ {
			p := pair{}
			if k == 0 {
				p.isHunkTop = true
			}
			if k < len(dels) && k < len(inss) {
				p.intra = intraLineDiffs(dels[k].text, inss[k].text)
			}
			if k < len(dels) {
				p.lNum = dels[k].aLn
				p.lText = dels[k].text
				p.lKind = diff.DiffDelete
				p.hasL = true
			}
			if k < len(inss) {
				p.rNum = inss[k].bLn
				p.rText = inss[k].text
				p.rKind = diff.DiffInsert
				p.hasR = true
			}
			pairs = append(pairs, p)
		}
	}

	var b strings.Builder
	var offsets []int
	line := 0
	for _, p := range pairs {
		if p.isSep {
			b.WriteString(diffSeparator.Render("   ···"))
			b.WriteByte('\n')
			line++
			continue
		}
		if p.isHunkTop {
			offsets = append(offsets, line)
		}
		left := renderHalf(p.hasL, p.lNum, p.lText, p.lKind, numW, textW, filename, p.intra, "del")
		right := renderHalf(p.hasR, p.rNum, p.rText, p.rKind, numW, textW, filename, p.intra, "ins")
		b.WriteString(left)
		b.WriteString(" ")
		b.WriteString(right)
		b.WriteByte('\n')
		line++
	}
	return b.String(), offsets
}

func renderHalf(has bool, num int, text string, kind diff.DiffKind, numW, textW int, filename string, intra []diffmatchpatch.Diff, side string) string {
	if !has {
		return strings.Repeat(" ", numW+3+textW+2)
	}
	gutter := fmt.Sprintf(" %s │ ", padNum(num, numW))
	switch kind {
	case diff.DiffDelete:
		return diffGutterDel.Render(gutter) + paintCompositeLine(text, intra, side, filename, diffDeleteLine, diffDeleteHi, "- ", textW)
	case diff.DiffInsert:
		return diffGutterAdd.Render(gutter) + paintCompositeLine(text, intra, side, filename, diffInsertLine, diffInsertHi, "+ ", textW)
	default:
		body := "  " + truncate(text, textW)
		return diffGutter.Render(gutter) + highlightLine(body, filename, diffEqualLine)
	}
}

func renderPlainWithGutter(body, filename string) string {
	const numW = 4
	var b strings.Builder
	for i, line := range strings.Split(body, "\n") {
		gutter := fmt.Sprintf(" %s │ ", padNum(i+1, numW))
		b.WriteString(diffGutter.Render(gutter))
		b.WriteString(highlightLine(line, filename, diffEqualLine))
		b.WriteByte('\n')
	}
	return b.String()
}

func padNum(n, w int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) >= w {
		return s
	}
	return strings.Repeat(" ", w-len(s)) + s
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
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

func updateListItem(m *Model, relPath string, identical bool, adds, dels int) {
	for idx, it := range m.allItems {
		li, ok := it.(listItem)
		if !ok || li.Entry.RelPath != relPath {
			continue
		}
		v := identical
		li.Identical = &v
		li.Adds = adds
		li.Dels = dels
		m.allItems[idx] = li
	}
	syncListFromAll(m)
}
