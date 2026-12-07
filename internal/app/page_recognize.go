package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/capture"
	"myocr/internal/i18n"
	"myocr/internal/ocr"
)

func (a *app) recognizeView() {
	ui.SplitPercent(a.split, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16, 14, 14), s.Gap(10)).Children(func() {
			a.previewPane()
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(clrInner), s.Padding(14, 14, 14, 12), s.Gap(10)).
			Children(func() {
				a.resultPane()
			})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *app) previewPane() {
	ui.Row().Style(s.Height(34), s.Gap(8)).Children(func() {
		ui.PrimaryButton(i18n.T("Open Image…")).OnClick(a.openImageDialog)
		ui.Button(i18n.T("Paste Image")).OnClick(a.pasteImage)
		if capture.Supported() {
			ui.Button(i18n.T("Screenshot")).OnClick(a.screenshotOCR)
		}
		ui.Show(func() bool { return a.img.Get() != nil }, func() {
			iconButton(iconTrash, 15, i18n.T("Clear"), a.clearPreview)
		})
		ui.Box().Style(s.Grow(1))
		ui.Show(func() bool { return a.img.Get() != nil }, func() {
			ui.Text(func() string {
				img := a.img.Get()
				if img == nil {
					return ""
				}
				return fmt.Sprintf("%s · %d × %d", img.name, img.img.Width, img.img.Height)
			}).Style(s.FontSize(11), s.TextColor(clrFaint), s.MaxWidth(360), s.SingleLine(true))
		})
		b := ui.PrimaryButton(i18n.T("Recognize")).OnClick(a.recognize)
		b.Disabled(func() bool { return a.img.Get() == nil || a.busy.Get() })
	})

	ui.Show(func() bool { return a.errText.Get() != "" }, func() {
		ui.Text(a.errText).Style(s.FontSize(12), s.TextColor(clrDanger), s.SingleLine(true))
	})

	ui.DynamicOn(func() *picture { return a.img.Get() }, func(p *picture) {
		a.previewArea(p)
	})
}

// previewArea is the image's card: the empty one until an image opens, then
// the image itself, panned and zoomed, with the lines recognized over it.
func (a *app) previewArea(p *picture) {
	card := ui.Box().Key("preview").Style(s.Grow(1), s.Background(clrCard), s.Radius(10))
	if p == nil {
		card.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(iconImage).Style(s.Width(44), s.Height(44), s.TextColor(clrFaint))
				ui.Text(i18n.T("Drop an image here, or open one.")).
					Style(s.FontSize(13), s.TextColor(clrMuted))
				ui.Text(i18n.T("PNG, JPEG, BMP, GIF or WebP")).Style(s.FontSize(11), s.TextColor(clrFaint))
			})
		})
		return
	}

	// The card takes the pointer: drag pans the zoomed image, and a double
	// click toggles fit and actual size.
	card.Style(s.Cursor(func() s.CursorShape {
		if a.zoom.Get() == 0 {
			return s.CursorDefault
		}
		if a.panning.Get() {
			return s.CursorGrabbing
		}
		return s.CursorGrab
	}))
	card.OnPointer(a.previewPointer)
	card.Children(func() {
		anchor := ui.Box().Style(s.Width(s.Fill), s.Height(0))
		inner := ui.Box().Style(s.Grow(1))
		// Repaint marks this box, not the card: the overlay is cached
		// with it, so a repaint of an ancestor leaves it as it was.
		inner.Ref(&a.previewEl)
		inner.DrawOver(func(paint *ui.Painter, r ui.Rect) {
			paint.Clip(r, 10, func() { a.drawPreview(paint, r, p) })
		})
		a.zoomPill(anchor)
	})
}

func (a *app) previewPointer(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		if ev.Clicks >= 2 {
			if a.zoom.Peek() == 0 {
				a.setZoom(1)
			} else {
				a.zoomFit()
			}
			return
		}
		a.panning.Set(true)
		a.dragX, a.dragY = ev.Window.X, ev.Window.Y
	case ui.PointerMove:
		dx, dy := ev.Window.X-a.dragX, ev.Window.Y-a.dragY
		a.dragX, a.dragY = ev.Window.X, ev.Window.Y
		if a.zoom.Peek() > 0 {
			a.panX += dx
			a.panY += dy
			a.repaintPreview()
		}
	case ui.PointerRelease, ui.PointerCancel:
		a.panning.Set(false)
	}
}

func (a *app) repaintPreview() {
	a.previewEl.Repaint()
}

