package app

import (
	"bytes"
	"image"
	"image/png"

	"github.com/egoist/mygo"
	"golang.org/x/image/draw"

	"myocr/internal/i18n"
)

// trayPNG is the app's icon as the notification area shows it.
func (a *app) trayPNG() []byte {
	if a.trayIcon == nil {
		a.trayIcon = scalePNG(a.icon, 32)
	}
	return a.trayIcon
}

func scalePNG(src []byte, size int) []byte {
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if png.Encode(&buf, dst) != nil {
		return src
	}
	return buf.Bytes()
}

// trayMenu is the menu of the notification area icon, in the listener's
// language.
func (a *app) trayMenu() *mygo.Menu {
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { fn() }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: i18n.T("Show MyOCR"), Click: click(a.showMain)},
		{Label: i18n.T("Settings…"), Click: click(a.openPrefs)},
		{Label: i18n.T("Check for Updates…"), Click: click(a.checkUpdatesFromMenu)},
		mygo.Separator(),
		{Label: i18n.T("Quit MyOCR"), Click: click(mygo.App.Quit)},
	})
}

// syncTray shows or removes the notification area icon as the settings ask,
// and brings its menu up to date.
func (a *app) syncTray() {
	if !a.settings.Tray {
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		return
	}
	if a.tray == nil {
		t, err := mygo.NewTray(mygo.TrayOptions{
			ID:      "main",
			Icon:    a.trayPNG(),
			ToolTip: "MyOCR",
			Menu:    a.trayMenu(),
		})
		if err != nil {
			return
		}
		// Windows shows the menu on right-click; a left click brings the
		// window back, like the menu's 显示 item.
		t.OnClick(a.showMain)
		a.tray = t
		return
	}
	a.tray.SetMenu(a.trayMenu())
}

func (a *app) setTray(on bool) {
	a.settings.Tray = on
	a.sigTray.Set(on)
	if !on {
		a.settings.CloseToTray = false
		a.sigCloseToTray.Set(false)
	}
	a.saveSettings()
	a.syncTray()
}

func (a *app) setCloseToTray(on bool) {
	a.settings.CloseToTray = on
	a.sigCloseToTray.Set(on)
	a.saveSettings()
}

func (a *app) setLogin(on bool) {
	a.settings.Login = on
	if err := mygo.App.SetOpenAtLogin(on); err != nil {
		a.settings.Login = !on
		a.sigLogin.Set(!on)
		a.showToastIn(a.prefs, i18n.Tf("Could not change the login item: %s", err.Error()))
	}
	a.saveSettings()
}
