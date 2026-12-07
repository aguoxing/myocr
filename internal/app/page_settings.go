package app

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
	"myocr/internal/layout"
	"myocr/internal/ocr"
)

// prefsTab is the page of the settings window the sidebar shows.
type prefsTab int

const (
	prefsGeneral prefsTab = iota
	prefsText
	prefsEngine
	prefsPreprocess
	prefsAPI
	prefsUpdates
)

func (a *app) settingsView() {
	ui.Row().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
		a.prefsNav()
		a.prefsPage()
	})
}

// prefsNav is the sidebar of the settings window: the pages, as icons and
// names, with the one showing picked out.
func (a *app) prefsNav() {
	items := []struct {
		tab  prefsTab
		icon *ui.SVG
		name string
	}{
		{prefsGeneral, iconGear, i18n.T("General")},
		{prefsText, iconType, i18n.T("Text")},
		{prefsEngine, iconScan, i18n.T("OCR engine")},
		{prefsPreprocess, iconSliders, i18n.T("Preprocessing")},
		{prefsAPI, iconPlug, i18n.T("HTTP API")},
		{prefsUpdates, iconDownload, i18n.T("Updates")},
	}
	// TODO(mygo 1.0): .Background(a.pal.sidebar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(200), style.Background(a.pal.sidebar), style.Padding(12, 10, 12, 10), style.Gap(2)).
		Children(func() {
			for _, it := range items {
				a.prefsNavItem(it.tab, it.icon, it.name)
			}
		})
}

func (a *app) prefsNavItem(tab prefsTab, icon *ui.SVG, label string) {
	// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(style.Height(38), style.Radius(8), style.Padding(0, 12, 0, 12), style.Gap(10), style.Justify(style.Start), style.Align(style.Center), style.TextColor(a.pal.text)).Label(label)
	bg := style.Transparent
	iconColor := a.pal.muted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if a.prefsTab == tab {
		bg = a.pal.hover
		iconColor = a.pal.accent
	} else if b.Hovered() {
		bg = a.pal.hover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(bg)
	b.Children(func() {
		// TODO(mygo 1.0): .TextColor(iconColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(icon).Size(17, 17).Style(style.TextColor(iconColor))
		// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(13), style.TextColor(a.pal.text))
	})
	b.OnClick(func() {
		a.prefsTab = tab
		a.redraw()
	})
}

// prefsPage is the settings page showing: its named card of rows.
func (a *app) prefsPage() {
	titles := map[prefsTab]string{
		prefsGeneral:    i18n.T("General"),
		prefsText:       i18n.T("Text"),
		prefsEngine:     i18n.T("OCR engine"),
		prefsPreprocess: i18n.T("Preprocessing"),
		prefsAPI:        i18n.T("HTTP API"),
		prefsUpdates:    i18n.T("Updates"),
	}
	ui.ScrollView().Key("prefs-scroll-" + strconv.Itoa(int(a.prefsTab))).Style(style.Grow(1)).
		Children(func() {
			ui.Column().Style(style.Padding(22, 26, 22, 26), style.Gap(16)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(titles[a.prefsTab]).Style(style.FontSize(19), style.FontWeight(700), style.TextColor(a.pal.text))
				// TODO(mygo 1.0): .Background(a.pal.card) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(a.pal.hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(style.Background(a.pal.card), style.Radius(12), style.BorderWidth(1), style.BorderColor(a.pal.hairline)).
					Children(func() {
						switch a.prefsTab {
						case prefsText:
							a.textRows()
						case prefsEngine:
							a.engineRows()
						case prefsPreprocess:
							a.preprocessRows()
						case prefsAPI:
							a.apiRows()
						case prefsUpdates:
							a.updateRows()
						default:
							a.generalRows()
						}
					})
			})
		})
}

