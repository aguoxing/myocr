package app

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/capture"
	"myocr/internal/i18n"
)

func (a *app) recognizeView() {
	// TODO(mygo 1.0): ui.SplitPercent takes a signal in 1.0, not a pointer: keep a.split in a *ui.Signal and pass it
	ui.SplitPercent(&a.split, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(14, 16, 14, 14), style.Gap(10)).Children(func() {
			a.previewPane()
		})
	}, func() {
		// TODO(mygo 1.0): .Background(a.pal.inner) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(a.pal.inner), style.Padding(14, 14, 14, 12), style.Gap(10)).
			Children(func() {
				a.resultPane()
			})
	}).Style(style.Width(style.Fill), style.Height(style.Fill))
}

func (a *app) previewPane() {
	ui.Row().Style(style.Height(34), style.Gap(8)).Children(func() {
		ui.PrimaryButton(i18n.T("Open Image…")).OnClick(a.openImageDialog)
		ui.Button(i18n.T("Paste Image")).OnClick(a.pasteImage)
		if capture.Supported() {
			ui.Button(i18n.T("Screenshot")).OnClick(a.screenshotOCR)
		}
		if a.img != nil {
			iconButton(a.pal, iconTrash, 15, i18n.T("Clear"), a.clearPreview)
		}
		ui.Box().Style(style.Grow(1))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.img != nil {
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%s · %d × %d", a.img.name, a.img.img.Width, a.img.img.Height).
				Style(style.FontSize(11), style.TextColor(a.pal.faint), style.MaxWidth(360), style.SingleLine(true))
		}
		b := ui.PrimaryButton(i18n.T("Recognize")).OnClick(a.recognize)
		b.Disabled(a.img == nil || a.busy)
	})

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.errText != "" {
		// TODO(mygo 1.0): .TextColor(a.pal.danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(a.errText).Style(style.FontSize(12), style.TextColor(a.pal.danger), style.SingleLine(true))
	}

	// TODO(mygo 1.0): .Background(a.pal.card) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	card := ui.Box().Key("preview").Style(style.Grow(1), style.Background(a.pal.card), style.Radius(10))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.img == nil {
		card.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(iconImage).Size(44, 44).Style(style.TextColor(a.pal.faint))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(i18n.T("Drop an image here, or open one.")).
					Style(style.FontSize(13), style.TextColor(a.pal.muted))
				// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(i18n.T("PNG, JPEG, BMP, GIF or WebP")).Style(style.FontSize(11), style.TextColor(a.pal.faint))
			})
		})
		return
	}

	// The card takes the pointer, as the empty image box under it does
	// not: drag pans the zoomed image, and a double click toggles fit and
	// actual size.
	canPan := a.zoom > 0 && a.fitScale > 0 && a.zoom > a.fitScale
	cursor := style.CursorDefault
	if canPan {
		cursor = style.CursorGrab
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		if card.Pressed() {
			cursor = style.CursorGrabbing
		}
	}
	// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
	card.Cursor(cursor)
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, dy, ok := card.Dragged(); ok && canPan {
		a.panX += dx
		a.panY += dy
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if card.DoubleClicked() {
		if a.zoom == 0 {
			a.zoom = 1
		} else {
			a.zoom, a.panX, a.panY = 0, 0, 0
		}
		a.redraw()
	}
	card.Children(func() {
		inner := ui.Box().Style(style.Grow(1))
		inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 10, func() { a.drawPreview(p, r) })
		})
	})
	a.zoomPill(card)
}