// zoomPill floats the Umi-ish zoom controls over the top of the image.
func (a *app) zoomPill(anchor ui.Element) {
	ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 8}, func(panel ui.Element) {
		pill := ui.Row().Style(s.Height(32), s.Padding(3), s.Gap(2), s.Radius(999), s.Background(clrCard),
			s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: s.RGBA(0, 0, 0, 0.18)}))
		pill.Children(func() {
			iconButton(iconZoomOut, 14, i18n.T("Zoom Out"), a.zoomOut)
			pct := ui.ButtonBase().
				Style(s.Height(26), s.Padding(0, 7, 0, 7), s.Radius(999),
					s.Hover(s.Background(clrHover)), s.Pressed(s.Background(clrPress))).
				Label(func() string { return i18n.Tf("Zoom: %s", a.zoomPercent()) }).
				Tooltip(i18n.T("Fit to window"))
			pct.Children(func() {
				ui.Text(func() string { return a.zoomPercent() }).Style(s.FontSize(11), s.TextColor(clrText))
			})
			pct.OnClick(a.zoomFit)
			iconButton(iconZoomIn, 14, i18n.T("Zoom In"), a.zoomIn)
		})
	})
}

// zoomPercent is the preview's scale, as the pill shows it.
func (a *app) zoomPercent() string {
	fit := a.fitScale
	if fit <= 0 {
		return "—"
	}
	z := a.zoom.Get()
	if z == 0 {
		z = fit
	}
	return fmt.Sprintf("%.0f%%", z*100)
}

// zoomBase is the scale zoom steps start from: the fit scale until the
// user zooms, which is positive by the time the pill exists.
func (a *app) zoomBase() float32 {
	if z := a.zoom.Peek(); z > 0 {
		return z
	}
	return a.fitScale
}

func (a *app) zoomIn()  { a.setZoom(a.zoomBase() * 1.25) }
func (a *app) zoomOut() { a.setZoom(a.zoomBase() / 1.25) }

func (a *app) setZoom(v float32) {
	if a.img.Peek() == nil || a.fitScale <= 0 {
		return
	}
	limit := max(float32(8), a.fitScale*4)
	v = min(max(v, 0.02), limit)
	if v == a.zoom.Peek() {
		return
	}
	a.zoom.Set(v)
	a.repaintPreview()
}

func (a *app) zoomFit() {
	if a.img.Peek() == nil {
		return
	}
	a.zoom.Set(0)
	a.panX, a.panY = 0, 0
	a.repaintPreview()
}

// drawPreview paints the image centered, at the fit scale until zoomed,
// and the recognized lines over it.
func (a *app) drawPreview(p *ui.Painter, r ui.Rect, pic *picture) {
	if pic == nil || a.imgSrc == nil {
		return
	}
	iw, ih := float32(pic.img.Width), float32(pic.img.Height)
	if iw <= 0 || ih <= 0 {
		return
	}
	fit := min(r.W/iw, r.H/ih)
	a.fitScale = fit
	scale := a.zoom.Peek()
	if scale == 0 {
		scale = fit
	} else {
		scale = min(max(scale, 0.02), max(float32(8), fit*4))
	}
	w, h := iw*scale, ih*scale
	x0 := r.X + (r.W-w)/2 + a.panX
	y0 := r.Y + (r.H-h)/2 + a.panY
	if w <= r.W {
		a.panX = 0
		x0 = r.X + (r.W-w)/2
	} else {
		x0 = min(max(x0, r.X+r.W-w), r.X)
		a.panX = x0 - (r.X + (r.W-w)/2)
	}
	if h <= r.H {
		a.panY = 0
		y0 = r.Y + (r.H-h)/2
	} else {
		y0 = min(max(y0, r.Y+r.H-h), r.Y)
		a.panY = y0 - (r.Y + (r.H-h)/2)
	}
	p.Image(a.imgSrc, ui.Rect{X: x0, Y: y0, W: w, H: h}, ui.FillBox)
	a.drawBoxes(p, x0, y0, scale)
}