// settingRow is a row of a settings card: a name, a hint under it, and the
// control at the right.
func (a *app) settingRow(label, hint string, control func()) {
	a.settingRowTint(label, hint, a.pal.faint, control)
}

func (a *app) settingRowTint(label, hint string, hintColor style.Color, control func()) {
	ui.Row().Style(style.Align(style.Center), style.Padding(14, 16, 14, 16), style.Gap(16)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Gap(3)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(13), style.TextColor(a.pal.text))
			if hint != "" {
				ui.Text(hint).Style(style.FontSize(11), style.TextColor(hintColor))
			}
		})
		if control != nil {
			control()
		}
	})
}

func (a *app) rowDivider() {
	// TODO(mygo 1.0): .Background(a.pal.hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Height(1), style.Background(a.pal.hairline))
}

func (a *app) generalRows() {
	a.settingRow(i18n.T("Language"), "", func() {
		codes := []string{i18n.System, i18n.English, i18n.Chinese}
		labels := []string{"Follow the system", "English", "Chinese"}
		at := 0
		for i, code := range codes {
			if a.settings.Language == code {
				at = i
			}
		}
		if i, ok := a.choice("set-lang", i18n.T("Language"), labels, at); ok {
			a.setLanguage(codes[i])
		}
	})
	a.rowDivider()

	a.settingRow(i18n.T("Appearance"), "", func() {
		codes := []string{"system", "light", "dark"}
		labels := []string{i18n.T("Follow the system"), i18n.T("Light"), i18n.T("Dark")}
		at := 0
		for i, code := range codes {
			if a.settings.Appearance == code {
				at = i
			}
		}
		// TODO(mygo 1.0): ui.Segmented takes a signal in 1.0, not a pointer: keep at in a *ui.Signal and pass it
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if seg := ui.Segmented(&at, labels...).Key("set-theme"); seg.Changed() {
			a.setAppearance(codes[at])
		}
	})
	a.rowDivider()

	a.settingRow(i18n.T("Show tray icon"),
		i18n.T("Keeps MyOCR in the notification area."), func() {
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep a.settings.Tray in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if sw := ui.Switch(&a.settings.Tray).Key("set-tray"); sw.Changed() {
				a.setTray(a.settings.Tray)
			}
		})
	a.rowDivider()

	a.settingRow(i18n.T("Keep running when closed"),
		i18n.T("Hides the window instead of quitting."), func() {
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep a.settings.CloseToTray in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			sw := ui.Switch(&a.settings.CloseToTray).Key("set-close-to-tray")
			sw.Disabled(!a.settings.Tray)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if sw.Changed() {
				a.setCloseToTray(a.settings.CloseToTray)
			}
		})
	a.rowDivider()

	a.settingRow(i18n.T("Start at login"), "", func() {
		// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep a.settings.Login in a *ui.Signal and pass it
		// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if sw := ui.Switch(&a.settings.Login).Key("set-login"); sw.Changed() {
			a.setLogin(a.settings.Login)
		}
	})
}

