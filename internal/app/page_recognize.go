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

	inner := ui.Box(c).Grow(1).Children(func() {
		ui.Image(c, a.imgSource).Fit(ui.Contain).Fill()
	})
	inner.DrawOver(func(p *ui.Painter, r ui.Rect) { a.drawBoxes(p, r) })
}

// drawBoxes outlines the recognized lines over the image, which ui.Contain
// centers in r.
func (a *app) drawBoxes(p *ui.Painter, r ui.Rect) {
	if a.result == nil || a.img == nil {
		return
	}
	iw, ih := float32(a.img.img.Width), float32(a.img.img.Height)
	if iw <= 0 || ih <= 0 {
		return
	}
	scale := min(r.W/iw, r.H/ih)
	w, h := iw*scale, ih*scale
	x0, y0 := r.X+(r.W-w)/2, r.Y+(r.H-h)/2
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
			ui.Text(c, fmt.Sprintf("%.0f ms", a.result.Timing.TotalMS)).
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
