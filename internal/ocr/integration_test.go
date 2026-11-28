package ocr

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// resources returns the bundled library and models, skipping when a plain
// `go test` runs without them.
func resources(t *testing.T) (dll, models string) {
	t.Helper()
	root := filepath.Join("..", "..", "resources")
	dll = filepath.Join(root, "native", LibraryName())
	models = filepath.Join(root, "models")
	if _, err := os.Stat(dll); err != nil {
		t.Skip("no bundled OCR library")
	}
	return dll, models
}

// TestRecognizeRenderedText runs the real engine on rendered text, which
// catches a broken ABI or model wiring that fakes cannot.
func TestRecognizeRenderedText(t *testing.T) {
	dll, models := resources(t)
	det, rec, dict, err := ProfileDir(models, "v6_tiny")
	if err != nil {
		t.Skipf("no models: %v", err)
	}
	pic := renderText(t, "Hello OCR 123")

	c, err := Open(dll, det, rec, dict, 2)
	if err != nil {
		t.Fatalf("open engine: %v", err)
	}
	defer c.Close()

	raw, err := c.OCREncoded(pic)
	if err != nil {
		t.Fatalf("recognize: %v", err)
	}
	r, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(r.Lines) == 0 {
		t.Fatalf("no lines in %s", raw)
	}
	text := r.Text()
	for _, want := range []string{"Hello", "OCR", "123"} {
		if !strings.Contains(text, want) {
			t.Errorf("text %q does not contain %q", text, want)
		}
	}
	if r.Timing.TotalMS <= 0 {
		t.Errorf("no timing in %s", raw)
	}
}

// renderText draws text large enough for the detector on a white page.
func renderText(t *testing.T, text string) []byte {
	t.Helper()
	fonts := []string{
		`C:\Windows\Fonts\arial.ttf`,
		`C:\Windows\Fonts\segoeui.ttf`,
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	}
	var data []byte
	for _, path := range fonts {
		if b, err := os.ReadFile(path); err == nil {
			data = b
			break
		}
	}
	if data == nil {
		t.Skip("no font to render text with")
	}
	f, err := opentype.Parse(data)
	if err != nil {
		t.Skipf("parse font: %v", err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 48, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		t.Fatalf("new face: %v", err)
	}
	defer face.Close()

	dst := image.NewRGBA(image.Rect(0, 0, 640, 140))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	d := font.Drawer{
		Dst:  dst,
		Src:  image.Black,
		Face: face,
		Dot:  fixed.P(24, 90),
	}
	d.DrawString(text)

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}
