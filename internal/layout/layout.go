// Package layout turns recognized text boxes into reading order and
// paragraphs, as Umi-OCR's text block processing units do.
package layout

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"myocr/internal/ocr"
)

// Mode names a layout parser.
type Mode string

const (
	None       Mode = "none"
	MultiPara  Mode = "multi_para"
	MultiLine  Mode = "multi_line"
	MultiNone  Mode = "multi_none"
	SinglePara Mode = "single_para"
	SingleLine Mode = "single_line"
	SingleNone Mode = "single_none"
	SingleCode Mode = "single_code"
)

// Modes lists the parsers in the order the settings show them.
func Modes() []Mode {
	return []Mode{MultiPara, MultiLine, MultiNone, SinglePara, SingleLine, SingleNone, SingleCode, None}
}

// Default is the parser a new installation uses, as Umi-OCR's.
func Default() Mode { return MultiPara }

// Parse returns mode if it is one, and the default otherwise.
func Parse(mode string) Mode {
	for _, m := range Modes() {
		if string(m) == mode {
			return m
		}
	}
	return Default()
}

// Text returns the result's text laid out by mode.
func Text(r *ocr.Result, mode Mode) string {
	if r == nil {
		return ""
	}
	blocks := blocksOf(r)
	if len(blocks) == 0 {
		return ""
	}
	var out string
	switch mode {
	case None:
		out = join(blocks, true)
	case MultiLine:
		out = join(gapTreeSort(blocks), true)
	case MultiNone:
		out = join(gapTreeSort(blocks), false)
	case SingleLine:
		out = rowsText(singleRows(blocks), true)
	case SingleNone:
		out = rowsText(singleRows(blocks), false)
	case SinglePara:
		out = paragraphs(singleRows(blocks))
	case SingleCode:
		out = codeText(singleRows(blocks))
	case MultiPara:
		out = multiParagraphs(blocks)
	default:
		out = join(blocks, true)
	}
	return strings.TrimRight(out, "\n")
}

// block is a text box with an axis-aligned bounding box.
type block struct {
	text       string
	l, t, r, b float64
}

func blocksOf(res *ocr.Result) []*block {
	out := make([]*block, 0, len(res.Lines))
	for _, line := range res.Lines {
		text := strings.TrimSpace(line.Text)
		if text == "" {
			continue
		}
		corners := line.Corners()
		x0, y0 := float64(corners[0].X), float64(corners[0].Y)
		x1, y1 := x0, y0
		for _, c := range corners[1:] {
			x0, y0 = math.Min(x0, float64(c.X)), math.Min(y0, float64(c.Y))
			x1, y1 = math.Max(x1, float64(c.X)), math.Max(y1, float64(c.Y))
		}
		// A box with no area still takes room in the tree.
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if y1 <= y0 {
			y1 = y0 + 1
		}
		out = append(out, &block{text: text, l: x0, t: y0, r: x1, b: y1})
	}
	return out
}

func height(b *block) float64 { return b.b - b.t }

// join concatenates the blocks with Umi's word separators, a newline after
// each when lines is true and only after the last otherwise.
func join(bs []*block, lines bool) string {
	var out strings.Builder
	for i, b := range bs {
		out.WriteString(b.text)
		last := i == len(bs)-1
		switch {
		case lines || last:
			out.WriteByte('\n')
		default:
			out.WriteString(separator(b.text, bs[i+1].text))
		}
	}
	return out.String()
}

