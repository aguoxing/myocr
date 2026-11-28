package capture

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// onePixelImage is a 2x2 image whose pixels are red, green, blue and white.
func onePixelImage() *Image {
	return &Image{
		Width: 2, Height: 2,
		Pix: []byte{
			255, 0, 0, 255, 0, 255, 0, 255,
			0, 0, 255, 255, 255, 255, 255, 255,
		},
	}
}

func TestCrop(t *testing.T) {
	img := onePixelImage()
	got := img.Crop(Rect{X: 1, Y: 1, W: 1, H: 1})
	if got.Width != 1 || got.Height != 1 {
		t.Fatalf("size = %dx%d", got.Width, got.Height)
	}
	if !bytes.Equal(got.Pix, []byte{255, 255, 255, 255}) {
		t.Errorf("pixel = %v", got.Pix)
	}

	clamped := img.Crop(Rect{X: -1, Y: -1, W: 2, H: 2})
	if clamped.Width != 1 || clamped.Height != 1 || !bytes.Equal(clamped.Pix, []byte{255, 0, 0, 255}) {
		t.Errorf("clamped = %dx%d %v", clamped.Width, clamped.Height, clamped.Pix)
	}

	if empty := img.Crop(Rect{X: 5, Y: 5, W: 2, H: 2}); empty.Width != 0 {
		t.Errorf("outside = %dx%d", empty.Width, empty.Height)
	}
}

func TestPNG(t *testing.T) {
	data, err := onePixelImage().PNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.At(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("first pixel = %v", got)
	}
	if img.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Errorf("bounds = %v", img.Bounds())
	}
}

func TestMonitor(t *testing.T) {
	if !Supported() {
		t.Skip("no capture here")
	}
	img, r, err := Monitor()
	if err != nil {
		t.Skipf("no display here: %v", err)
	}
	if img.Width != r.W || img.Height != r.H {
		t.Errorf("image %dx%d, monitor %dx%d", img.Width, img.Height, r.W, r.H)
	}
	if len(img.Pix) != img.Width*img.Height*4 {
		t.Errorf("pixels = %d", len(img.Pix))
	}
}
