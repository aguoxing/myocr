package app

import (
	"fmt"
	"strings"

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

func (a *app) batchView(c *ui.Context) {
	ui.SplitPercent(c, &a.batchSplit, func() {
		ui.Column(c).Fill().Padding(14, 16, 14, 14).Gap(10).Children(func() {
			a.batchToolbar(c)
			a.batchList(c)
		})
	}, func() {
		ui.Column(c).Fill().Background(a.pal.inner).Padding(14, 14, 14, 12).Gap(10).
			Children(func() {
				if item := a.selectedBatch(); item != nil {
					a.batchDetail(c, item)
					return
				}
				ui.Column(c).Grow(1).Center().Gap(6).Children(func() {
					ui.Icon(c, iconLayers).Size(30, 30).TextColor(a.pal.faint)
					ui.Text(c, i18n.T("Select an image.")).FontSize(12).TextColor(a.pal.faint)
				})
			})
	}).Fill()
}

func (a *app) selectedBatch() *batchItem {
	if a.batchSel < 0 || a.batchSel >= len(a.batch) {
		return nil
	}
	return a.batch[a.batchSel]
}

func (a *app) batchToolbar(c *ui.Context) {
	ui.Row(c).Height(34).Gap(8).Children(func() {
		ui.PrimaryButton(c, i18n.T("Add Images…")).OnClick(a.addImagesDialog).Disabled(a.batchBusy)
		run := ui.PrimaryButton(c, i18n.T("Recognize All")).OnClick(a.runBatch)
		run.Disabled(len(a.batch) == 0 || a.batchBusy)
		ui.Button(c, i18n.T("Copy All")).OnClick(a.copyBatch).Disabled(a.doneCount() == 0)
		ui.Button(c, "TXT").OnClick(func() { a.exportBatch("txt") }).Disabled(a.doneCount() == 0)
		ui.Button(c, "MD").OnClick(func() { a.exportBatch("md") }).Disabled(a.doneCount() == 0)
		ui.Box(c).Grow(1)
		ui.Text(c, i18n.Tf("%d of %d done", a.doneCount(), len(a.batch))).
			FontSize(11).TextColor(a.pal.faint)
		if len(a.batch) > 0 {
			iconButton(c, a.pal, iconTrash, 15, i18n.T("Clear"), a.clearBatch)
		}
	})

	if len(a.batch) == 0 {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Icon(c, iconLayers).Size(44, 44).TextColor(a.pal.faint)
			ui.Text(c, i18n.T("Add images to recognize them in a row.")).
				FontSize(13).TextColor(a.pal.muted)
			ui.Text(c, i18n.T("Drop images on the window, or use Add Images.")).
				FontSize(11).TextColor(a.pal.faint)
		})
		return
	}
}

func (a *app) batchList(c *ui.Context) {
	if len(a.batch) == 0 {
		return
	}
	ui.Scroll(c.Key("batch-list")).Grow(1).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			for i, it := range a.batch {
				a.batchRow(c, i, it)
			}
		})
	})
}

func (a *app) batchRow(c *ui.Context, i int, it *batchItem) {
	row := ui.Row(c.Key(fmt.Sprintf("batch-%d-%s", i, it.name))).Height(56).
		Padding(6, 8).Gap(10).Radius(8)
	bg := ui.Transparent
	if i == a.batchSel {
		bg = a.pal.accent.Alpha(0.12)
	} else if row.Hovered() {
		bg = a.pal.hover
	}
	row.Background(bg)
	row.OnClick(func() {
		a.batchSel = i
		a.redraw()
	})
	row.Children(func() {
		ui.Image(c, it.src).Size(44, 44).Fit(ui.Contain).Radius(6)
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, it.name).FontSize(12).TextColor(a.pal.text).SingleLine()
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
			ui.Text(c, status).FontSize(10).TextColor(color).SingleLine()
		})
		iconButton(c, a.pal, iconX, 12, i18n.Tf("Remove %s", it.name), func() {
			a.removeBatch(i)
		})
	})
}

func (a *app) batchDetail(c *ui.Context, it *batchItem) {
	ui.Row(c).Height(30).Gap(8).Children(func() {
		ui.Text(c, it.name).FontSize(12).FontWeight(600).TextColor(a.pal.text).
			Grow(1).SingleLine()
		copyBtn := ui.Button(c, i18n.T("Copy")).OnClick(func() { a.copyText(it.text) })
		copyBtn.Disabled(it.text == "")
	})
	if it.err != "" {
		ui.Text(c, it.err).FontSize(12).TextColor(a.pal.danger)
		return
	}
	if it.text == "" {
		message := i18n.T("Not recognized yet.")
		if a.batchBusy {
			message = i18n.T("Recognizing…")
		}
		ui.Text(c, message).FontSize(12).TextColor(a.pal.faint)
		return
	}
	ui.TextArea(c.Key("batch-text"), &it.text).ReadOnly(true).Grow(1)
}
