package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

// frameKey says what makes a window's frame anew: the page or tab showing,
// and the language.
type frameKey struct {
	page pageKind
	lang string
}

// view builds the main window: the title bar the window hides, the rail of
// working pages, the page, and the status bar.
func (a *app) view() {
	a.applyTheme()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(clrBG)).Children(func() {
		ui.DynamicOn(func() frameKey { return frameKey{a.page.Get(), a.lang.Get()} }, func(k frameKey) {
			a.topBar(k.page)
			ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
				a.rail(k.page)
				if k.page == pageBatch {
					a.batchView()
				} else {
					a.recognizeView()
				}
			})
			a.statusBar()
		})
	})

	a.flushToast(a.win)
}

// prefsView builds the settings window, a page of its own without the rail.
func (a *app) prefsView() {
	a.applyTheme()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(clrBG)).Children(func() {
		ui.DynamicOn(func() prefsKey { return prefsKey{a.prefsTab.Get(), a.lang.Get()} }, func(k prefsKey) {
			a.auxTopBar(i18n.T("Settings"))
			a.settingsView(k.tab)
		})
	})

	a.flushToast(a.prefs)
}

type prefsKey struct {
	tab  prefsTab
	lang string
}

// aboutWindowView builds the about window.
func (a *app) aboutWindowView() {
	a.applyTheme()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(clrBG)).Children(func() {
		ui.DynamicOn(func() string { return a.lang.Get() }, func(string) {
			a.auxTopBar(i18n.T("About"))
			a.aboutView()
		})
	})

	a.flushToast(a.about)
}

func (a *app) pageName(page pageKind) string {
	if page == pageBatch {
		return i18n.T("Batch")
	}
	return i18n.T("Recognize")
}

func (a *app) topBar(page pageKind) {
	bar := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(s.Gap(10), s.Background(clrSidebar), s.Dynamic(func() s.Attr {
		b := bar.Get()
		return s.Of(s.Height(max(b.Height, 40)), s.Padding(0, b.Right+12, 0, b.Left+12))
	})).Children(func() {
		ui.Text("MyOCR").Style(s.FontSize(13), s.FontWeight(700), s.TextColor(clrText))
		ui.Text(a.pageName(page)).Style(s.FontSize(12), s.TextColor(clrFaint))
		ui.Box().Style(s.Grow(1))
		a.engineBadge()
	})
}

// auxTopBar is the title bar of the settings and about windows: a title, and
// the engine's state, which both of them can change.
func (a *app) auxTopBar(title string) {
	bar := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(s.Gap(10), s.Background(clrSidebar), s.Dynamic(func() s.Attr {
		b := bar.Get()
		return s.Of(s.Height(max(b.Height, 40)), s.Padding(0, b.Right+12, 0, b.Left+12))
	})).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(clrText))
		ui.Box().Style(s.Grow(1))
		a.engineBadge()
	})
}

func (a *app) engineBadge() {
	ui.Row().Style(s.Gap(6), s.Padding(0, 8, 0, 8)).Children(func() {
		ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4),
			s.Background(func() s.Color { _, c := a.engineLabel(); return c }))
		ui.Text(func() string {
			label, _ := a.engineLabel()
			return label
		}).Style(s.FontSize(11), s.TextColor(clrMuted))
	})
}

func (a *app) rail(page pageKind) {
	ui.Column().Style(s.Width(84), s.Background(clrSidebar), s.Padding(6, 8, 8, 8), s.Gap(4)).
		Children(func() {
			a.railItem(page, pageRecognize, iconScan, i18n.T("Recognize"))
			a.railItem(page, pageBatch, iconLayers, i18n.T("Batch"))
			ui.Box().Style(s.Grow(1))
			a.railIcon(iconGear, i18n.T("Settings"), a.openPrefs)
			a.railIcon(iconInfo, i18n.T("About"), a.openAbout)
		})
}

// railIcon is a short, icon-only rail button: settings and about open windows
// rather than pages, so they sit apart from the pages' items.
func (a *app) railIcon(icon *ui.SVG, label string, onClick func()) {
	b := ui.ButtonBase().
		Style(s.Width(68), s.Height(34), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(clrMuted), s.Hover(s.Background(clrHover))).
		Label(label)
	b.Children(func() { ui.Icon(icon).Style(s.Width(17), s.Height(17)) })
	b.OnClick(onClick)
}

func (a *app) railItem(sel, p pageKind, icon *ui.SVG, label string) {
	on := sel == p
	b := ui.ButtonBase().
		Style(s.Width(68), s.Height(54), s.Radius(9), s.Align(s.Center), s.Justify(s.Center),
			s.Hover(s.Background(clrHover))).
		Label(label)
	color := clrMuted
	if on {
		b.Style(s.Background(clrAccent.Alpha(0.14)))
		color = clrAccent
	}
	b.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(3)).Children(func() {
			ui.Icon(icon).Style(s.Width(19), s.Height(19), s.TextColor(color))
			ui.Text(label).Style(s.FontSize(10), s.TextColor(color))
		})
	})
	b.OnClick(func() { a.showPage(p) })
}

func (a *app) statusBar() {
	ui.Row().Style(s.Height(24), s.Padding(0, 12), s.Gap(16), s.Background(clrSidebar)).
		Children(func() {
			ui.Text(func() string {
				if a.busy.Get() || a.batchBusy.Get() {
					return i18n.T("Recognizing…")
				}
				label, _ := a.engineLabel()
				return label
			}).Style(s.FontSize(11), s.TextColor(func() s.Color {
				if a.busy.Get() || a.batchBusy.Get() {
					return clrAccent
				}
				_, color := a.engineLabel()
				return color
			}))
			ui.Text(func() string {
				if note := a.engineNote.Get(); note != "" {
					return note
				}
				return a.eng.Status().Detail
			}).Style(s.FontSize(11), s.TextColor(clrFaint), s.Grow(1), s.SingleLine(true))
			ui.Show(func() bool { return a.sigProfile.Get() != "" }, func() {
				ui.Text(a.sigProfile).Style(s.FontSize(11), s.TextColor(clrFaint))
			})
			ui.Text(versionLabel()).Style(s.FontSize(11), s.TextColor(clrFaint))
		})
}
