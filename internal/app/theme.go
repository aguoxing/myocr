package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

// The app's colors, for the light and the dark appearance: they follow the
// window's theme as it is painted, so switching appearance needs no rebuild.
var (
	clrBG       = s.LightDark(s.Hex("#ffffff"), s.Hex("#161719"))
	clrSidebar  = s.LightDark(s.Hex("#f5f6f8"), s.Hex("#1c1d20"))
	clrInner    = s.LightDark(s.Hex("#fafbfc"), s.Hex("#1f2024"))
	clrCard     = s.LightDark(s.Hex("#ffffff"), s.Hex("#1d1e22"))
	clrText     = s.LightDark(s.Hex("#1c1d21"), s.Hex("#ecedef"))
	clrMuted    = s.LightDark(s.RGBA(60, 60, 67, 0.62), s.RGBA(235, 235, 245, 0.58))
	clrFaint    = s.LightDark(s.RGBA(60, 60, 67, 0.32), s.RGBA(235, 235, 245, 0.3))
	clrHairline = s.LightDark(s.RGBA(0, 0, 0, 0.08), s.RGBA(255, 255, 255, 0.08))
	clrHover    = s.LightDark(s.RGBA(0, 0, 0, 0.05), s.RGBA(255, 255, 255, 0.06))
	clrPress    = s.LightDark(s.RGBA(0, 0, 0, 0.09), s.RGBA(255, 255, 255, 0.1))
	clrAccent   = s.LightDark(s.Hex("#0f766e"), s.Hex("#2dd4bf"))
	clrSuccess  = s.LightDark(s.Hex("#2e9e5b"), s.Hex("#45b26b"))
	clrWarning  = s.LightDark(s.Hex("#c27c0e"), s.Hex("#d7a13b"))
	clrDanger   = s.LightDark(s.Hex("#d6483f"), s.Hex("#ef6258"))
)

// applyTheme gives the window the app's accent, for both appearances; the
// theme source picks which one shows.
func (a *app) applyTheme() {
	light, dark := ui.LightTheme(), ui.DarkTheme()
	useAccent(light, s.Hex("#0f766e"), s.Hex("#ffffff"), false)
	useAccent(dark, s.Hex("#2dd4bf"), s.Hex("#04211f"), true)
	ui.Current().SetThemes(light, dark)
}

// useAccent makes accent the theme's, with its hover, press and selection.
func useAccent(t *ui.Theme, accent, onAccent s.Color, dark bool) {
	black, white := s.Hex("#000000"), s.Hex("#ffffff")
	t.Accent, t.AccentText = accent, onAccent
	if dark {
		t.AccentHover, t.AccentPressed = accent.MixOklab(white, 0.15), accent.MixOklab(black, 0.15)
	} else {
		t.AccentHover, t.AccentPressed = accent.MixOklab(black, 0.1), accent.MixOklab(black, 0.2)
	}
	t.Selection = accent.Alpha(0.3)
}

// choice is a select of labels, to translate, reporting the index of the one
// chosen once the user picks it.
func (a *app) choice(key, label string, labels []string, at int, onPick func(int)) {
	if len(labels) == 0 {
		return
	}
	names := make([]string, len(labels))
	for i, l := range labels {
		names[i] = i18n.T(l)
	}
	at = max(0, min(at, len(names)-1))
	chosen := ui.NewSignal(names[at])
	ui.Select(chosen, names).Key(key).Label(label).Style(s.Width(220)).OnChange(func() {
		for i, n := range names {
			if n == chosen.Peek() {
				onPick(i)
				return
			}
		}
	})
}

// iconButton is a square button that shows only an icon.
func iconButton(icon *ui.SVG, size float32, label string, onClick func()) ui.Element {
	b := ui.ButtonBase().
		Style(s.Width(28), s.Height(28), s.Radius(7), s.TextColor(clrMuted),
			s.Hover(s.Background(clrHover)), s.Pressed(s.Background(clrPress))).
		Label(label)
	b.Children(func() { ui.Icon(icon).Style(s.Width(size), s.Height(size)) })
	b.OnClick(onClick)
	return b
}
