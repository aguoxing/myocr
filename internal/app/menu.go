package app

import (
	"github.com/egoist/mygo"

	"myocr/internal/i18n"
)

// setMenu gives the app its menu bar, in the listener's language. A change of
// language sets it again.
func (a *app) setMenu() {
	run := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			fn()
			a.redraw()
		}
	}
	name := "MyOCR"
	language := []*mygo.MenuItem{}
	for _, l := range []struct{ code, label string }{
		{i18n.System, i18n.T("Follow the system")},
		{i18n.English, "English"},
		{i18n.Chinese, i18n.Languages[1].Name},
	} {
		code := l.code
		language = append(language, &mygo.MenuItem{
			Type:    mygo.MenuItemRadio,
			Label:   l.label,
			Checked: a.settings.Language == code,
			Click:   run(func() { a.setLanguage(code) }),
		})
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: name, Submenu: []*mygo.MenuItem{
			{Label: i18n.Tf("About %s", name), Click: run(a.openAbout)},
			{Label: i18n.T("Check for Updates…"), Click: run(a.checkUpdatesFromMenu)},
			mygo.Separator(),
			{Label: i18n.T("Settings…"), Accelerator: "CmdOrCtrl+,", Click: run(a.openPrefs)},
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: i18n.Tf("Quit %s", name)},
		}},
		{Label: i18n.T("File"), Submenu: []*mygo.MenuItem{
			{Label: i18n.T("Open Image…"), Accelerator: "CmdOrCtrl+O", Click: run(func() {
				a.showPage(pageRecognize)
				a.openImageDialog()
			})},
			{Label: i18n.T("Add Images…"), Accelerator: "CmdOrCtrl+Shift+O", Click: run(func() {
				a.showPage(pageBatch)
				a.addImagesDialog()
			})},
			{Label: i18n.T("Paste Image"), Accelerator: "CmdOrCtrl+Shift+V", Click: run(func() {
				a.showPage(pageRecognize)
				a.pasteImage()
			})},
			{Label: i18n.T("Screenshot OCR"), Accelerator: "CmdOrCtrl+Shift+A", Click: run(a.screenshotOCR)},
			mygo.Separator(),
			{Label: i18n.T("Recognize"), Accelerator: "CmdOrCtrl+Enter", Click: run(a.recognizePreview)},
			{Label: i18n.T("Export Text…"), Accelerator: "CmdOrCtrl+S", Click: run(func() { a.exportResult("txt") })},
			mygo.Separator(),
			{Role: mygo.RoleClose, Label: i18n.T("Close Window")},
		}},
		{Label: i18n.T("Edit"), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo, Label: i18n.T("Undo")},
			{Role: mygo.RoleRedo, Label: i18n.T("Redo")},
			mygo.Separator(),
			{Role: mygo.RoleCut, Label: i18n.T("Cut")},
			{Role: mygo.RoleCopy, Label: i18n.T("Copy")},
			{Role: mygo.RolePaste, Label: i18n.T("Paste")},
			{Role: mygo.RoleSelectAll, Label: i18n.T("Select All")},
			mygo.Separator(),
			{Label: i18n.T("Copy Text"), Accelerator: "CmdOrCtrl+Shift+C", Click: run(a.copyResultText)},
		}},
		{Label: i18n.T("View"), Submenu: []*mygo.MenuItem{
			{Label: i18n.T("Recognize"), Accelerator: "CmdOrCtrl+1", Click: run(func() { a.showPage(pageRecognize) })},
			{Label: i18n.T("Batch"), Accelerator: "CmdOrCtrl+2", Click: run(func() { a.showPage(pageBatch) })},
			{Label: i18n.T("Settings"), Accelerator: "CmdOrCtrl+3", Click: run(a.openPrefs)},
			{Label: i18n.T("About"), Accelerator: "CmdOrCtrl+4", Click: run(a.openAbout)},
			mygo.Separator(),
			{Label: i18n.T("Language"), Submenu: language},
			mygo.Separator(),
			{Label: i18n.T("Toggle Full Screen"), Accelerator: "F11", Role: mygo.RoleToggleFullScreen},
		}},
		{Label: i18n.T("Window"), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleMinimize, Label: i18n.T("Minimize")},
			{Role: mygo.RoleZoom, Label: i18n.T("Zoom")},
			{Role: mygo.RoleClose, Label: i18n.T("Close")},
			mygo.Separator(),
			{Label: name, Accelerator: "CmdOrCtrl+0", Click: run(a.showMain)},
		}},
	}))
	a.syncTray()
}
