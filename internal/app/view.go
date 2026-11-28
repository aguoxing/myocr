package app

import (
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

// view builds the main window: the title bar the window hides, the rail of
// working pages, the page, and the status bar.
func (a *app) view(c *ui.Context) {
	a.applyTheme(c)

	ui.Column(c).Fill().Background(a.pal.bg).Children(func() {
		a.topBar(c)
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
			a.rail(c)
			switch a.page {
			case pageBatch:
				a.batchView(c)
			default:
				a.recognizeView(c)
			}
		})
		a.statusBar(c)
	})

	a.flushToast(c, a.win)
}

// prefsView builds the settings window, a page of its own without the rail.
func (a *app) prefsView(c *ui.Context) {
	a.applyTheme(c)

	ui.Column(c).Fill().Background(a.pal.bg).Children(func() {
		a.auxTopBar(c, i18n.T("Settings"))
		a.settingsView(c)
	})

	a.flushToast(c, a.prefs)
}

// aboutWindowView builds the about window.
func (a *app) aboutWindowView(c *ui.Context) {
	a.applyTheme(c)

	ui.Column(c).Fill().Background(a.pal.bg).Children(func() {
		a.auxTopBar(c, i18n.T("About"))
		a.aboutView(c)
	})

	a.flushToast(c, a.about)
}

// applyTheme gives the window the app's palette and accent.
func (a *app) applyTheme(c *ui.Context) {
	t := *c.Theme()
	a.pal = paletteFor(&t)
	useAccent(&t, a.pal)
	t.Selection = a.pal.accent.Alpha(0.3)
	c.SetTheme(&t)
}

func (a *app) pageName() string {
	if a.page == pageBatch {
		return i18n.T("Batch")
	}
	return i18n.T("Recognize")
}

func (a *app) topBar(c *ui.Context) {
	bar := c.TitleBar()
	h := max(bar.Height, 40)
	ui.Row(c).Height(h).Padding(0, bar.Right+12, 0, bar.Left+12).Gap(10).
		Background(a.pal.sidebar).DragWindow().Children(func() {
		ui.Text(c, "MyOCR").FontSize(13).FontWeight(700).TextColor(a.pal.text)
		ui.Text(c, a.pageName()).FontSize(12).TextColor(a.pal.faint)
		ui.Box(c).Grow(1)
		a.engineBadge(c)
	})
}

// auxTopBar is the title bar of the settings and about windows: a title, and
// the engine's state, which both of them can change.
func (a *app) auxTopBar(c *ui.Context, title string) {
	bar := c.TitleBar()
	h := max(bar.Height, 40)
	ui.Row(c).Height(h).Padding(0, bar.Right+12, 0, bar.Left+12).Gap(10).
		Background(a.pal.sidebar).DragWindow().Children(func() {
		ui.Text(c, title).FontSize(13).FontWeight(700).TextColor(a.pal.text)
		ui.Box(c).Grow(1)
		a.engineBadge(c)
	})
}

func (a *app) engineBadge(c *ui.Context) {
	label, color := a.engineLabel()
	ui.Row(c).Gap(6).Padding(0, 8, 0, 8).Children(func() {
		ui.Box(c).Size(7, 7).Radius(4).Background(color)
		ui.Text(c, label).FontSize(11).TextColor(a.pal.muted)
	})
}

func (a *app) rail(c *ui.Context) {
	ui.Column(c).Width(84).Background(a.pal.sidebar).Padding(6, 8, 8, 8).Gap(4).
		Children(func() {
			a.railItem(c, pageRecognize, iconScan, i18n.T("Recognize"))
			a.railItem(c, pageBatch, iconLayers, i18n.T("Batch"))
			ui.Box(c).Grow(1)
			a.railIcon(c, iconGear, i18n.T("Settings"), a.openPrefs)
			a.railIcon(c, iconInfo, i18n.T("About"), a.openAbout)
		})
}

// railIcon is a short, icon-only rail button: settings and about open windows
// rather than pages, so they sit apart from the pages' items.
func (a *app) railIcon(c *ui.Context, icon *ui.SVG, label string, onClick func()) {
	b := ui.ButtonBase(c).Width(68).Height(34).Radius(8).Center().Label(label).
		TextColor(a.pal.muted)
	bg := ui.Transparent
	if b.Hovered() {
		bg = a.pal.hover
	}
	b.Background(bg)
	b.Children(func() { ui.Icon(c, icon).Size(17, 17) })
	b.OnClick(onClick)
}

func (a *app) railItem(c *ui.Context, p pageKind, icon *ui.SVG, label string) {
	b := ui.ButtonBase(c).Width(68).Height(54).Radius(9).Center().Label(label)
	bg := ui.Transparent
	color := a.pal.muted
	if a.page == p {
		bg = a.pal.accent.Alpha(0.14)
		color = a.pal.accent
	} else if b.Hovered() {
		bg = a.pal.hover
	}
	b.Background(bg).TextColor(color)
	b.Children(func() {
		ui.Column(c).Center().Gap(3).Children(func() {
			ui.Icon(c, icon).Size(19, 19)
			ui.Text(c, label).FontSize(10).TextColor(color)
		})
	})
	b.OnClick(func() { a.showPage(p) })
}

func (a *app) statusBar(c *ui.Context) {
	ui.Row(c).Height(24).Padding(0, 12).Gap(16).Background(a.pal.sidebar).
		Children(func() {
			label, color := a.engineLabel()
			if a.busy || a.batchBusy {
				label, color = i18n.T("Recognizing…"), a.pal.accent
			}
			ui.Text(c, label).FontSize(11).TextColor(color)
			detail := a.engineNote
			if detail == "" {
				detail = a.eng.Status().Detail
			}
			if detail != "" {
				ui.Text(c, detail).FontSize(11).TextColor(a.pal.faint).Grow(1).SingleLine()
			} else {
				ui.Box(c).Grow(1)
			}
			if a.settings.Profile != "" {
				ui.Text(c, a.settings.Profile).FontSize(11).TextColor(a.pal.faint)
			}
			ui.Text(c, versionLabel()).FontSize(11).TextColor(a.pal.faint)
		})
}
