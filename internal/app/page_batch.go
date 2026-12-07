package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
	"myocr/internal/layout"
)

func (a *app) appendBatch(p *picture) {
	a.batch = append(a.batch, &batchItem{
		name: p.name,
		path: p.path,
		img:  p.img,
		src:  p.src,
	})
	if a.batchSel < 0 {
		a.batchSel = len(a.batch) - 1
	}
	a.redraw()
}

func (a *app) removeBatch(i int) {
	if i < 0 || i >= len(a.batch) {
		return
	}
	a.batch = append(a.batch[:i], a.batch[i+1:]...)
	switch {
	case len(a.batch) == 0:
		a.batchSel = -1
	case a.batchSel == i:
		a.batchSel = min(i, len(a.batch)-1)
	case a.batchSel > i:
		a.batchSel--
	}
	a.redraw()
}

func (a *app) clearBatch() {
	a.batch = nil
	a.batchSel = -1
	a.batchBusy = false
	a.batchGen++
	a.redraw()
}

// runBatch recognizes the images in order, off the UI thread. Each result is
// posted as it comes; clearing the batch drops the rest.
func (a *app) runBatch() {
	if a.batchBusy || len(a.batch) == 0 {
		return
	}
	a.batchGen++
	gen := a.batchGen
	a.batchBusy = true
	for _, it := range a.batch {
		it.result = nil
		it.text = ""
		it.err = ""
	}
	items := append([]*batchItem(nil), a.batch...)
	a.redraw()
	go func() {
		for _, it := range items {
			r, err := a.eng.Recognize(it.img.Data)
			item := it
			a.post(func() {
				if gen != a.batchGen {
					return
				}
				if err != nil {
					item.err = err.Error()
					return
				}
				item.result = r
				item.text = layout.Text(r, a.layoutMode())
			})
		}
		a.post(func() {
			if gen != a.batchGen {
				return
			}
			a.batchBusy = false
		})
	}()
}

func (a *app) doneCount() int {
	n := 0
	for _, it := range a.batch {
		if it.text != "" {
			n++
		}
	}
	return n
}

func batchText(kind string, items []*batchItem) string {
	var b strings.Builder
	for _, it := range items {
		if it.text == "" {
			continue
		}
		switch kind {
		case "md":
			fmt.Fprintf(&b, "## %s\n\n%s\n\n", it.name, it.text)
		default:
			if b.Len() > 0 {
				b.WriteString("\n\n")
			}
			fmt.Fprintf(&b, "%s\n\n%s", it.name, it.text)
		}
	}
	return b.String()
}

func (a *app) copyBatch() {
	a.copyText(batchText("txt", a.batch))
}

func (a *app) exportBatch(kind string) {
	text := batchText(kind, a.batch)
	if text == "" {
		a.showToast(i18n.T("No results to export"))
		return
	}
	ext := ".txt"
	if kind == "md" {
		ext = ".md"
	}
	a.saveText("ocr-batch"+ext, text)
}

func (a *app) batchView() {
	// TODO(mygo 1.0): ui.SplitPercent takes a signal in 1.0, not a pointer: keep a.batchSplit in a *ui.Signal and pass it
	ui.SplitPercent(&a.batchSplit, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16, 14, 14), s.Gap(10)).Children(func() {
			a.batchToolbar()
			a.batchList()
		})
	}, func() {
		// TODO(mygo 1.0): .Background(a.pal.inner) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.inner), s.Padding(14, 14, 14, 12), s.Gap(10)).
			Children(func() {
				if item := a.selectedBatch(); item != nil {
					a.batchDetail(item)
					return
				}
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconLayers).Size(30, 30).Style(s.TextColor(a.pal.faint))
					// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(i18n.T("Select an image.")).Style(s.FontSize(12), s.TextColor(a.pal.faint))
				})
			})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *app) selectedBatch() *batchItem {
	if a.batchSel < 0 || a.batchSel >= len(a.batch) {
		return nil
	}
	return a.batch[a.batchSel]
}