// updateRows is the updates page: the version, the feed, and the check
// and install of a newer one.
func (a *app) updateRows() {
	a.settingRow(i18n.T("Current version"), i18n.Tf("mygo %s", mygoVersion()), func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("MyOCR "+appVersion()).Style(style.FontSize(12), style.TextColor(a.pal.muted))
	})
	a.rowDivider()

	a.settingRow(i18n.T("Check for updates at launch"),
		i18n.T("Reads the release feed in the background."), func() {
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep a.settings.AutoUpdate in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			sw := ui.Switch(&a.settings.AutoUpdate).Key("set-auto-update")
			sw.Disabled(!mygo.Updater.Enabled())
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if sw.Changed() {
				a.saveSettings()
				a.redraw()
			}
		})
	a.rowDivider()

	ui.Column().Style(style.Padding(14, 16, 14, 16), style.Gap(8)).Children(func() {
		ui.Column().Style(style.Gap(3)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(i18n.T("Update feed")).Style(style.FontSize(13), style.TextColor(a.pal.text))
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(i18n.T("Leave empty to use GitHub Releases.")).
				Style(style.FontSize(11), style.TextColor(a.pal.faint))
		})
		// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep a.settings.UpdateURL in a *ui.Signal and pass it
		field := ui.TextInput(&a.settings.UpdateURL).Key("set-update-url")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if field.Changed() {
			a.settings.UpdateURL = strings.TrimSpace(a.settings.UpdateURL)
			a.saveSettings()
			a.applyUpdateSource()
			a.updState = updIdle
			a.redraw()
		}
	})
	a.rowDivider()

	label, color, busy := a.updateLabel()
	a.settingRowTint(i18n.T("Status"), label, color, func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if busy {
			p := a.updProgress
			if p < 0 {
				p = 0
				ui.ProgressBar(-1).Style(style.Width(150))
				return
			}
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.ProgressBar(p).Style(style.Width(120))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%d%%", int(p*100)).Style(style.FontSize(12), style.TextColor(a.pal.muted))
			})
			return
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch a.updState {
		case updAvailable:
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				if strings.TrimSpace(a.updNotes) != "" {
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
					if btn := ui.Button(i18n.T("What's new")); btn.Clicked() {
						a.updNotesOpen = true
					}
				}
				ui.Button(i18n.T("Install and Restart")).OnClick(a.installUpdate)
			})
		case updChecking:
		default:
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
			if sw := ui.Button(i18n.T("Check for Updates")); sw.Clicked() {
				a.checkUpdates(false)
			}
		}
	})

	// TODO(mygo 1.0): ui.Modal takes a signal in 1.0, not a pointer: keep a.updNotesOpen in a *ui.Signal and pass it
	// TODO(mygo 1.0): ui.Modal is gone: use ui.Dialog(open, func(panel ui.Element) { … })
	ui.Modal(&a.updNotesOpen, func() {
		ui.Text(i18n.Tf("What's new in MyOCR %s", a.updVersion)).Style(style.FontSize(15), style.FontWeight(style.Bold))
		ui.ScrollView().Style(style.Width(420), style.MaxHeight(320), style.Gap(6)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, line := range cleanNoteLines(localizedNotes(a.updNotes)) {
				if line.head {
					// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(line.text).Style(style.Width(420), style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(a.pal.text))
					continue
				}
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(line.text).Style(style.Width(420), style.FontSize(12), style.TextColor(a.pal.muted))
			}
		})
		ui.Row().Style(style.Justify(style.End)).Children(func() {
			// TODO(mygo 1.0): this handler changes a.updNotesOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.PrimaryButton(i18n.T("Done")).OnClick(func() {
				a.updNotesOpen = false
			})
		})
	})
}

// updateLabel is the updates page's state, as words, color and whether a
// download runs.
func (a *app) updateLabel() (string, style.Color, bool) {
	switch a.updState {
	case updChecking:
		return i18n.T("Checking for updates…"), a.pal.muted, false
	case updCurrent:
		return i18n.T("You're on the latest version."), a.pal.success, false
	case updAvailable:
		return i18n.Tf("Version %s is available.", a.updVersion), a.pal.accent, false
	case updDownloading:
		p := a.updProgress
		if p < 0 {
			return i18n.T("Downloading the update…"), a.pal.muted, true
		}
		return i18n.Tf("Downloading the update… %d%%", int(p*100)), a.pal.muted, true
	case updFailed:
		return a.updErr, a.pal.danger, false
	}
	if !mygo.Updater.Enabled() {
		return i18n.T("Updates are not enabled in this build."), a.pal.faint, false
	}
	return i18n.T("Not checked yet."), a.pal.faint, false
}

