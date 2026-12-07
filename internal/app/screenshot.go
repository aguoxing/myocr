package app

import (
	"fmt"
	"math"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/capture"
	"myocr/internal/i18n"
)

// shot is a screenshot of a display, shown in an overlay to pick a region.
type shot struct {
	win     *mygo.Window
	img     *capture.Image
	src     ui.ImageSource
	restore bool // whether the main window showed before the screenshot

	rect           ui.Rect // where the overlay draws the image
	x0, y0, x1, y1 float32 // the drag, in the window's coordinates
	dragging       bool
}

// screenshotOCR takes a screenshot of the display under the cursor, and
// recognizes the region picked in its overlay.
func (a *app) screenshotOCR() {
	if !capture.Supported() {
		a.showToast(i18n.T("Screenshots are not supported here"))
		return
	}
	if a.shot != nil {
		return
	}
	restore := a.win != nil
	if a.win != nil && a.win.IsVisible() {
		a.win.Hide()
	}
	disp := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	go func() {
		img, _, err := capture.Monitor()
		if err != nil {
			a.post(func() {
				a.restoreMain(restore)
				a.showToast(err.Error())
			})
			return
		}
		png, err := img.PNG()
		if err != nil {
			a.post(func() {
				a.restoreMain(restore)
				a.showToast(err.Error())
			})
			return
		}
		a.post(func() { a.openShot(img, png, disp, restore) })
	}()
}

func (a *app) restoreMain(restore bool) {
	if restore && a.win != nil {
		a.win.Show()
		a.win.Focus()
	}
}

func (a *app) openShot(img *capture.Image, png []byte, disp mygo.Display, restore bool) {
	src, err := ui.DecodeImage(png)
	if err != nil {
		a.restoreMain(restore)
		a.showToast(err.Error())
		return
	}
	o := &shot{img: img, src: src, restore: restore}
	b := disp.Bounds
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "MyOCR",
		X:               b.X,
		Y:               b.Y,
		Width:           b.Width,
		Height:          b.Height,
		Frameless:       true,
		DisableResize:   true,
		DisableMove:     true,
		AlwaysOnTop:     true,
		SkipTaskbar:     true,
		AutoHideMenuBar: true,
		BackgroundColor: "#000000",
		Content:         ui.View(func() { a.shotView(o) }),
	})
	o.win = win
	a.shot = o
	win.OnClosed(func() {
		if a.shot == o {
			a.shot = nil
		}
		a.restoreMain(o.restore)
	})
	win.OnShow(func() { win.Focus() })
	win.Focus()
}

