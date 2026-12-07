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
				if a.iconImg != nil {
					ui.Image[func() ui.ImageSource](func() ui.ImageSource { return a.iconImg }).
						Style(s.Width(56), s.Height(56))
				}
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("MyOCR").Style(s.FontSize(22), s.FontWeight(700), s.TextColor(clrText))
					ui.Text(versionLabel()).Style(s.FontSize(12), s.TextColor(clrFaint))
					ui.Text(i18n.T("Offline OCR for images, powered by PP-OCR.")).
						Style(s.FontSize(12), s.TextColor(clrMuted))
				})
			})

			a.section(i18n.T("Details"), func() {
				a.aboutRow(i18n.T("Application"), "MyOCR "+appVersion())
				a.aboutRow(i18n.T("Framework"), "MyGo "+mygoVersion())
				a.aboutRowFunc("ppocr_capi", func() string {
					if lib := a.libVersion.Get(); lib != "" {
						return lib
					}
					return i18n.T("Unknown")
				})
				a.aboutRowFunc(i18n.T("Engine"), func() string {
					label, _ := a.engineLabel()
					return label
				})
				a.aboutRowFunc(i18n.T("Profile"), func() string { return a.sigProfile.Get() })
			})

			a.section(i18n.T("Paths"), func() {
				a.aboutPath(i18n.T("Library"), a.libraryPath(), "")
				a.aboutPath(i18n.T("Models folder"), a.modelsRoot(), a.modelsRoot())
				a.aboutPath(i18n.T("Data folder"), userDataDir(), userDataDir())
				a.aboutPath(i18n.T("Resources folder"), resourcesDir(), resourcesDir())
			})

			ui.Text(i18n.T("OCR runs locally. Images never leave this computer.")).
				Style(s.FontSize(11), s.TextColor(clrFaint))
		})
	})
}

func (a *app) aboutRow(label, value string) {
	a.aboutRowFunc(label, staticText(value))
}

func (a *app) aboutRowFunc(label string, value func() string) {
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(clrMuted), s.Width(110))
		ui.Text(value).Style(s.FontSize(12), s.TextColor(clrText), s.Grow(1), s.SingleLine(true))
	})
}

func (a *app) aboutPath(label, path, open string) {
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(clrMuted), s.Width(110))
		ui.Text(path).Style(s.FontSize(11), s.TextColor(clrText), s.Grow(1), s.SingleLine(true))
		if open != "" {
			ui.Button(i18n.T("Open")).OnClick(func() {
				if err := mygo.Shell.OpenPath(open); err != nil {
					a.showToastIn(a.about, err.Error())
				}
			})
		}
	})
}