func (a *app) textRows() {
	a.settingRow(i18n.T("Layout"), "", func() {
		modes := layout.Modes()
		labels := []string{
			"Multi-column, paragraphs",
			"Multi-column, lines",
			"Multi-column, continuous",
			"Single column, paragraphs",
			"Single column, lines",
			"Single column, continuous",
			"Single column, code",
			"No layout",
		}
		at := 0
		for i, m := range modes {
			if string(m) == a.settings.Layout {
				at = i
			}
		}
		if i, ok := a.choice("set-layout", i18n.T("Layout"), labels, at); ok {
			a.setLayout(modes[i])
		}
	})
	a.rowDivider()

	a.settingRow(i18n.T("Copy after recognition"), "", func() {
		// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep a.settings.AutoCopy in a *ui.Signal and pass it
		// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if sw := ui.Switch(&a.settings.AutoCopy).Key("set-autocopy"); sw.Changed() {
			a.saveSettings()
			a.redraw()
		}
	})
}

func (a *app) engineRows() {
	a.pathRow("set-library", i18n.T("Library"),
		i18n.Tf("Bundled: %s", a.defaultLibrary()), &a.settings.Library, func() {
			a.settings.Library = strings.TrimSpace(a.settings.Library)
			a.engineChanged()
		}, a.browseLibrary)
	a.rowDivider()

	a.pathRow("set-models", i18n.T("Models folder"),
		i18n.Tf("Bundled: %s", a.defaultModelsRoot()), &a.settings.ModelsRoot, func() {
			a.settings.ModelsRoot = strings.TrimSpace(a.settings.ModelsRoot)
			a.engineChanged()
		}, a.browseModels)
	a.rowDivider()

	a.settingRow(i18n.T("Profile"), "", func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(a.profiles) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(i18n.T("No model profiles found.")).Style(style.FontSize(12), style.TextColor(a.pal.danger))
			return
		}
		chosen := a.settings.Profile
		if chosen == "" || !contains(a.profiles, chosen) {
			chosen = a.profiles[0]
		}
		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep chosen in a *ui.Signal and pass it
		sel := ui.Select(&chosen, a.profiles).Key("set-profile").
			Label(i18n.T("Model profile")).Style(style.Width(220))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if sel.Changed() && chosen != a.settings.Profile {
			a.settings.Profile = chosen
			a.engineChanged()
		}
	})
	a.rowDivider()

	tiny := tinyProfile(a.settings.Profile)
	chint, chintColor := a.computeHint()
	if tiny {
		chint, chintColor = i18n.T("Tiny models run on the CPU, where they are faster."), a.pal.faint
	}
	a.settingRowTint(i18n.T("Compute"), chint, chintColor, func() {
		codes := []string{"auto", "cpu", "gpu"}
		labels := []string{i18n.T("Auto"), "CPU", i18n.T("GPU")}
		at := 0
		for i, code := range codes {
			if a.settings.Compute == code {
				at = i
			}
		}
		if tiny {
			at = 1 // shown as CPU, which is what runs
		}
		// TODO(mygo 1.0): ui.Segmented takes a signal in 1.0, not a pointer: keep at in a *ui.Signal and pass it
		seg := ui.Segmented(&at, labels...).Key("set-compute")
		seg.Disabled(tiny)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if seg.Changed() && !tiny {
			a.setCompute(codes[at])
		}
	})
	a.rowDivider()

	a.settingRow(i18n.T("Threads"), "", func() {
		values := []int{0, 1, 2, 4, 8, 12, 16}
		labels := make([]string, len(values))
		at := 0
		for i, v := range values {
			if v == 0 {
				labels[i] = i18n.T("Auto")
			} else {
				labels[i] = fmt.Sprint(v)
			}
			if a.settings.Threads == v {
				at = i
			}
		}
		chosen := labels[at]
		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep chosen in a *ui.Signal and pass it
		sel := ui.Select(&chosen, labels).Key("set-threads").Style(style.Width(220))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if sel.Changed() {
			for i, label := range labels {
				if label == chosen && values[i] != a.settings.Threads {
					a.settings.Threads = values[i]
					a.engineChanged()
				}
			}
		}
	})
	a.rowDivider()

	hint := a.engineNote
	if hint == "" {
		hint = a.eng.Status().Detail
	}
	if hint == "" && a.libVersion != "" {
		hint = "ppocr_capi " + a.libVersion
	}
	label, color := a.engineLabel()
	a.settingRow(i18n.T("Engine status"), hint, func() {
		ui.Row().Style(style.Gap(10)).Children(func() {
			// TODO(mygo 1.0): .Background(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(8, 8).Style(style.Radius(4), style.Background(color))
			// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(12), style.TextColor(a.pal.text))
			ui.Button(i18n.T("Reload engine")).OnClick(a.reloadEngine)
		})
	})
}