// drawBoxes outlines the recognized lines over the image drawn at
// (x0, y0) with scale.
func (a *app) drawBoxes(p *ui.Painter, x0, y0, scale float32) {
	r := a.result.Peek()
	img := a.img.Peek()
	if r == nil || img == nil {
		return
	}
	if img.img.Width <= 0 || img.img.Height <= 0 {
		return
	}
	sel := a.selected.Peek()
	for i, line := range r.Lines {
		corners := line.Corners()
		color := clrAccent.Alpha(0.6)
		width := float32(1.2)
		if i == sel {
			color = clrAccent
			width = 2.4
			path := &ui.Path{}
			for j := 0; j < 4; j++ {
				x, y := x0+corners[j].X*scale, y0+corners[j].Y*scale
				if j == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
			p.FillPath(path.Close(), clrAccent.Alpha(0.2))
		}
		for j := 0; j < 4; j++ {
			from, to := corners[j], corners[(j+1)%4]
			p.Line(
				x0+from.X*scale, y0+from.Y*scale,
				x0+to.X*scale, y0+to.Y*scale,
				width, color,
			)
		}
	}
}

func (a *app) clearPreview() {
	a.img.Set(nil)
	a.imgSrc = nil
	a.result.Set(nil)
	a.resultText.Set("")
	a.selected.Set(-1)
	a.errText.Set("")
	a.busy.Set(false)
	a.zoom.Set(0)
	a.panX, a.panY, a.fitScale = 0, 0, 0
	a.jobGen++
}

func (a *app) resultPane() {
	ui.Row().Style(s.Height(30), s.Gap(8)).Children(func() {
		ui.Text(func() string {
			if r := a.result.Get(); r != nil {
				return i18n.Tf("%d lines", len(r.Lines))
			}
			return i18n.T("Results")
		}).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(clrText), s.SingleLine(true))
		ui.Show(func() bool { return a.result.Get() != nil }, func() {
			ui.Text(func() string {
				if r := a.result.Get(); r != nil {
					return formatMS(r.Timing.TotalMS)
				}
				return ""
			}).Style(s.FontSize(11), s.TextColor(clrFaint))
		})
		ui.Box().Style(s.Grow(1))
		ui.Button(i18n.T("Copy")).OnClick(a.copyResultText).
			Disabled(func() bool { return a.resultText.Get() == "" })
		ui.Button("TXT").OnClick(func() { a.exportResult("txt") }).
			Disabled(func() bool { return a.result.Get() == nil })
		ui.Button("MD").OnClick(func() { a.exportResult("md") }).
			Disabled(func() bool { return a.result.Get() == nil })
		ui.Button("JSON").OnClick(func() { a.exportResult("json") }).
			Disabled(func() bool { return a.result.Get() == nil })
	})

	ui.Show(func() bool { return a.result.Get() == nil }, func() {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
			ui.Text(func() string {
				if a.busy.Get() {
					return i18n.T("Recognizing…")
				}
				return i18n.T("Open an image to recognize its text.")
			}).Style(s.FontSize(12), s.TextColor(clrFaint))
		})
	}, func() {
		ui.DynamicOn(func() *ocr.Result { return a.result.Get() }, func(r *ocr.Result) {
			if r != nil {
				a.resultBody(r)
			}
		})
	})
}

func (a *app) resultBody(r *ocr.Result) {
	ui.Segmented(a.resultTab, i18n.T("Lines"), i18n.T("Text")).Key("result-tab")
	ui.DynamicOn(func() int { return a.resultTab.Get() }, func(tab int) {
		if tab == 1 {
			ui.TextArea(a.resultText).Key("result-text").ReadOnly(true).Style(s.Grow(1))
			return
		}
		if len(r.Lines) == 0 {
			ui.Text(i18n.T("No text found.")).Style(s.FontSize(12), s.TextColor(clrFaint), s.Padding(4, 0, 0, 0))
			return
		}
		ui.ScrollView().Key("result-lines").Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				for i, line := range r.Lines {
					a.resultRow(i, line.Text, line.Score)
				}
			})
		})
	})
}

func (a *app) resultRow(i int, text string, score float64) {
	row := ui.Row().Key(fmt.Sprintf("line-%d", i)).Style(s.Padding(6, 8), s.Gap(8), s.Radius(6),
		s.Hover(s.Background(clrHover)),
		s.Dynamic(func() s.Attr {
			if a.selected.Get() == i {
				return s.Background(clrAccent.Alpha(0.14))
			}
			return s.Background(s.Transparent)
		}))
	row.OnClick(func() {
		if a.selected.Peek() == i {
			a.selected.Set(-1)
		} else {
			a.selected.Set(i)
		}
		a.repaintPreview()
	})
	row.Children(func() {
		ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(10), s.Width(22), s.TextColor(clrFaint))
		ui.Text(text).Style(s.FontSize(12), s.TextColor(clrText), s.Grow(1), s.SingleLine(true))
		ui.Textf("%.0f%%", score*100).Style(s.FontSize(10), s.TextColor(clrFaint))
		copyBtn := ui.ButtonBase().
			Style(s.Width(22), s.Height(22), s.Radius(5), s.TextColor(clrFaint),
				s.Hover(s.Background(clrHover), s.TextColor(clrText)),
				s.Pressed(s.Background(clrPress))).
			Label(i18n.T("Copy line"))
		copyBtn.Children(func() { ui.Icon(iconCopy).Style(s.Width(12), s.Height(12)) })
		copyBtn.OnClick(func() { a.copyText(text) })
	})
}

// formatMS shows a duration in ms until it passes a second, then in s.
func formatMS(ms float64) string {
	if ms >= 1000 {
		return fmt.Sprintf("%.1f s", ms/1000)
	}
	return fmt.Sprintf("%.0f ms", ms)
}
