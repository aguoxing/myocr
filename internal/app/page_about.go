package app

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

func (a *app) aboutView() {
	ui.ScrollView().Key("about-scroll").Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Padding(24, 26, 24, 26), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(14)).Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if a.iconImg != nil {
					ui.Image(a.iconImg).Size(56, 56)
				}
				ui.Column().Style(s.Gap(4)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("MyOCR").Style(s.FontSize(22), s.FontWeight(700), s.TextColor(a.pal.text))
					// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(versionLabel()).Style(s.FontSize(12), s.TextColor(a.pal.faint))
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(i18n.T("Offline OCR for images, powered by PP-OCR.")).
						Style(s.FontSize(12), s.TextColor(a.pal.muted))
				})
			})

			a.section(i18n.T("Details"), func() {
				a.aboutRow(i18n.T("Application"), "MyOCR "+appVersion())
				a.aboutRow(i18n.T("Framework"), "MyGo "+mygoVersion())
				lib := a.libVersion
				if lib == "" {
					lib = i18n.T("Unknown")
				}
				a.aboutRow("ppocr_capi", lib)
				label, _ := a.engineLabel()
				a.aboutRow(i18n.T("Engine"), label)
				a.aboutRow(i18n.T("Profile"), a.settings.Profile)
			})

			a.section(i18n.T("Paths"), func() {
				a.aboutPath(i18n.T("Library"), a.libraryPath(), "")
				a.aboutPath(i18n.T("Models folder"), a.modelsRoot(), a.modelsRoot())
				a.aboutPath(i18n.T("Data folder"), userDataDir(), userDataDir())
				a.aboutPath(i18n.T("Resources folder"), resourcesDir(), resourcesDir())
			})

			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(i18n.T("OCR runs locally. Images never leave this computer.")).
				Style(s.FontSize(11), s.TextColor(a.pal.faint))
		})
	})
}

func (a *app) aboutRow(label, value string) {
	ui.Row().Style(s.Gap(12)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Width(110))
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(value).Style(s.FontSize(12), s.TextColor(a.pal.text), s.Grow(1), s.SingleLine(true))
	})
}

func (a *app) aboutPath(label, path, open string) {
	ui.Row().Style(s.Gap(12)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Width(110))
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(path).Style(s.FontSize(11), s.TextColor(a.pal.text), s.Grow(1), s.SingleLine(true))
		if open != "" {
			ui.Button(i18n.T("Open")).OnClick(func() {
				if err := mygo.Shell.OpenPath(open); err != nil {
					a.showToastIn(a.about, err.Error())
				}
			})
		}
	})
}
