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
	it := newBatchItem(p)
	a.batch.Update(func(list []*batchItem) []*batchItem {
		return append(append([]*batchItem(nil), list...), it)
	})
	if a.batchSel.Peek() < 0 {
		a.batchSel.Set(len(a.batch.Peek()) - 1)
	}
}

func (a *app) batchIndexOf(it *batchItem) int {
	for i, v := range a.batch.Peek() {
		if v == it {
			return i
		}
	}
	return -1
}

func (a *app) removeBatchAt(i int) {
	list := a.batch.Peek()
	if i < 0 || i >= len(list) {
		return
	}
	next := append(append([]*batchItem(nil), list[:i]...), list[i+1:]...)
	a.batch.Set(next)
	sel := a.batchSel.Peek()
	switch {
	case len(next) == 0:
		a.batchSel.Set(-1)
	case sel == i:
		a.batchSel.Set(min(i, len(next)-1))
	case sel > i:
		a.batchSel.Set(sel - 1)
	}
}

func (a *app) clearBatch() {
	a.batch.Set(nil)
	a.batchSel.Set(-1)
	a.batchBusy.Set(false)
	a.batchGen++
}

// runBatch recognizes the images in order, off the UI thread. Each result is
// posted as it comes; clearing the batch drops the rest.
func (a *app) runBatch() {
	list := a.batch.Peek()
	if a.batchBusy.Peek() || len(list) == 0 {
		return
	}
	a.batchGen++
	gen := a.batchGen
	a.batchBusy.Set(true)
	for _, it := range list {
		it.result = nil
		it.text = ""
		it.err = ""
		it.textSig.Set("")
		it.errSig.Set("")
	}
	items := append([]*batchItem(nil), list...)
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
					item.errSig.Set(item.err)
					return
				}
				item.result = r
				item.text = layout.Text(r, a.layoutMode())
				item.textSig.Set(item.text)
			})
		}
		a.post(func() {
			if gen != a.batchGen {
				return
			}
			a.batchBusy.Set(false)
		})
	}()
}

func (a *app) doneCount() int {
	n := 0
	for _, it := range a.batch.Peek() {
		if it.textSig.Get() != "" {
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
	a.copyText(batchText("txt", a.batch.Peek()))
}

func (a *app) exportBatch(kind string) {
	text := batchText(kind, a.batch.Peek())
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
	ui.SplitPercent(a.batchSplit, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16, 14, 14), s.Gap(10)).Children(func() {
			a.batchToolbar()
			a.batchList()
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(clrInner), s.Padding(14, 14, 14, 12), s.Gap(10)).
			Children(func() {
				a.batchDetail()
			})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

// selectedBatch is the batch's item the detail shows, or nil.
func (a *app) selectedBatch() *batchItem {
	i := a.batchSel.Get()
	list := a.batch.Peek()
	if i < 0 || i >= len(list) {
		return nil
	}
	return list[i]
}

func (a *app) batchToolbar() {
	ui.Row().Style(s.Height(34), s.Gap(8)).Children(func() {
		ui.PrimaryButton(i18n.T("Add Images…")).OnClick(a.addImagesDialog).
			Disabled(func() bool { return a.batchBusy.Get() })
		run := ui.PrimaryButton(i18n.T("Recognize All")).OnClick(a.runBatch)
		run.Disabled(func() bool { return len(a.batch.Get()) == 0 || a.batchBusy.Get() })
		ui.Button(i18n.T("Copy All")).OnClick(a.copyBatch).
			Disabled(func() bool { return a.doneCount() == 0 })
		ui.Button("TXT").OnClick(func() { a.exportBatch("txt") }).
			Disabled(func() bool { return a.doneCount() == 0 })
		ui.Button("MD").OnClick(func() { a.exportBatch("md") }).
			Disabled(func() bool { return a.doneCount() == 0 })
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string {
			return i18n.Tf("%d of %d done", a.doneCount(), len(a.batch.Get()))
		}).Style(s.FontSize(11), s.TextColor(clrFaint))
		ui.Show(func() bool { return len(a.batch.Get()) > 0 }, func() {
			iconButton(iconTrash, 15, i18n.T("Clear"), a.clearBatch)
		})
	})

	ui.Show(func() bool { return len(a.batch.Get()) == 0 }, func() {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconLayers).Style(s.Width(44), s.Height(44), s.TextColor(clrFaint))
			ui.Text(i18n.T("Add images to recognize them in a row.")).
				Style(s.FontSize(13), s.TextColor(clrMuted))
			ui.Text(i18n.T("Drop images on the window, or use Add Images.")).
				Style(s.FontSize(11), s.TextColor(clrFaint))
		})
	})
}