func rowsText(rows [][]*block, lines bool) string {
	texts := make([]string, 0, len(rows))
	for _, row := range rows {
		texts = append(texts, rowText(row))
	}
	var out strings.Builder
	for i, text := range texts {
		out.WriteString(text)
		last := i == len(texts)-1
		if !lines && !last {
			out.WriteString(separator(text, texts[i+1]))
			continue
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// rowText joins a visual line's blocks in left to right order.
func rowText(row []*block) string {
	var out strings.Builder
	for i, b := range row {
		if i > 0 && out.Len() > 0 {
			out.WriteString(separator(row[i-1].text, b.text))
		}
		out.WriteString(b.text)
	}
	return out.String()
}

// singleRows groups the blocks into visual lines, top to bottom, as Umi's
// single column parser finds them.
func singleRows(bs []*block) [][]*block {
	list := append([]*block(nil), bs...)
	sortByLeft(list)
	var rows [][]*block
	for i1, tb1 := range list {
		if tb1 == nil {
			continue
		}
		top1, r1, bottom1 := tb1.t, tb1.r, tb1.b
		h1 := bottom1 - top1
		line := []*block{tb1}
		for i2 := i1 + 1; i2 < len(list); i2++ {
			tb2 := list[i2]
			if tb2 == nil {
				continue
			}
			h2 := tb2.b - tb2.t
			if tb2.l < r1-h1 {
				continue
			}
			if tb2.t < top1-h1*0.5 || tb2.b > bottom1+h1*0.5 {
				continue
			}
			if math.Abs(h1-h2) > math.Min(h1, h2)*0.5 {
				continue
			}
			line = append(line, tb2)
			list[i2] = nil
			r1 = tb2.r
		}
		list[i1] = nil
		sortByLeft(line)
		rows = append(rows, line)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0].t < rows[j][0].t })
	return rows
}

func sortByLeft(bs []*block) {
	sort.SliceStable(bs, func(i, j int) bool { return bs[i].l < bs[j].l })
}

// separator is what goes between two texts on different lines, as Umi's word
// separator: nothing between CJK characters or before punctuation, else a
// space.
func separator(prevText, nextText string) string {
	prev := []rune(prevText)
	next := []rune(nextText)
	if len(prev) == 0 || len(next) == 0 {
		return " "
	}
	a, b := prev[len(prev)-1], next[0]
	if isCJK(a) && isCJK(b) {
		return ""
	}
	if a == '-' {
		return ""
	}
	if unicode.IsPunct(b) {
		return ""
	}
	return " "
}

func isCJK(r rune) bool {
	for _, rg := range [][2]rune{
		{0x4E00, 0x9FFF}, {0x3040, 0x30FF}, {0x1100, 0x11FF},
		{0x3130, 0x318F}, {0xAC00, 0xD7AF}, {0x3000, 0x303F},
		{0xFE30, 0xFE4F}, {0xFF00, 0xFFEF},
	} {
		if r >= rg[0] && r <= rg[1] {
			return true
		}
	}
	return false
}

// codeText keeps a line's indentation: blocks of a visual line join with
// spaces as wide as their gap, and lines are indented from the page's left
// edge in units of two spaces.
func codeText(rows [][]*block) string {
	type line struct {
		text string
		l    float64
		h    float64
	}
	lines := make([]line, 0, len(rows))
	heights := 0.0
	minX := math.Inf(1)
	for _, row := range rows {
		var out strings.Builder
		h := math.Max(height(row[0]), 1)
		for i, b := range row {
			if i > 0 {
				if gap := b.l - row[i-1].r; gap > 0 {
					out.WriteString(strings.Repeat("  ", int(math.Round(gap/h))))
				}
			}
			out.WriteString(b.text)
			h = (h + math.Max(height(b), 1)) / 2
		}
		lines = append(lines, line{text: out.String(), l: row[0].l, h: h})
		heights += h
		minX = math.Min(minX, row[0].l)
	}
	if len(lines) == 0 {
		return ""
	}
	avg := heights / float64(len(lines))
	if avg <= 0 {
		avg = 1
	}
	var out strings.Builder
	for _, ln := range lines {
		level := max(0, int(math.Round((ln.l-minX)/avg)))
		out.WriteString(strings.Repeat("  ", level))
		out.WriteString(ln.text)
		out.WriteByte('\n')
	}
	return out.String()
}

// multiParagraphs sorts the blocks by reading order through the gap tree,
// then reads each column's blocks as paragraphs.
func multiParagraphs(bs []*block) string {
	nodes := gapTreeNodes(bs)
	var out strings.Builder
	for _, node := range nodes {
		if len(node.units) == 0 {
			continue
		}
		units := make([]paraUnit, 0, len(node.units))
		for _, b := range node.units {
			text := b.text
			units = append(units, paraUnit{text: text, first: firstRune(text), last: lastRune(text), l: b.l, t: b.t, r: b.r, b: b.b})
		}
		out.WriteString(paragraphText(units))
	}
	return out.String()
}

// paragraphs reads the visual lines as paragraphs.
func paragraphs(rows [][]*block) string {
	units := make([]paraUnit, 0, len(rows))
	for _, row := range rows {
		text := rowText(row)
		units = append(units, paraUnit{
			text: text, first: firstRune(text), last: lastRune(text),
			l: row[0].l, t: row[0].t, r: row[len(row)-1].r, b: row[0].b,
		})
	}
	return paragraphText(units)
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func lastRune(s string) rune {
	var last rune
	for _, r := range s {
		last = r
	}
	return last
}
