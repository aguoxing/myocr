package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"myocr/internal/i18n"
)

func TestLocalizedNotes(t *testing.T) {
	t.Cleanup(func() { i18n.SetLanguage(i18n.English) })
	notes := "<!--en-->\n### Added\n- Fast startup.\n<!--/en-->\n\n<!--zh-->\n### 新增\n- 启动更快。\n<!--/zh-->"

	i18n.SetLanguage(i18n.English)
	if got := localizedNotes(notes); !strings.Contains(got, "Fast startup.") || strings.Contains(got, "更快") {
		t.Fatalf("english notes = %q", got)
	}

	i18n.SetLanguage(i18n.Chinese)
	if got := localizedNotes(notes); !strings.Contains(got, "更快") || strings.Contains(got, "Fast") {
		t.Fatalf("chinese notes = %q", got)
	}
	// Notes without a Chinese block stay English, and plain text is whole.
	if got := localizedNotes("### Added\n- A."); !strings.Contains(got, "A.") {
		t.Fatalf("fallback = %q", got)
	}
	if got := localizedNotes("<!--en-->\n- A.\n<!--/en-->"); got != "- A." {
		t.Fatalf("english fallback = %q", got)
	}
	// An English interface never shows a Chinese block or its markers.
	i18n.SetLanguage(i18n.English)
	if got := localizedNotes("### Added\n- A.\n\n<!--zh-->### 新增\n- B。<!--/zh-->"); strings.Contains(got, "<!--") || strings.Contains(got, "B。") {
		t.Fatalf("english notes keep the chinese block: %q", got)
	}
}

func TestCleanNoteLines(t *testing.T) {
	md := "### Added\n\n\n- **Fast** `x`\n- See [README](https://example.com).\n\n\n### Fixed\n- A."
	want := []noteLine{
		{text: "Added", head: true},
		{text: "- Fast x"},
		{text: "- See README."},
		{text: "Fixed", head: true},
		{text: "- A."},
	}
	if got := cleanNoteLines(md); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("cleanNoteLines = %v, want %v", got, want)
	}
}

func TestUpdateNotesDialog(t *testing.T) {
	a := newTestApp()
	a.prefsTab.Set(prefsUpdates)
	a.updState.Set(updAvailable)
	a.updVersion.Set("9.9.9")
	a.updNotes.Set("### Added\n- A thing.")

	tt := ui.NewTester(a.prefsView, 1000, 700)
	if a.updNotesOpen.Peek() {
		t.Fatal("notes dialog starts open")
	}
	if err := tt.Click("What's new"); err != nil {
		t.Fatal(err)
	}
	if !a.updNotesOpen.Peek() {
		t.Fatal("notes dialog did not open")
	}
	tt.Frame()
	found := false
	for _, s := range tt.Texts() {
		if strings.Contains(s, "A thing.") && !strings.Contains(s, "###") {
			found = true
		}
	}
	if !found {
		t.Fatalf("dialog does not show the cleaned notes: %q", tt.Texts())
	}
}