func (a *app) batchList() {
	ui.Show(func() bool { return len(a.batch.Get()) > 0 }, func() {
		ui.ScrollView().Key("batch-list").Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.For(a.batch, func(it *batchItem) *batchItem { return it }, func(it *batchItem) {
					a.batchRow(it)
				})
			})
		})
	})
}

func (a *app) batchRow(it *batchItem) {
	row := ui.Row().Key(it).Style(s.Height(56), s.Padding(6, 8), s.Gap(10), s.Radius(8),
		s.Hover(s.Background(clrHover)),
		s.Dynamic(func() s.Attr {
			if a.selectedBatch() == it {
				return s.Background(clrAccent.Alpha(0.12))
			}
			return s.Background(s.Transparent)
		}))
	row.OnClick(func() {
		a.batchSel.Set(a.batchIndexOf(it))
	})
	row.Children(func() {
		ui.Image(func() ui.ImageSource { return it.src }).Fit(ui.Contain).
			Style(s.Width(44), s.Height(44), s.Radius(6))
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text(it.name).Style(s.FontSize(12), s.TextColor(clrText), s.SingleLine(true))
			ui.Text(func() string {
				switch {
				case it.errSig.Get() != "":
					return it.errSig.Get()
				case it.textSig.Get() != "":
					return i18n.Tf("%d lines", len(it.result.Lines))
				case a.batchBusy.Get():
					return i18n.T("Waiting…")
				}
				return i18n.T("Pending")
			}).Style(s.FontSize(10), s.SingleLine(true), s.TextColor(func() s.Color {
				switch {
				case it.errSig.Get() != "":
					return clrDanger
				case it.textSig.Get() != "":
					return clrSuccess
				}
				return clrFaint
			}))
		})
		iconButton(iconX, 12, i18n.Tf("Remove %s", it.name), func() {
			a.removeBatchAt(a.batchIndexOf(it))
		})
	})
}

func (a *app) batchDetail() {
	ui.Show(func() bool { return a.selectedBatch() != nil }, func() {
		ui.DynamicOn(func() *batchItem { return a.selectedBatch() }, func(it *batchItem) {
			if it == nil {
				return
			}
			ui.Row().Style(s.Height(30), s.Gap(8)).Children(func() {
				ui.Text(it.name).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(clrText), s.Grow(1), s.SingleLine(true))
				ui.Button(i18n.T("Copy")).OnClick(func() { a.copyText(it.textSig.Peek()) }).
					Disabled(func() bool { return it.textSig.Get() == "" })
			})
			ui.Show(func() bool { return it.errSig.Get() != "" }, func() {
				ui.Text(it.errSig).Style(s.FontSize(12), s.TextColor(clrDanger))
			})
			ui.Show(func() bool { return it.textSig.Get() == "" }, func() {
				ui.Text(func() string {
					if a.batchBusy.Get() {
						return i18n.T("Recognizing…")
					}
					return i18n.T("Not recognized yet.")
				}).Style(s.FontSize(12), s.TextColor(clrFaint))
			})
			ui.Show(func() bool { return it.textSig.Get() != "" }, func() {
				ui.TextArea(it.textSig).Key("batch-text").ReadOnly(true).Style(s.Grow(1))
			})
		})
	}, func() {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(iconLayers).Style(s.Width(30), s.Height(30), s.TextColor(clrFaint))
			ui.Text(i18n.T("Select an image.")).Style(s.FontSize(12), s.TextColor(clrFaint))
		})
	})
}