// zoomPill floats the Umi-ish zoom controls over the top of the image.
func (a *app) zoomPill(card ui.Element) {
	percent := "—"
	if a.fitScale > 0 {
		s := a.zoom
		if s == 0 {
			s = a.fitScale
		}
		percent = fmt.Sprintf("%.0f%%", s*100)
	}
	ui.Overlay(func() {
		// TODO(mygo 1.0): .Background(a.pal.card) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
		pill := ui.Row().AttachTo(card, style.AnchorTop, style.AnchorTop).Style(style.Margin(10, 0, 0, 0), style.Height(32), style.Padding(3), style.Gap(2), style.Radius(999), style.Background(a.pal.card), style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: style.RGBA(0, 0, 0, 0.18)}))
		pill.Children(func() {
			iconButton(a.pal, iconZoomOut, 14, i18n.T("Zoom Out"), a.zoomOut)
			pct := ui.ButtonBase().Style(style.Height(26), style.Padding(0, 7, 0, 7), style.Radius(999)).
				Label(i18n.Tf("Zoom: %s", percent)).
				Tooltip(i18n.T("Fit to window"))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if pct.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				pct.Background(a.pal.hover)
			}
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			if pct.Pressed() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				pct.Background(a.pal.press)
			}
			pct.Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(percent).Style(style.FontSize(11), style.TextColor(a.pal.text))
			})
			pct.OnClick(a.zoomFit)
			iconButton(a.pal, iconZoomIn, 14, i18n.T("Zoom In"), a.zoomIn)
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

func (a *app) resultPane() {
	ui.Row().Style(style.Height(30), style.Gap(8)).Children(func() {
		title := i18n.T("Results")
		if a.result != nil {
			title = i18n.Tf("%d lines", len(a.result.Lines))
		}
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(a.pal.text), style.SingleLine(true))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.result != nil {
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(formatMS(a.result.Timing.TotalMS)).
				Style(style.FontSize(11), style.TextColor(a.pal.faint))
		}
		ui.Box().Style(style.Grow(1))
		copyBtn := ui.Button(i18n.T("Copy")).OnClick(a.copyResultText)
		copyBtn.Disabled(a.resultText == "")
		ui.Button("TXT").OnClick(func() { a.exportResult("txt") }).Disabled(a.result == nil)
		ui.Button("MD").OnClick(func() { a.exportResult("md") }).Disabled(a.result == nil)
		ui.Button("JSON").OnClick(func() { a.exportResult("json") }).Disabled(a.result == nil)
	})

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.result == nil {
		ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(6)).Children(func() {
			message := i18n.T("Open an image to recognize its text.")
			if a.busy {
				message = i18n.T("Recognizing…")
			}
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(message).Style(style.FontSize(12), style.TextColor(a.pal.faint))
		})
		return
	}

	// TODO(mygo 1.0): ui.Segmented takes a signal in 1.0, not a pointer: keep a.resultTab in a *ui.Signal and pass it
	ui.Segmented(&a.resultTab, i18n.T("Lines"), i18n.T("Text")).Key("result-tab")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.resultTab == 1 {
		// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep a.resultText in a *ui.Signal and pass it
		ui.TextArea(&a.resultText).Key("result-text").ReadOnly(true).Style(style.Grow(1))
		return
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(a.result.Lines) == 0 {
		// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("No text found.")).Style(style.FontSize(12), style.TextColor(a.pal.faint), style.Padding(4, 0, 0, 0))
		return
	}
	ui.ScrollView().Key("result-lines").Style(style.Grow(1)).Children(func() {
		ui.Column().Style(style.Gap(2)).Children(func() {
			for i, line := range a.result.Lines {
				a.resultRow(i, line.Text, line.Score)
			}
		})
	})
}

func (a *app) resultRow(i int, text string, score float64) {
	row := ui.Row().Key(fmt.Sprintf("line-%d", i)).Style(style.Padding(6, 8), style.Gap(8), style.Radius(6))
	bg := style.Transparent
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if i == a.selected {
		bg = a.pal.accent.Alpha(0.14)
	} else if row.Hovered() {
		bg = a.pal.hover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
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
		// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(fmt.Sprint(i+1)).Style(style.FontSize(10), style.Width(22), style.TextColor(a.pal.faint))
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(style.FontSize(12), style.TextColor(a.pal.text), style.Grow(1), style.SingleLine(true))
		// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%.0f%%", score*100).Style(style.FontSize(10), style.TextColor(a.pal.faint))
	})
}

// formatMS shows a duration in ms until it passes a second, then in s.
func formatMS(ms float64) string {
	if ms >= 1000 {
		return fmt.Sprintf("%.1f s", ms/1000)
	}
	return fmt.Sprintf("%.0f ms", ms)
}