// pathRow is a settings row of a file or folder path: the name and its hint
// above an input filling the card, and Browse beside it.
func (a *app) pathRow(key, label, hint string, value *string, changed func(), browse func()) {
	ui.Column().Style(style.Padding(14, 16, 14, 16), style.Gap(8)).Children(func() {
		ui.Column().Style(style.Gap(3)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(13), style.TextColor(a.pal.text))
			// TODO(mygo 1.0): .TextColor(a.pal.faint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(hint).Style(style.FontSize(11), style.TextColor(a.pal.faint))
		})
		ui.Row().Style(style.Gap(8)).Children(func() {
			field := ui.TextInput(value).Key(key).Style(style.Grow(1))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if field.Changed() {
				changed()
			}
			ui.Button(i18n.T("Browse…")).OnClick(browse)
		})
	})
}

func (a *app) preprocessRows() {
	root := a.modelsRoot()
	_, docErr := ocr.OptionalModel(root, ocr.DocOrientationModel)
	_, unwarpErr := ocr.OptionalModel(root, ocr.UnwarpModel)
	_, textlineErr := ocr.OptionalModel(root, ocr.TextlineOrientationModel)

	a.toggleRow("set-doc-ori", i18n.T("Document orientation"),
		&a.settings.DocOriented, docErr, ocr.DocOrientationModel)
	a.rowDivider()
	a.toggleRow("set-unwarp", i18n.T("Document unwarping"),
		&a.settings.Unwarp, unwarpErr, ocr.UnwarpModel)
	a.rowDivider()
	a.toggleRow("set-textline-ori", i18n.T("Text line orientation"),
		&a.settings.TextlineOriented, textlineErr, ocr.TextlineOrientationModel)
}

// toggleRow is a settings row of an option the engine needs a model for:
// off and greyed out when that model is missing, with the reason said.
func (a *app) toggleRow(key, label string, on *bool, missing error, model string) {
	hint := ""
	hintColor := a.pal.faint
	if missing != nil {
		hint = i18n.Tf("Missing %s", model)
		hintColor = a.pal.danger
	}
	a.settingRowTint(label, hint, hintColor, func() {
		// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
		sw := ui.Switch(on).Key(key)
		sw.Disabled(missing != nil)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if sw.Changed() {
			a.engineChanged()
		}
	})
}

func (a *app) apiRows() {
	a.settingRow(i18n.T("Serve the HTTP API"),
		i18n.T("Let other programs recognize images over 127.0.0.1."), func() {
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep a.settings.APIEnabled in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if sw := ui.Switch(&a.settings.APIEnabled).Key("set-api"); sw.Changed() {
				a.saveSettings()
				a.startAPI()
				a.redraw()
			}
		})
	a.rowDivider()

	a.settingRow(i18n.T("Port"), "", func() {
		ui.Row().Style(style.Gap(8)).Children(func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep a.apiPort in a *ui.Signal and pass it
			field := ui.TextInput(&a.apiPort).Key("set-api-port").Style(style.Width(90))
			field.OnSubmit(func() {
				a.setAPIPort()
			})
			ui.Button(i18n.T("Apply")).OnClick(a.setAPIPort)
		})
	})
	a.rowDivider()

	label, color := i18n.T("The API is off."), a.pal.faint
	switch {
	case a.apiErr != "":
		label, color = a.apiErr, a.pal.danger
	case a.api != nil:
		label, color = i18n.Tf("Listening on %s", a.apiAddr), a.pal.success
	}
	ui.Row().Style(style.Align(style.Center), style.Padding(14, 16, 14, 16), style.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .Background(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Size(8, 8).Style(style.Radius(4), style.Background(color))
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(12), style.TextColor(color), style.Grow(1))
	})
}

