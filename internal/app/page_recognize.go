package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"myocr/internal/capture"
	"myocr/internal/i18n"
)

func (a *app) recognizeView(c *ui.Context) {
	ui.SplitPercent(c, &a.split, func() {
		ui.Column(c).Fill().Padding(14, 16, 14, 14).Gap(10).Children(func() {
			a.previewPane(c)
		})
	}, func() {
		ui.Column(c).Fill().Background(a.pal.inner).Padding(14, 14, 14, 12).Gap(10).
			Children(func() {
				a.resultPane(c)
			})
	}).Fill()
}

func (a *app) previewPane(c *ui.Context) {
	ui.Row(c).Height(34).Gap(8).Children(func() {
		ui.PrimaryButton(c, i18n.T("Open Image…")).OnClick(a.openImageDialog)
		ui.Button(c, i18n.T("Paste Image")).OnClick(a.pasteImage)
		if capture.Supported() {
			ui.Button(c, i18n.T("Screenshot")).OnClick(a.screenshotOCR)
		}
		if a.img != nil {
			iconButton(c, a.pal, iconTrash, 15, i18n.T("Clear"), a.clearPreview)
		}
		ui.Box(c).Grow(1)
		if a.img != nil {
			ui.Text(c, fmt.Sprintf("%s · %d × %d", a.img.name, a.img.img.Width, a.img.img.Height)).
				FontSize(11).TextColor(a.pal.faint).MaxWidth(360).SingleLine()
		}
		b := ui.PrimaryButton(c, i18n.T("Recognize")).OnClick(a.recognize)
		b.Disabled(a.img == nil || a.busy)
	})

	if a.errText != "" {
		ui.Text(c, a.errText).FontSize(12).TextColor(a.pal.danger).SingleLine()
	}

	card := ui.Box(c.Key("preview")).Grow(1).Background(a.pal.card).Radius(10)
	if a.img == nil {
		card.Children(func() {
			ui.Column(c).Fill().Center().Gap(8).Children(func() {
				ui.Icon(c, iconImage).Size(44, 44).TextColor(a.pal.faint)
				ui.Text(c, i18n.T("Drop an image here, or open one.")).
					FontSize(13).TextColor(a.pal.muted)
				ui.Text(c, i18n.T("PNG, JPEG, BMP, GIF or WebP")).FontSize(11).TextColor(a.pal.faint)
			})
		})
		return
	}

	// The card takes the pointer, as the empty image box under it does
	// not: drag pans the zoomed image, and a double click toggles fit and
	// actual size.
	canPan := a.zoom > 0 && a.fitScale > 0 && a.zoom > a.fitScale
	cursor := ui.CursorDefault
	if canPan {
		cursor = ui.CursorGrab
		if card.Pressed() {
			cursor = ui.CursorGrabbing
		}
	}
	card.Cursor(cursor)
	if dx, dy, ok := card.Dragged(); ok && canPan {
		a.panX += dx
		a.panY += dy
	}
	if card.DoubleClicked() {
		if a.zoom == 0 {
			a.zoom = 1
		} else {
			a.zoom, a.panX, a.panY = 0, 0, 0
		}
		a.redraw()
	}
	card.Children(func() {
		inner := ui.Box(c).Grow(1)
		inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 10, func() { a.drawPreview(p, r) })
		})
	})
	a.zoomPill(c, card)
}

// zoomPill floats the Umi-ish zoom controls over the top of the image.
func (a *app) zoomPill(c *ui.Context, card ui.Element) {
	percent := "—"
	if a.fitScale > 0 {
		s := a.zoom
		if s == 0 {
			s = a.fitScale
		}
		percent = fmt.Sprintf("%.0f%%", s*100)
	}
	ui.Overlay(c, func() {
		pill := ui.Row(c).AttachTo(card, ui.AnchorTop, ui.AnchorTop).Margin(10, 0, 0, 0).
			Height(32).Padding(3).Gap(2).Radius(999).Background(a.pal.card).
			Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.18))
		pill.Children(func() {
			iconButton(c, a.pal, iconZoomOut, 14, i18n.T("Zoom Out"), a.zoomOut)
			pct := ui.ButtonBase(c).Height(26).PaddingX(7).Radius(999).
				Label(i18n.Tf("Zoom: %s", percent)).
				Tooltip(i18n.T("Fit to window"))
			if pct.Hovered() {
				pct.Background(a.pal.hover)
			}
			if pct.Pressed() {
				pct.Background(a.pal.press)
			}
			pct.Children(func() {
				ui.Text(c, percent).FontSize(11).TextColor(a.pal.text)
			})
			pct.OnClick(a.zoomFit)
			iconButton(c, a.pal, iconZoomIn, 14, i18n.T("Zoom In"), a.zoomIn)
		})
	})
}

// zoomBase is the scale zoom steps start from: the fit scale until the
// user zooms, which is positive by the time the pill exists.
func (a *app) zoomBase() float32 {
	if a.zoom > 0 {
		return a.zoom
	}
	return a.fitScale
}

func (a *app) zoomIn()  { a.setZoom(a.zoomBase() * 1.25) }
func (a *app) zoomOut() { a.setZoom(a.zoomBase() / 1.25) }

