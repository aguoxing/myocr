// Package imageio reads images and prepares them for the OCR library, which
// takes encoded PNG or JPEG bytes.
package imageio

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	_ "image/gif"
	_ "image/jpeg"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// Image is an image ready for OCR and its pixel size.
type Image struct {
	Data   []byte
	Width  int
	Height int
	Format string
}

// Normalize reads an image and returns bytes the OCR library accepts: PNG and
// JPEG pass through untouched, so the pixels match what the file holds; other
// formats are decoded and re-encoded as PNG.
func Normalize(data []byte) (*Image, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	if format == "png" || format == "jpeg" {
		return &Image{Data: data, Width: cfg.Width, Height: cfg.Height, Format: format}, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode %s image: %w", format, err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return &Image{Data: buf.Bytes(), Width: cfg.Width, Height: cfg.Height, Format: format}, nil
}