func (a *app) batchToolbar() {
	ui.Row().Style(s.Height(34), s.Gap(8)).Children(func() {
		ui.PrimaryButton(i18n.T("Add Images…")).OnClick(a.addImagesDialog).Disabled(a.batchBusy)
		run := ui.PrimaryButton(i18n.T("Recognize All")).OnClick(a.runBatch)
		run.Disabled(len(a.batch) == 0 || a.batchBusy)
		ui.Button(i18n.T("Copy All")).OnClick(a.copyBatch).Disabled(a.doneCount() == 0)
		ui.Button("TXT").OnClick(func() { a.exportBatch("txt") }).Disabled(a.doneCount() == 0)
		ui.Button("MD").OnClick(func() { a.exportBatch("md") }).Disabled(a.doneCount() == 0)
		ui.Box().Style(s.Grow(1))
		// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.Tf("%d of %d done", a.doneCount(), len(a.batch))).
			Style(s.FontSize(11), s.TextColor(a.pal.faint))
		if len(a.batch) > 0 {
			iconButton(a.pal, iconTrash, 15, i18n.T("Clear"), a.clearBatch)
		}
	})

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(a.batch) == 0 {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(iconLayers).Size(44, 44).Style(s.TextColor(a.pal.faint))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(i18n.T("Add images to recognize them in a row.")).
				Style(s.FontSize(13), s.TextColor(a.pal.muted))
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(i18n.T("Drop images on the window, or use Add Images.")).
				Style(s.FontSize(11), s.TextColor(a.pal.faint))
		})
		return
	}
}

func (a *app) batchList() {
	if len(a.batch) == 0 {
		return
	}
	ui.ScrollView().Key("batch-list").Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			for i, it := range a.batch {
				a.batchRow(i, it)
			}
		})
	})
}

func (a *app) batchRow(i int, it *batchItem) {
	row := ui.Row().Key(fmt.Sprintf("batch-%d-%s", i, it.name)).Style(s.Height(56), s.Padding(6, 8), s.Gap(10), s.Radius(8))
	bg := s.Transparent
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if i == a.batchSel {
		bg = a.pal.accent.Alpha(0.12)
	} else if row.Hovered() {
		bg = a.pal.hover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	row.Background(bg)
	row.OnClick(func() {
		a.batchSel = i
		a.redraw()
	})
	row.Children(func() {
		ui.Image(it.src).Fit(ui.Contain).Size(44, 44).Style(s.Radius(6))
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(it.name).Style(s.FontSize(12), s.TextColor(a.pal.text), s.SingleLine(true))
			status, color := i18n.T("Pending"), a.pal.faint
			switch {
			case it.err != "":
				status, color = it.err, a.pal.danger
			case it.text != "":
				status = i18n.Tf("%d lines", len(it.result.Lines))
				color = a.pal.success
			case a.batchBusy:
				status = i18n.T("Waiting…")
			}
			// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(status).Style(s.FontSize(10), s.TextColor(color), s.SingleLine(true))
		})
		iconButton(a.pal, iconX, 12, i18n.Tf("Remove %s", it.name), func() {
			a.removeBatch(i)
		})
	})
}

func (a *app) batchDetail(it *batchItem) {
	ui.Row().Style(s.Height(30), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(it.name).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(a.pal.text), s.Grow(1), s.SingleLine(true))
		copyBtn := ui.Button(i18n.T("Copy")).OnClick(func() { a.copyText(it.text) })
		copyBtn.Disabled(it.text == "")
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if it.err != "" {
		// TODO(mygo 1.0): .TextColor(a.pal.danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(it.err).Style(s.FontSize(12), s.TextColor(a.pal.danger))
		return
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if it.text == "" {
		message := i18n.T("Not recognized yet.")
		if a.batchBusy {
			message = i18n.T("Recognizing…")
		}
		// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(message).Style(s.FontSize(12), s.TextColor(a.pal.faint))
		return
	}
	// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep it.text in a *ui.Signal and pass it
	ui.TextArea(&it.text).Key("batch-text").ReadOnly(true).Style(s.Grow(1))
}
