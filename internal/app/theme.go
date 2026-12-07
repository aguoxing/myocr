package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

// palette holds the app's colors, for the light and the dark appearance.
type palette struct {
	dark     bool
	bg       s.Color
	sidebar  s.Color
	inner    s.Color
	card     s.Color
	text     s.Color
	muted    s.Color
	faint    s.Color
	hairline s.Color
	hover    s.Color
	press    s.Color
	accent   s.Color
	onAccent s.Color
	success  s.Color
	warning  s.Color
	danger   s.Color
}

func paletteFor(t *ui.Theme) palette {
	if t.Dark {
		return palette{
			dark:     true,
			bg:       s.Hex("#161719"),
			sidebar:  s.Hex("#1c1d20"),
			inner:    s.Hex("#1f2024"),
			card:     s.Hex("#1d1e22"),
			text:     s.Hex("#ecedef"),
			muted:    s.RGBA(235, 235, 245, 0.58),
			faint:    s.RGBA(235, 235, 245, 0.3),
			hairline: s.RGBA(255, 255, 255, 0.08),
			hover:    s.RGBA(255, 255, 255, 0.06),
			press:    s.RGBA(255, 255, 255, 0.1),
			accent:   s.Hex("#2dd4bf"),
			onAccent: s.Hex("#04211f"),
			success:  s.Hex("#45b26b"),
			warning:  s.Hex("#d7a13b"),
			danger:   s.Hex("#ef6258"),
		}
	}
	return palette{
		bg:       s.Hex("#ffffff"),
		sidebar:  s.Hex("#f5f6f8"),
		inner:    s.Hex("#fafbfc"),
		card:     s.Hex("#ffffff"),
		text:     s.Hex("#1c1d21"),
		muted:    s.RGBA(60, 60, 67, 0.62),
		faint:    s.RGBA(60, 60, 67, 0.32),
		hairline: s.RGBA(0, 0, 0, 0.08),
		hover:    s.RGBA(0, 0, 0, 0.05),
		press:    s.RGBA(0, 0, 0, 0.09),
		accent:   s.Hex("#0f766e"),
		onAccent: s.Hex("#ffffff"),
		success:  s.Hex("#2e9e5b"),
		warning:  s.Hex("#c27c0e"),
		danger:   s.Hex("#d6483f"),
	}
}

// useAccent makes the app's accent the theme's, with its hover and press.
func useAccent(t *ui.Theme, p palette) {
	black, white := s.Hex("#000000"), s.Hex("#ffffff")
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.AccentHover, t.AccentPressed = p.accent.MixOklab(black, 0.1), p.accent.MixOklab(black, 0.2)
	if p.dark {
		t.AccentHover, t.AccentPressed = p.accent.MixOklab(white, 0.15), p.accent.MixOklab(black, 0.15)
	}
}

// choice is a select of labels, to translate, reporting the index of the one
// chosen once it changes.
func (a *app) choice(key, label string, labels []string, at int) (int, bool) {
	names := make([]string, len(labels))
	for i, l := range labels {
		names[i] = i18n.T(l)
	}
	at = max(0, min(at, len(names)-1))
	chosen := names[at]
	// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep chosen in a *ui.Signal and pass it
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if ui.Select(&chosen, names).Key(key).Label(label).Style(s.Width(220)).Changed() {
		for i, n := range names {
			if n == chosen {
				return i, true
			}
		}
	}
	return at, false
}

// iconButton is a square button that shows only an icon.
func iconButton(p palette, icon *ui.SVG, size float32, label string, onClick func()) ui.Element {
	// TODO(mygo 1.0): .TextColor(p.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Size(28, 28).Style(s.Radius(7), s.TextColor(p.muted)).Label(label)
	bg := s.Transparent
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		bg = p.hover
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if b.Pressed() {
		bg = p.press
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(bg)
	b.Children(func() { ui.Icon(icon).Size(size, size) })
	b.OnClick(onClick)
	return b
}
