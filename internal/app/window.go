package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *app) newMainWindow() *mygo.Window {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "MyOCR",
		Width:           1280,
		Height:          820,
		MinWidth:        980,
		MinHeight:       640,
		StateKey:        "main",
		TitleBarStyle:   mygo.TitleBarHidden,
		TitleBarHeight:  40,
		BackgroundColor: "light-dark(#ffffff, #161719)",
		Content:         ui.View(a.view),
		Hidden:          a.settings.Tray && mygo.App.WasOpenedAtLogin(),
	})
	if a.icon != nil {
		_ = win.SetIcon(a.icon)
	}
	win.OnFileDrop(func(e *mygo.FileDropEvent) { a.dropPaths(e.Paths) })
	// With a tray icon, closing the main window leaves the app running
	// there, as long as the settings ask for it.
	win.OnClose(func(e *mygo.CloseEvent) {
		if a.tray != nil && a.settings.CloseToTray {
			e.PreventDefault()
			win.Hide()
		}
	})
	return win
}

// openPrefs shows the settings window, making it anew after it was closed.
func (a *app) openPrefs() {
	if a.prefs == nil {
		x, y := centerOver(a.win, 900, 640)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Settings",
			Width:           900,
			Height:          640,
			MinWidth:        740,
			MinHeight:       500,
			X:               x,
			Y:               y,
			DisableMaximize: true,
			Parent:          a.win,
			StateKey:        "settings",
			TitleBarStyle:   mygo.TitleBarHidden,
			TitleBarHeight:  40,
			BackgroundColor: "light-dark(#ffffff, #161719)",
			Content:         ui.View(a.prefsView),
		})
		win.OnClosed(func() { a.prefs = nil })
		a.prefs = win
	}
	a.prefs.Show()
	a.prefs.Focus()
}

// openAbout shows the small about window, centered over the main one.
func (a *app) openAbout() {
	if a.about == nil {
		x, y := centerOver(a.win, 460, 600)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "About MyOCR",
			Width:           460,
			Height:          600,
			X:               x,
			Y:               y,
			DisableResize:   true,
			DisableMinimize: true,
			DisableMaximize: true,
			Parent:          a.win,
			TitleBarStyle:   mygo.TitleBarHidden,
			TitleBarHeight:  40,
			BackgroundColor: "light-dark(#ffffff, #161719)",
			Content:         ui.View(a.aboutWindowView),
		})
		win.OnClosed(func() { a.about = nil })
		a.about = win
	}
	a.about.Show()
	a.about.Focus()
}

// centerOver places a child window of w by size, centered over it.
func centerOver(w *mygo.Window, width, height int) (x, y int) {
	if w == nil {
		return 0, 0
	}
	r := w.Bounds()
	return r.X + (r.Width-width)/2, r.Y + (r.Height-height)/2
}
