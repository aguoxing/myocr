package ocr

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Size is an image size in pixels.
type Size struct {
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
}

// Point is a corner of a detected text box, in image pixels.
type Point struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// Line is one recognized text box.
type Line struct {
	Text     string  `json:"text"`
	Score    float64 `json:"score"`
	CLSLabel string  `json:"cls_label"`
	CLSScore float64 `json:"cls_score"`
	X1       int32   `json:"x1"`
	Y1       int32   `json:"y1"`
	X2       int32   `json:"x2"`
	Y2       int32   `json:"y2"`
	X3       int32   `json:"x3"`
	Y3       int32   `json:"y3"`
	X4       int32   `json:"x4"`
	Y4       int32   `json:"y4"`
	DetScore float64 `json:"det_score"`
}

// Corners returns the box's four corners in clockwise order.
func (l Line) Corners() [4]Point {
	return [4]Point{
		{float32(l.X1), float32(l.Y1)},
		{float32(l.X2), float32(l.Y2)},
		{float32(l.X3), float32(l.Y3)},
		{float32(l.X4), float32(l.Y4)},
	}
}

// Timing is how long each stage took, in milliseconds.
type Timing struct {
	DetMS    float64 `json:"det_ms"`
	RecMS    float64 `json:"rec_ms"`
	DocOriMS float64 `json:"doc_ori_ms"`
	UnwarpMS float64 `json:"unwarp_ms"`
	CLSMS    float64 `json:"cls_ms"`
	TotalMS  float64 `json:"total_ms"`
}

// DocOrientation is the page rotation the document orientation module chose.
type DocOrientation struct {
	Label string  `json:"label"`
	Score float64 `json:"score"`
}

// Preprocess describes optional preprocessing that changed the image.
type Preprocess struct {
	Source Size            `json:"source"`
	DocOri *DocOrientation `json:"doc_ori,omitempty"`
	Unwarp bool            `json:"unwarp,omitempty"`
}

// Result is the library's JSON, parsed. Raw keeps the original bytes for
// exporting exactly what the engine returned.
type Result struct {
	Backend    string      `json:"backend"`
	Image      Size        `json:"image"`
	Lines      []Line      `json:"result"`
	Timing     Timing      `json:"timing"`
	ElapsedMS  float64     `json:"elapsed_ms"`
	Preprocess *Preprocess `json:"preprocess,omitempty"`

	Raw []byte `json:"-"`
}

// Parse decodes the library's UTF-8 JSON.
func Parse(raw []byte) (*Result, error) {
	var r Result
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("parse ppocr json: %w", err)
	}
	r.Raw = raw
	return &r, nil
}

// Text returns the recognized lines, top to bottom, one per line, without
// blank lines.
func (r *Result) Text() string {
	out := make([]string, 0, len(r.Lines))
	for _, l := range r.Lines {
		if s := strings.TrimSpace(l.Text); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "\n")
}
