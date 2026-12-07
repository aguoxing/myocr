package app

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"myocr/internal/imageio"
	"myocr/internal/layout"
	"myocr/internal/ocr"
)

// testPicture is an image whose bytes the fake engine ignores.
func testPicture(name string) *picture {
	return &picture{
		name: name,
		img:  &imageio.Image{Data: []byte("image"), Width: 20, Height: 10},
	}
}

// A tiny profile stays on the CPU whatever the compute setting, since the GPU
// is slower for it; a larger one follows the setting.
func TestTinyProfilesStayOnCPU(t *testing.T) {
	a := newTestApp()
	a.settings.Compute = "gpu"
	a.settings.Profile = "v6_tiny"
	if got := a.effectiveCompute(); got != ocr.ComputeCPU {
		t.Errorf("tiny with gpu setting: %v, want CPU", got)
	}
	a.settings.Profile = "v6_medium"
	if got := a.effectiveCompute(); got != ocr.ComputeGPU {
		t.Errorf("medium with gpu setting: %v, want GPU", got)
	}
	a.settings.Compute = "auto"
	if got := a.effectiveCompute(); got != ocr.ComputeAuto {
		t.Errorf("medium with auto setting: %v, want Auto", got)
	}
}

// Recognizing shows the text the engine answered with.
func TestRecognizeShowsResult(t *testing.T) {
	a := newTestApp()
	a.img.Set(testPicture("page.png"))
	ch := posts(a)

	a.recognize()
	runPost(t, ch)

	if a.result.Peek() == nil {
		t.Fatal("no result")
	}
	if a.resultText.Peek() != "hello world" {
		t.Errorf("text = %q", a.resultText)
	}
	if a.busy.Peek() {
		t.Error("still busy")
	}
}

// An answer for the image before the current one is dropped: the text always
// belongs to the picture on screen.
func TestSwitchingImageDropsOldResult(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	fake := a.eng.(*fakeEngine)

	fake.gate = make(chan struct{})
	a.loadPicture(testPicture("first.png"))
	<-fake.started

	a.loadPicture(testPicture("second.png"))
	<-fake.started

	close(fake.gate)
	runPost(t, ch)
	runPost(t, ch)

	if a.img.Peek() == nil || a.img.Peek().name != "second.png" {
		t.Fatalf("picture = %v", a.img.Peek())
	}
	if a.result.Peek() == nil || a.resultText.Peek() != "hello world" {
		t.Errorf("result = %v, text = %q", a.result.Peek(), a.resultText.Peek())
	}
	if a.busy.Peek() {
		t.Error("still busy")
	}
}

// A failed recognition keeps its reason and no text.
func TestRecognitionFailure(t *testing.T) {
	a := newTestApp()
	fake := a.eng.(*fakeEngine)
	fake.err = os.ErrNotExist
	a.img.Set(testPicture("page.png"))
	ch := posts(a)

	a.recognize()
	runPost(t, ch)

	if a.result.Peek() != nil || a.resultText.Peek() != "" {
		t.Errorf("result = %v, text = %q", a.result.Peek(), a.resultText.Peek())
	}
	if a.errText.Peek() == "" {
		t.Error("no reason shown")
	}
	if a.busy.Peek() {
		t.Error("still busy")
	}
}

// Running the batch recognizes each image in order and ends not busy.
func TestBatchRecognizesEveryImage(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	a.appendBatch(testPicture("one.png"))
	a.appendBatch(testPicture("two.png"))

	a.runBatch()
	if !a.batchBusy.Peek() {
		t.Fatal("not busy after starting")
	}
	runPost(t, ch)
	runPost(t, ch)
	runPost(t, ch)

	if a.batchBusy.Peek() {
		t.Error("still busy after the last post")
	}
	for _, it := range a.batch.Peek() {
		if it.text != "hello world" {
			t.Errorf("%s: text = %q, err = %q", it.name, it.text, it.err)
		}
	}
	if got := a.doneCount(); got != 2 {
		t.Errorf("done = %d", got)
	}
}

// Clearing the batch while a run posts its answers drops them.
func TestClearBatchDropsRunningResults(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	fake := a.eng.(*fakeEngine)
	fake.gate = make(chan struct{})
	a.appendBatch(testPicture("one.png"))

	a.runBatch()
	<-fake.started
	a.clearBatch()
	close(fake.gate)
	runPost(t, ch)
	runPost(t, ch)

	if len(a.batch.Peek()) != 0 || a.batchBusy.Peek() {
		t.Errorf("batch = %d items, busy = %v", len(a.batch.Peek()), a.batchBusy.Peek())
	}
}

// The layout setting decides how the recognized lines read.
func TestLayoutShapesText(t *testing.T) {
	a := newTestApp()
	a.eng.(*fakeEngine).result = &ocr.Result{Lines: []ocr.Line{
		{Text: "one", X1: 0, Y1: 0, X2: 50, Y2: 0, X3: 50, Y3: 20, X4: 0, Y4: 20},
		{Text: "two", X1: 0, Y1: 30, X2: 50, Y2: 30, X3: 50, Y3: 50, X4: 0, Y4: 50},
	}}
	a.setLayout(layout.MultiNone)
	a.img.Set(testPicture("page.png"))
	ch := posts(a)

	a.recognize()
	runPost(t, ch)
	if a.resultText.Peek() != "one two" {
		t.Errorf("multi_none: text = %q", a.resultText)
	}

	a.setLayout(layout.MultiLine)
	if a.resultText.Peek() != "one\ntwo" {
		t.Errorf("multi_line: text = %q", a.resultText)
	}
}

// Dropping an image on the window loads and recognizes it.
func TestDropLoadsAndRecognizes(t *testing.T) {
	a := newTestApp()
	ch := posts(a)

	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "dropped.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	a.dropPaths([]string{path})
	runPost(t, ch)
	runPost(t, ch)

	if a.img.Peek() == nil || a.img.Peek().name != "dropped.png" {
		t.Fatalf("picture = %v", a.img.Peek())
	}
	if a.resultText.Peek() != "hello world" {
		t.Errorf("text = %q", a.resultText)
	}
}

// The rail switches the page it shows.
func TestRailSwitchesPages(t *testing.T) {
	a := newTestApp()
	tt := viewOf(a)

	if err := tt.Click("Batch"); err != nil {
		t.Fatal(err)
	}
	if a.page.Peek() != pageBatch {
		t.Errorf("page = %v", a.page.Peek())
	}
	if err := tt.Click("Recognize"); err != nil {
		t.Fatal(err)
	}
	if a.page.Peek() != pageRecognize {
		t.Errorf("page = %v", a.page.Peek())
	}
}

// Durations read in ms until they pass a second, then in s.
func TestFormatMS(t *testing.T) {
	for _, tc := range []struct {
		ms   float64
		want string
	}{
		{0, "0 ms"},
		{113, "113 ms"},
		{999, "999 ms"},
		{1000, "1.0 s"},
		{1250, "1.2 s"},
		{12400, "12.4 s"},
	} {
		if got := formatMS(tc.ms); got != tc.want {
			t.Errorf("formatMS(%v) = %q, want %q", tc.ms, got, tc.want)
		}
	}
}