// shotView picks the screenshot's region: drag to select, Esc or the
// secondary button to give up.
func (a *app) shotView(o *shot) {
	el := ui.Box().Key("shot").Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorCrosshair))
	el.DrawOver(func(p *ui.Painter, r ui.Rect) { a.drawShot(p, o, r) })
	el.OnPointer(func(e ui.PointerEvent) {
		if a.shot != o {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			if e.Button != 0 {
				a.closeShot(o, false)
				return
			}
			o.x0, o.y0, o.x1, o.y1 = e.X, e.Y, e.X, e.Y
			o.dragging = true
			el.Repaint()
		case ui.PointerMove:
			if o.dragging {
				o.x1, o.y1 = e.X, e.Y
				el.Repaint()
			}
		case ui.PointerRelease:
			if o.dragging {
				a.closeShot(o, true)
			}
		case ui.PointerCancel:
			if o.dragging {
				a.closeShot(o, false)
			}
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() { a.closeShot(o, false) })
}

// closeShot closes the overlay, recognizing the selected region when commit
// asks and the selection holds anything.
func (a *app) closeShot(o *shot, commit bool) {
	if a.shot != o {
		return
	}
	a.shot = nil
	o.dragging = false
	var png []byte
	if commit {
		if sel, ok := o.selection(o.rect); ok {
			if px := o.pixelRect(sel); px.W >= 3 && px.H >= 3 {
				png, _ = o.img.Crop(px).PNG()
			}
		}
	}
	win := o.win
	a.post(func() {
		win.Close()
		if png != nil {
			a.adoptImage("Screenshot.png", png)
		}
	})
}

// selection is the dragged rectangle inside the image's box, clamped to it.
func (o *shot) selection(r ui.Rect) (ui.Rect, bool) {
	x0, x1 := min(o.x0, o.x1), max(o.x0, o.x1)
	y0, y1 := min(o.y0, o.y1), max(o.y0, o.y1)
	x0, y0 = max(x0, r.X), max(y0, r.Y)
	x1, y1 = min(x1, r.X+r.W), min(y1, r.Y+r.H)
	sel := ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	return sel, sel.W >= 2 && sel.H >= 2
}

// pixelRect maps the window's selection to the screenshot's pixels.
func (o *shot) pixelRect(sel ui.Rect) capture.Rect {
	r := o.rect
	if r.W <= 0 || r.H <= 0 || o.img.Width <= 0 || o.img.Height <= 0 {
		return capture.Rect{}
	}
	sx := float64(o.img.Width) / float64(r.W)
	sy := float64(o.img.Height) / float64(r.H)
	x := int(math.Round(float64(sel.X-r.X) * sx))
	y := int(math.Round(float64(sel.Y-r.Y) * sy))
	w := int(math.Round(float64(sel.W) * sx))
	h := int(math.Round(float64(sel.H) * sy))
	if w < 1 || h < 1 {
		return capture.Rect{}
	}
	return capture.Rect{X: x, Y: y, W: w, H: h}
}

// drawShot paints the screenshot, dimmed outside the selection.
func (a *app) drawShot(p *ui.Painter, o *shot, r ui.Rect) {
	o.rect = r
	p.Image(o.src, r, ui.Cover)
	dim := s.RGBA(0, 0, 0, 0.45)
	sel, ok := o.selection(r)
	if !o.dragging || !ok {
		p.Fill(r, dim, 0)
		if !o.dragging {
			shotHint(p, r)
		}
		return
	}
	white := s.RGBA(255, 255, 255, 0.95)
	p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: sel.Y - r.Y}, dim, 0)
	p.Fill(ui.Rect{X: r.X, Y: sel.Y + sel.H, W: r.W, H: r.Y + r.H - (sel.Y + sel.H)}, dim, 0)
	p.Fill(ui.Rect{X: r.X, Y: sel.Y, W: sel.X - r.X, H: sel.H}, dim, 0)
	p.Fill(ui.Rect{X: sel.X + sel.W, Y: sel.Y, W: r.X + r.W - (sel.X + sel.W), H: sel.H}, dim, 0)
	accent := s.Hex("#2dd4bf")
	p.Line(sel.X, sel.Y, sel.X+sel.W, sel.Y, 1.5, accent)
	p.Line(sel.X+sel.W, sel.Y, sel.X+sel.W, sel.Y+sel.H, 1.5, accent)
	p.Line(sel.X+sel.W, sel.Y+sel.H, sel.X, sel.Y+sel.H, 1.5, accent)
	p.Line(sel.X, sel.Y+sel.H, sel.X, sel.Y, 1.5, accent)

	px := o.pixelRect(sel)
	label := fmt.Sprintf("%d × %d", px.W, px.H)
	laid := ui.ShapeText(label, s.FontSize(12), 0)
	w := shotTextWidth(label) + 16
	y := sel.Y - 24
	if y < r.Y {
		y = sel.Y + sel.H + 6
	}
	p.Fill(ui.Rect{X: sel.X, Y: y, W: w, H: 20}, s.RGBA(0, 0, 0, 0.65), 4)
	p.Text(laid, sel.X+8, y+2, white)
}

func shotHint(p *ui.Painter, r ui.Rect) {
	msg := i18n.T("Drag to select a region. Esc cancels.")
	laid := ui.ShapeText(msg, s.FontSize(13), 0)
	w := shotTextWidth(msg) + 28
	x := r.X + (r.W-w)/2
	y := r.Y + 36
	p.Fill(ui.Rect{X: x, Y: y, W: w, H: 32}, s.RGBA(0, 0, 0, 0.62), 8)
	p.Text(laid, x+14, y+7, s.RGBA(255, 255, 255, 0.92))
}

// shotTextWidth estimates a text's width at 12 to 13 pixels.
func shotTextWidth(s string) float32 {
	w := float32(0)
	for _, r := range s {
		if r < 0x2E80 {
			w += 7
		} else {
			w += 13
		}
	}
	return w
}
