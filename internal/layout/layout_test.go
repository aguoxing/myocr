package layout

import (
	"testing"

	"myocr/internal/ocr"
)

func line(text string, l, t, r, b int32) ocr.Line {
	return ocr.Line{
		Text: text,
		X1:   l, Y1: t,
		X2: r, Y2: t,
		X3: r, Y3: b,
		X4: l, Y4: b,
	}
}

func result(lines ...ocr.Line) *ocr.Result { return &ocr.Result{Lines: lines} }

func layoutText(mode Mode, lines ...ocr.Line) string {
	return Text(result(lines...), mode)
}

func TestParse(t *testing.T) {
	if got := Parse("single_code"); got != SingleCode {
		t.Errorf("Parse(single_code) = %q", got)
	}
	if got := Parse("nope"); got != Default() {
		t.Errorf("Parse(nope) = %q", got)
	}
	if len(Modes()) != 8 {
		t.Errorf("Modes = %v", Modes())
	}
}

// None keeps the engine's order; the line parsers sort the blocks.
func TestNoneKeepsEngineOrder(t *testing.T) {
	lines := []ocr.Line{
		line("Right one", 200, 0, 300, 20),
		line("Left one", 0, 0, 100, 20),
		line("Right two", 200, 30, 300, 50),
		line("Left two", 0, 30, 100, 50),
	}
	if got, want := layoutText(None, lines...), "Right one\nLeft one\nRight two\nLeft two"; got != want {
		t.Errorf("None = %q, want %q", got, want)
	}
}

// Two columns read column by column through the gap tree.
func TestMultiLineReadsColumns(t *testing.T) {
	lines := []ocr.Line{
		line("Right one", 200, 0, 300, 20),
		line("Left one", 0, 0, 100, 20),
		line("Right two", 200, 30, 300, 50),
		line("Left two", 0, 30, 100, 50),
	}
	if got, want := layoutText(MultiLine, lines...), "Left one\nLeft two\nRight one\nRight two"; got != want {
		t.Errorf("MultiLine = %q, want %q", got, want)
	}
}

// MultiNone reads one flow of text: separators between blocks, no newlines.
func TestMultiNoneJoins(t *testing.T) {
	lines := []ocr.Line{
		line("First", 0, 0, 100, 20),
		line("Second", 0, 30, 100, 50),
	}
	if got, want := layoutText(MultiNone, lines...), "First Second"; got != want {
		t.Errorf("MultiNone = %q, want %q", got, want)
	}
}

// Blocks on one visual line join left to right.
func TestSingleLineJoinsRow(t *testing.T) {
	lines := []ocr.Line{
		line("world", 60, 0, 110, 20),
		line("Hello", 0, 0, 50, 20),
		line("Bye now", 0, 30, 110, 50),
	}
	if got, want := layoutText(SingleLine, lines...), "Hello world\nBye now"; got != want {
		t.Errorf("SingleLine = %q, want %q", got, want)
	}
	if got, want := layoutText(SingleNone, lines...), "Hello world Bye now"; got != want {
		t.Errorf("SingleNone = %q, want %q", got, want)
	}
}

// CJK neighbours are already spaced by their scripts.
func TestCJKSeparator(t *testing.T) {
	lines := []ocr.Line{
		line("你好", 0, 0, 100, 20),
		line("世界", 0, 30, 100, 50),
	}
	if got, want := layoutText(MultiNone, lines...), "你好世界"; got != want {
		t.Errorf("MultiNone = %q, want %q", got, want)
	}
	if got, want := layoutText(MultiLine, lines...), "你好\n世界"; got != want {
		t.Errorf("MultiLine = %q, want %q", got, want)
	}
}

// Lines with matching edges read as one paragraph.
func TestSingleParaMergesLines(t *testing.T) {
	lines := []ocr.Line{
		line("Hello there", 0, 0, 100, 20),
		line("General Kenobi", 0, 25, 100, 45),
	}
	if got, want := layoutText(SinglePara, lines...), "Hello there General Kenobi"; got != want {
		t.Errorf("SinglePara = %q, want %q", got, want)
	}
}

// Codes keep their indentation and inner spacing.
func TestSingleCodeIndents(t *testing.T) {
	lines := []ocr.Line{
		line("if x:", 0, 0, 40, 20),
		line("print(1)", 40, 30, 120, 50),
		line("print(2)", 40, 60, 120, 80),
	}
	want := "if x:\n    print(1)\n    print(2)"
	if got := layoutText(SingleCode, lines...); got != want {
		t.Errorf("SingleCode = %q, want %q", got, want)
	}

	inner := []ocr.Line{
		line("a", 0, 0, 10, 20),
		line("b", 30, 0, 40, 20),
	}
	if got, want := layoutText(SingleCode, inner...), "a  b"; got != want {
		t.Errorf("inner gap = %q, want %q", got, want)
	}
}

// MultiPara reads columns as reading order and joins their lines.
func TestMultiPara(t *testing.T) {
	lines := []ocr.Line{
		line("Right one", 200, 0, 300, 20),
		line("Left one", 0, 0, 100, 20),
		line("Right two", 200, 30, 300, 50),
		line("Left two", 0, 30, 100, 50),
	}
	if got, want := layoutText(MultiPara, lines...), "Left one Left two\nRight one Right two"; got != want {
		t.Errorf("MultiPara = %q, want %q", got, want)
	}
}

func TestEmpty(t *testing.T) {
	if got := Text(nil, MultiPara); got != "" {
		t.Errorf("nil = %q", got)
	}
	if got := Text(&ocr.Result{Lines: []ocr.Line{line("  ", 0, 0, 10, 10)}}, MultiLine); got != "" {
		t.Errorf("blank = %q", got)
	}
}
