// Package capture takes screenshots of the display, without cgo.
package capture

import (
	"bytes"
	"image"
	"image/png"
)

// Rect is a screen or image rectangle in pixels.
type Rect struct{ X, Y, W, H int }

// Image is a screenshot: RGBA pixels, row-major.
type Image struct {
	Width, Height int
	Pix           []byte
}

// Crop returns the part of the image inside r, clamped to its bounds. A
// rectangle outside the image crops to nothing.
func (img *Image) Crop(r Rect) *Image {
	x, y := r.X, r.Y
	w, h := r.W, r.H
	if x < 0 {
		w += x
		x = 0
	}
	if y < 0 {
		h += y
		y = 0
	}
	w = min(w, img.Width-x)
	h = min(h, img.Height-y)
	if w <= 0 || h <= 0 {
		return &Image{}
	}
	pix := make([]byte, w*h*4)
	for row := 0; row < h; row++ {
		src := (y+row)*img.Width*4 + x*4
		copy(pix[row*w*4:(row+1)*w*4], img.Pix[src:src+w*4])
	}
	return &Image{Width: w, Height: h, Pix: pix}
}

// PNG encodes the image.
func (img *Image) PNG() ([]byte, error) {
	rgba := &image.RGBA{Pix: img.Pix, Stride: img.Width * 4, Rect: image.Rect(0, 0, img.Width, img.Height)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
