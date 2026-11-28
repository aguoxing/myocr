// Package export turns OCR results into text files.
package export

import (
	"encoding/json"
	"fmt"

	"myocr/internal/ocr"
)

// Markdown returns the text under a heading named after the image.
func Markdown(name, text string) string {
	title := name
	if title == "" {
		title = "OCR"
	}
	return fmt.Sprintf("# %s\n\n%s\n", title, text)
}

// JSON returns the engine's JSON, indented.
func JSON(r *ocr.Result) ([]byte, error) {
	if len(r.Raw) == 0 {
		return json.MarshalIndent(r, "", "  ")
	}
	var buf any
	if err := json.Unmarshal(r.Raw, &buf); err != nil {
		return nil, err
	}
	return json.MarshalIndent(buf, "", "  ")
}
