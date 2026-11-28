package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

func (a *app) aboutView(c *ui.Context) {
	ui.Scroll(c.Key("about-scroll")).Grow(1).Children(func() {
		ui.Column(c).Padding(24, 26, 24, 26).Gap(16).Children(func() {
			ui.Row(c).Gap(14).Children(func() {
				if a.iconImg != nil {
					ui.Image(c, a.iconImg).Size(56, 56)
				}
				ui.Column(c).Gap(4).Children(func() {
					ui.Text(c, "MyOCR").FontSize(22).FontWeight(700).TextColor(a.pal.text)
					ui.Text(c, versionLabel()).FontSize(12).TextColor(a.pal.faint)
					ui.Text(c, i18n.T("Offline OCR for images, powered by PP-OCR.")).
						FontSize(12).TextColor(a.pal.muted)
				})
			})

			a.section(c, i18n.T("Details"), func() {
				a.aboutRow(c, i18n.T("Application"), "MyOCR "+appVersion())
				a.aboutRow(c, i18n.T("Framework"), "MyGo "+mygoVersion())
				lib := a.libVersion
				if lib == "" {
					lib = i18n.T("Unknown")
				}
				a.aboutRow(c, "ppocr_capi", lib)
				label, _ := a.engineLabel()
				a.aboutRow(c, i18n.T("Engine"), label)
				a.aboutRow(c, i18n.T("Profile"), a.settings.Profile)
			})

			a.section(c, i18n.T("Paths"), func() {
				a.aboutPath(c, i18n.T("Library"), a.libraryPath(), "")
				a.aboutPath(c, i18n.T("Models folder"), a.modelsRoot(), a.modelsRoot())
				a.aboutPath(c, i18n.T("Data folder"), userDataDir(), userDataDir())
				a.aboutPath(c, i18n.T("Resources folder"), resourcesDir(), resourcesDir())
			})

			ui.Text(c, i18n.T("OCR runs locally. Images never leave this computer.")).
				FontSize(11).TextColor(a.pal.faint)
		})
	})
}

func (a *app) aboutRow(c *ui.Context, label, value string) {
	ui.Row(c).Gap(12).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(a.pal.muted).Width(110)
		ui.Text(c, value).FontSize(12).TextColor(a.pal.text).Grow(1).SingleLine()
	})
}

func (a *app) aboutPath(c *ui.Context, label, path, open string) {
	ui.Row(c).Gap(12).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(a.pal.muted).Width(110)
		ui.Text(c, path).FontSize(11).TextColor(a.pal.text).Grow(1).SingleLine()
		if open != "" {
			ui.Button(c, i18n.T("Open")).OnClick(func() {
				if err := mygo.Shell.OpenPath(open); err != nil {
					a.showToastIn(a.about, err.Error())
				}
			})
		}
	})
}
