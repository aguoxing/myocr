package app

import (
	"regexp"
	"strings"

	"myocr/internal/i18n"
)

// localizedNotes picks the block of release notes for the interface language.
// A notes string may carry translations between <!--en-->…<!--/en--> and
// <!--zh-->…<!--/zh--> markers; without a matching block the whole text is
// shown as it is.
func localizedNotes(notes string) string {
	if i18n.Language() == i18n.Chinese {
		if block, ok := notesBlock(notes, "zh"); ok {
			return block
		}
		if block, ok := notesBlock(notes, "en"); ok {
			return block
		}
		return notes
	}
	if block, ok := notesBlock(notes, "en"); ok {
		return block
	}
	// English notes may carry a Chinese block without an English one; never
	// show its markers.
	if rest, ok := withoutBlock(notes, "zh"); ok {
		return strings.TrimSpace(rest)
	}
	return notes
}

// withoutBlock removes the <!--tag-->…<!--/tag--> block and its markers.
func withoutBlock(notes, tag string) (string, bool) {
	open, close := "<!--"+tag+"-->", "<!--/"+tag+"-->"
	start := strings.Index(notes, open)
	if start < 0 {
		return notes, false
	}
	rest := notes[start+len(open):]
	end := strings.Index(rest, close)
	if end < 0 {
		return notes, false
	}
	return notes[:start] + rest[end+len(close):], true
}

func notesBlock(notes, tag string) (string, bool) {
	open, close := "<!--"+tag+"-->", "<!--/"+tag+"-->"
	start := strings.Index(notes, open)
	if start < 0 {
		return "", false
	}
	rest := notes[start+len(open):]
	end := strings.Index(rest, close)
	if end < 0 {
		return "", false
	}
	return strings.TrimSpace(rest[:end]), true
}

var (
	mdHeading = regexp.MustCompile(`^#{1,6}\s+`)
	mdLink    = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
)

// noteLine is one line of the notes dialog: text with its Markdown gone, and
// whether the changelog had it as a heading, for the dialog to set it apart.
type noteLine struct {
	text string
	head bool
}

// cleanNoteLines turns the Markdown mygo copies from the changelog into the
// lines the notes dialog shows: headings lose their # markers but keep their
// weight, links keep their text, and emphasis and code markers go. Blank
// lines are dropped; the dialog spaces the lines itself.
func cleanNoteLines(md string) []noteLine {
	var out []noteLine
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		head := mdHeading.MatchString(line)
		line = mdHeading.ReplaceAllString(line, "")
		line = mdLink.ReplaceAllString(line, "$1")
		line = strings.NewReplacer("**", "", "`", "").Replace(line)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, noteLine{text: line, head: head})
	}
	return out
}