// setLayout lays out the results the app holds in the chosen way.
func (a *app) setLayout(mode layout.Mode) {
	a.settings.Layout = string(mode)
	a.saveSettings()
	a.applyLayout()
	a.redraw()
}

func (a *app) setAPIPort() {
	port, err := strconv.Atoi(strings.TrimSpace(a.apiPort))
	if err != nil || port < 1 || port > 65535 {
		a.showToastIn(a.prefs, i18n.T("The port must be a number from 1 to 65535"))
		return
	}
	a.apiPort = strconv.Itoa(port)
	if port == a.settings.APIPort {
		return
	}
	a.settings.APIPort = port
	a.saveSettings()
	a.startAPI()
	a.redraw()
}

// section is a named card, for the about window.
func (a *app) section(title string, body func()) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.FontSize(12), style.FontWeight(700), style.TextColor(a.pal.muted))
		// TODO(mygo 1.0): .Background(a.pal.card) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Background(a.pal.card), style.Radius(10), style.BorderWidth(1), style.BorderColor(a.pal.hairline), style.Padding(14, 14, 14, 14), style.Gap(10)).Children(body)
	})
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func (a *app) defaultLibrary() string {
	return filepath.Join(resourcesDir(), "native", ocr.LibraryName())
}

func (a *app) defaultModelsRoot() string {
	return filepath.Join(resourcesDir(), "models")
}

func (a *app) browseLibrary() {
	title := i18n.T("Choose OCR library")
	filters := []mygo.FileFilter{
		{Name: i18n.T("Libraries"), Extensions: []string{"dll", "so", "dylib"}},
		{Name: i18n.T("All files"), Extensions: []string{"*"}},
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title, Filters: filters})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() {
			a.settings.Library = paths[0]
			a.engineChanged()
		})
	}()
}

func (a *app) browseModels() {
	title := i18n.T("Choose models folder")
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title, Directory: true})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() {
			a.settings.ModelsRoot = paths[0]
			a.engineChanged()
		})
	}()
}

// engineChanged saves the engine settings, points the engine at them, and
// loads it anew off the UI thread.
func (a *app) engineChanged() {
	a.saveSettings()
	a.refreshEngineInfo()
	a.applyEngineSettings()
	a.redraw()
	go a.warmEngine()
}

func (a *app) reloadEngine() {
	a.engineChanged()
	a.showToastIn(a.prefs, i18n.T("Reloading the engine…"))
}

// computeHint tells what the machine can do for the compute setting: the GPU
// found, or that only the CPU is available.
func (a *app) computeHint() (string, style.Color) {
	if a.capsErr != "" {
		return i18n.T("GPU status unknown"), a.pal.faint
	}
	if !a.capsReady {
		return "", a.pal.faint
	}
	if !a.caps.GPUAvailable {
		return i18n.T("No usable GPU; runs on CPU."), a.pal.faint
	}
	name := a.caps.GPUName
	if name == "" {
		return i18n.T("GPU available"), a.pal.success
	}
	return i18n.Tf("GPU: %s", name), a.pal.success
}

func (a *app) setCompute(code string) {
	if code == a.settings.Compute {
		return
	}
	a.settings.Compute = code
	a.engineChanged()
}