func (a *app) setZoom(s float32) {
	if a.img == nil || a.fitScale <= 0 {
		return
	}
	limit := max(float32(8), a.fitScale*4)
	s = min(max(s, 0.02), limit)
	if s == a.zoom {
		return
	}
	a.zoom = s
	a.redraw()
}

func (a *app) zoomFit() {
	if a.img == nil {
		return
	}
	a.zoom, a.panX, a.panY = 0, 0, 0
	a.redraw()
}

// drawPreview paints the image centered, at the fit scale until zoomed,
// and the recognized lines over it.
func (a *app) drawPreview(p *ui.Painter, r ui.Rect) {
	if a.img == nil || a.imgSource == nil {
		return
	}
	iw, ih := float32(a.img.img.Width), float32(a.img.img.Height)
	if iw <= 0 || ih <= 0 {
		return
	}
	fit := min(r.W/iw, r.H/ih)
	a.fitScale = fit
	scale := a.zoom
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
	p.Image(a.imgSource, ui.Rect{X: x0, Y: y0, W: w, H: h}, ui.FillBox)
	a.drawBoxes(p, x0, y0, scale)
}

// drawBoxes outlines the recognized lines over the image drawn at
// (x0, y0) with scale.
func (a *app) drawBoxes(p *ui.Painter, x0, y0, scale float32) {
	if a.result == nil || a.img == nil {
		return
	}
	if a.img.img.Width <= 0 || a.img.img.Height <= 0 {
		return
	}
	for i, line := range a.result.Lines {
		corners := line.Corners()
		color := a.pal.accent.Alpha(0.8)
		width := float32(1.2)
		if i == a.selected {
			color = a.pal.accent
			width = 2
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
	a.img = nil
	a.imgSource = nil
	a.result = nil
	a.resultText = ""
	a.selected = -1
	a.errText = ""
	a.busy = false
	a.zoom, a.panX, a.panY, a.fitScale = 0, 0, 0, 0
	a.jobGen++
	a.redraw()
}

func (a *app) resultPane(c *ui.Context) {
	ui.Row(c).Height(30).Gap(8).Children(func() {
		title := i18n.T("Results")
		if a.result != nil {
			title = i18n.Tf("%d lines", len(a.result.Lines))
		}
		ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(a.pal.text).SingleLine()
		if a.result != nil {
			ui.Text(c, formatMS(a.result.Timing.TotalMS)).
				FontSize(11).TextColor(a.pal.faint)
		}
		ui.Box(c).Grow(1)
		copyBtn := ui.Button(c, i18n.T("Copy")).OnClick(a.copyResultText)
		copyBtn.Disabled(a.resultText == "")
		ui.Button(c, "TXT").OnClick(func() { a.exportResult("txt") }).Disabled(a.result == nil)
		ui.Button(c, "MD").OnClick(func() { a.exportResult("md") }).Disabled(a.result == nil)
		ui.Button(c, "JSON").OnClick(func() { a.exportResult("json") }).Disabled(a.result == nil)
	})

	if a.result == nil {
		ui.Column(c).Grow(1).Center().Gap(6).Children(func() {
			message := i18n.T("Open an image to recognize its text.")
			if a.busy {
				message = i18n.T("Recognizing…")
			}
			ui.Text(c, message).FontSize(12).TextColor(a.pal.faint)
		})
		return
	}

	ui.Segmented(c.Key("result-tab"), &a.resultTab, i18n.T("Lines"), i18n.T("Text"))
	if a.resultTab == 1 {
		ui.TextArea(c.Key("result-text"), &a.resultText).ReadOnly(true).Grow(1)
		return
	}

	if len(a.result.Lines) == 0 {
		ui.Text(c, i18n.T("No text found.")).FontSize(12).TextColor(a.pal.faint).Padding(4, 0, 0, 0)
		return
	}
	ui.Scroll(c.Key("result-lines")).Grow(1).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			for i, line := range a.result.Lines {
				a.resultRow(c, i, line.Text, line.Score)
			}
		})
	})
}

func (a *app) resultRow(c *ui.Context, i int, text string, score float64) {
	row := ui.Row(c.Key(fmt.Sprintf("line-%d", i))).Padding(6, 8).Gap(8).Radius(6)
	bg := ui.Transparent
	if i == a.selected {
		bg = a.pal.accent.Alpha(0.14)
	} else if row.Hovered() {
		bg = a.pal.hover
	}
	row.Background(bg)
	row.OnClick(func() {
		if a.selected == i {
			a.selected = -1
		} else {
			a.selected = i
		}
		a.redraw()
	})
	row.Children(func() {
		ui.Text(c, fmt.Sprint(i+1)).FontSize(10).Width(22).TextColor(a.pal.faint)
		ui.Text(c, text).FontSize(12).TextColor(a.pal.text).Grow(1).SingleLine()
		ui.Text(c, fmt.Sprintf("%.0f%%", score*100)).FontSize(10).TextColor(a.pal.faint)
	})
}

// formatMS shows a duration in ms until it passes a second, then in s.
func formatMS(ms float64) string {
	if ms >= 1000 {
		return fmt.Sprintf("%.1f s", ms/1000)
	}
	return fmt.Sprintf("%.0f ms", ms)
}
