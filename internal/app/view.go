package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

// view builds the main window: the title bar the window hides, the rail of
// working pages, the page, and the status bar.
func (a *app) view() {
	a.applyTheme()

	// TODO(mygo 1.0): .Background(a.pal.bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.bg)).Children(func() {
		a.topBar()
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			a.rail()
			switch a.page {
			case pageBatch:
				a.batchView()
			default:
				a.recognizeView()
			}
		})
		a.statusBar()
	})

	a.flushToast(a.win)
}

// prefsView builds the settings window, a page of its own without the rail.
func (a *app) prefsView() {
	a.applyTheme()

	// TODO(mygo 1.0): .Background(a.pal.bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.bg)).Children(func() {
		a.auxTopBar(i18n.T("Settings"))
		a.settingsView()
	})

	a.flushToast(a.prefs)
}

// aboutWindowView builds the about window.
func (a *app) aboutWindowView() {
	a.applyTheme()

	// TODO(mygo 1.0): .Background(a.pal.bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(a.pal.bg)).Children(func() {
		a.auxTopBar(i18n.T("About"))
		a.aboutView()
	})

	a.flushToast(a.about)
}

// applyTheme gives the window the app's palette and accent.
func (a *app) applyTheme() {
	c := ui.Current()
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

func (a *app) topBar() {
	c := ui.Current()
	// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
	bar := c.TitleBar()
	h := max(bar.Height, 40)
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(bar.Right + 12) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.sidebar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Height(h), s.Padding(0, bar.Right+12, 0, bar.Left+12), s.Gap(10), s.Background(a.pal.sidebar)).DragWindow().Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("MyOCR").Style(s.FontSize(13), s.FontWeight(700), s.TextColor(a.pal.text))
		// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(a.pageName()).Style(s.FontSize(12), s.TextColor(a.pal.faint))
		ui.Box().Style(s.Grow(1))
		a.engineBadge()
	})
}

// auxTopBar is the title bar of the settings and about windows: a title, and
// the engine's state, which both of them can change.
func (a *app) auxTopBar(title string) {
	c := ui.Current()
	// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
	bar := c.TitleBar()
	h := max(bar.Height, 40)
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(bar.Right + 12) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.sidebar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Height(h), s.Padding(0, bar.Right+12, 0, bar.Left+12), s.Gap(10), s.Background(a.pal.sidebar)).DragWindow().Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(a.pal.text))
		ui.Box().Style(s.Grow(1))
		a.engineBadge()
	})
}

func (a *app) engineBadge() {
	label, color := a.engineLabel()
	ui.Row().Style(s.Gap(6), s.Padding(0, 8, 0, 8)).Children(func() {
		// TODO(mygo 1.0): .Background(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Size(7, 7).Style(s.Radius(4), s.Background(color))
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	})
}

func (a *app) rail() {
	// TODO(mygo 1.0): .Background(a.pal.sidebar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(84), s.Background(a.pal.sidebar), s.Padding(6, 8, 8, 8), s.Gap(4)).
		Children(func() {
			a.railItem(pageRecognize, iconScan, i18n.T("Recognize"))
			a.railItem(pageBatch, iconLayers, i18n.T("Batch"))
			ui.Box().Style(s.Grow(1))
			a.railIcon(iconGear, i18n.T("Settings"), a.openPrefs)
			a.railIcon(iconInfo, i18n.T("About"), a.openAbout)
		})
}

// railIcon is a short, icon-only rail button: settings and about open windows
// rather than pages, so they sit apart from the pages' items.
func (a *app) railIcon(icon *ui.SVG, label string, onClick func()) {
	// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(68), s.Height(34), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.TextColor(a.pal.muted)).Label(label)

	bg := s.Transparent
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		bg = a.pal.hover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(bg)
	b.Children(func() { ui.Icon(icon).Size(17, 17) })
	b.OnClick(onClick)
}

func (a *app) railItem(p pageKind, icon *ui.SVG, label string) {
	b := ui.ButtonBase().Style(s.Width(68), s.Height(54), s.Radius(9), s.Align(s.Center), s.Justify(s.Center)).Label(label)
	bg := s.Transparent
	color := a.pal.muted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if a.page == p {
		bg = a.pal.accent.Alpha(0.14)
		color = a.pal.accent
	} else if b.Hovered() {
		bg = a.pal.hover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(bg).TextColor(color)
	b.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(3)).Children(func() {
			ui.Icon(icon).Size(19, 19)
			// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(10), s.TextColor(color))
		})
	})
	b.OnClick(func() { a.showPage(p) })
}

func (a *app) statusBar() {
	// TODO(mygo 1.0): .Background(a.pal.sidebar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Height(24), s.Padding(0, 12), s.Gap(16), s.Background(a.pal.sidebar)).
		Children(func() {
			label, color := a.engineLabel()
			if a.busy || a.batchBusy {
				label, color = i18n.T("Recognizing…"), a.pal.accent
			}
			// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(11), s.TextColor(color))
			detail := a.engineNote
			if detail == "" {
				detail = a.eng.Status().Detail
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if detail != "" {
				// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(detail).Style(s.FontSize(11), s.TextColor(a.pal.faint), s.Grow(1), s.SingleLine(true))
			} else {
				ui.Box().Style(s.Grow(1))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if a.settings.Profile != "" {
				// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(a.settings.Profile).Style(s.FontSize(11), s.TextColor(a.pal.faint))
			}
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(versionLabel()).Style(s.FontSize(11), s.TextColor(a.pal.faint))
		})
}
