package app

import (
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
)

// palette holds the app's colors, for the light and the dark appearance.
type palette struct {
	dark     bool
	bg       ui.Color
	sidebar  ui.Color
	inner    ui.Color
	card     ui.Color
	text     ui.Color
	muted    ui.Color
	faint    ui.Color
	hairline ui.Color
	hover    ui.Color
	press    ui.Color
	accent   ui.Color
	onAccent ui.Color
	success  ui.Color
	warning  ui.Color
	danger   ui.Color
}

func paletteFor(t *ui.Theme) palette {
	if t.Dark {
		return palette{
			dark:     true,
			bg:       ui.Hex("#161719"),
			sidebar:  ui.Hex("#1c1d20"),
			inner:    ui.Hex("#1f2024"),
			card:     ui.Hex("#1d1e22"),
			text:     ui.Hex("#ecedef"),
			muted:    ui.RGBA(235, 235, 245, 0.58),
			faint:    ui.RGBA(235, 235, 245, 0.3),
			hairline: ui.RGBA(255, 255, 255, 0.08),
			hover:    ui.RGBA(255, 255, 255, 0.06),
			press:    ui.RGBA(255, 255, 255, 0.1),
			accent:   ui.Hex("#2dd4bf"),
			onAccent: ui.Hex("#04211f"),
			success:  ui.Hex("#45b26b"),
			warning:  ui.Hex("#d7a13b"),
			danger:   ui.Hex("#ef6258"),
		}
	}
	return palette{
		bg:       ui.Hex("#ffffff"),
		sidebar:  ui.Hex("#f5f6f8"),
		inner:    ui.Hex("#fafbfc"),
		card:     ui.Hex("#ffffff"),
		text:     ui.Hex("#1c1d21"),
		muted:    ui.RGBA(60, 60, 67, 0.62),
		faint:    ui.RGBA(60, 60, 67, 0.32),
		hairline: ui.RGBA(0, 0, 0, 0.08),
		hover:    ui.RGBA(0, 0, 0, 0.05),
		press:    ui.RGBA(0, 0, 0, 0.09),
		accent:   ui.Hex("#0f766e"),
		onAccent: ui.Hex("#ffffff"),
		success:  ui.Hex("#2e9e5b"),
		warning:  ui.Hex("#c27c0e"),
		danger:   ui.Hex("#d6483f"),
	}
}

// useAccent makes the app's accent the theme's, with its hover and press.
func useAccent(t *ui.Theme, p palette) {
	black, white := ui.Hex("#000000"), ui.Hex("#ffffff")
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.AccentHover, t.AccentPressed = p.accent.MixOklab(black, 0.1), p.accent.MixOklab(black, 0.2)
	if p.dark {
		t.AccentHover, t.AccentPressed = p.accent.MixOklab(white, 0.15), p.accent.MixOklab(black, 0.15)
	}
}

// choice is a select of labels, to translate, reporting the index of the one
// chosen once it changes.
func (a *app) choice(c *ui.Context, key, label string, labels []string, at int) (int, bool) {
	names := make([]string, len(labels))
	for i, l := range labels {
		names[i] = i18n.T(l)
	}
	at = max(0, min(at, len(names)-1))
	chosen := names[at]
	if ui.Select(c.Key(key), &chosen, names).Label(label).Width(220).Changed() {
		for i, n := range names {
			if n == chosen {
				return i, true
			}
		}
	}
	return at, false
}

// iconButton is a square button that shows only an icon.
func iconButton(c *ui.Context, p palette, icon *ui.SVG, size float32, label string, onClick func()) ui.Element {
	b := ui.ButtonBase(c).Size(28, 28).Radius(7).Label(label).TextColor(p.muted)
	bg := ui.Transparent
	if b.Hovered() {
		bg = p.hover
	}
	if b.Pressed() {
		bg = p.press
	}
	b.Background(bg)
	b.Children(func() { ui.Icon(c, icon).Size(size, size) })
	b.OnClick(onClick)
	return b
}
