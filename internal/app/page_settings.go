package app

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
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

func (a *app) settingsView(c *ui.Context) {
	ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
		a.prefsNav(c)
		a.prefsPage(c)
	})
}

// prefsNav is the sidebar of the settings window: the pages, as icons and
// names, with the one showing picked out.
func (a *app) prefsNav(c *ui.Context) {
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
	ui.Column(c).Width(200).Background(a.pal.sidebar).Padding(12, 10, 12, 10).Gap(2).
		Children(func() {
			for _, it := range items {
				a.prefsNavItem(c, it.tab, it.icon, it.name)
			}
		})
}

func (a *app) prefsNavItem(c *ui.Context, tab prefsTab, icon *ui.SVG, label string) {
	b := ui.ButtonBase(c).Height(38).Radius(8).Padding(0, 12, 0, 12).Gap(10).
		Justify(ui.Start).AlignItems(ui.Center).Label(label).TextColor(a.pal.text)
	bg := ui.Transparent
	iconColor := a.pal.muted
	if a.prefsTab == tab {
		bg = a.pal.hover
		iconColor = a.pal.accent
	} else if b.Hovered() {
		bg = a.pal.hover
	}
	b.Background(bg)
	b.Children(func() {
		ui.Icon(c, icon).Size(17, 17).TextColor(iconColor)
		ui.Text(c, label).FontSize(13).TextColor(a.pal.text)
	})
	b.OnClick(func() {
		a.prefsTab = tab
		a.redraw()
	})
}

// prefsPage is the settings page showing: its named card of rows.
func (a *app) prefsPage(c *ui.Context) {
	titles := map[prefsTab]string{
		prefsGeneral:    i18n.T("General"),
		prefsText:       i18n.T("Text"),
		prefsEngine:     i18n.T("OCR engine"),
		prefsPreprocess: i18n.T("Preprocessing"),
		prefsAPI:        i18n.T("HTTP API"),
		prefsUpdates:    i18n.T("Updates"),
	}
	ui.Scroll(c.Key("prefs-scroll-" + strconv.Itoa(int(a.prefsTab)))).Grow(1).
		Children(func() {
			ui.Column(c).Padding(22, 26, 22, 26).Gap(16).Children(func() {
				ui.Text(c, titles[a.prefsTab]).FontSize(19).FontWeight(700).TextColor(a.pal.text)
				ui.Column(c).Background(a.pal.card).Radius(12).Border(1, a.pal.hairline).
					Children(func() {
						switch a.prefsTab {
						case prefsText:
							a.textRows(c)
						case prefsEngine:
							a.engineRows(c)
						case prefsPreprocess:
							a.preprocessRows(c)
						case prefsAPI:
							a.apiRows(c)
						case prefsUpdates:
							a.updateRows(c)
						default:
							a.generalRows(c)
						}
					})
			})
		})
}

// settingRow is a row of a settings card: a name, a hint under it, and the
// control at the right.
func (a *app) settingRow(c *ui.Context, label, hint string, control func()) {
	a.settingRowTint(c, label, hint, a.pal.faint, control)
}

func (a *app) settingRowTint(c *ui.Context, label, hint string, hintColor ui.Color, control func()) {
	ui.Row(c).AlignItems(ui.Center).Padding(14, 16, 14, 16).Gap(16).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13).TextColor(a.pal.text)
			if hint != "" {
				ui.Text(c, hint).FontSize(11).TextColor(hintColor).Wrap()
			}
		})
		if control != nil {
			control()
		}
	})
}

func (a *app) rowDivider(c *ui.Context) {
	ui.Box(c).Height(1).Background(a.pal.hairline)
}

func (a *app) generalRows(c *ui.Context) {
	a.settingRow(c, i18n.T("Language"), "", func() {
		codes := []string{i18n.System, i18n.English, i18n.Chinese}
		labels := []string{"Follow the system", "English", "Chinese"}
		at := 0
		for i, code := range codes {
			if a.settings.Language == code {
				at = i
			}
		}
		if i, ok := a.choice(c, "set-lang", i18n.T("Language"), labels, at); ok {
			a.setLanguage(codes[i])
		}
	})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Appearance"), "", func() {
		codes := []string{"system", "light", "dark"}
		labels := []string{i18n.T("Follow the system"), i18n.T("Light"), i18n.T("Dark")}
		at := 0
		for i, code := range codes {
			if a.settings.Appearance == code {
				at = i
			}
		}
		if seg := ui.Segmented(c.Key("set-theme"), &at, labels...); seg.Changed() {
			a.setAppearance(codes[at])
		}
	})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Show tray icon"),
		i18n.T("Keeps MyOCR in the notification area."), func() {
			if sw := ui.Switch(c.Key("set-tray"), &a.settings.Tray); sw.Changed() {
				a.setTray(a.settings.Tray)
			}
		})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Keep running when closed"),
		i18n.T("Hides the window instead of quitting."), func() {
			sw := ui.Switch(c.Key("set-close-to-tray"), &a.settings.CloseToTray)
			sw.Disabled(!a.settings.Tray)
			if sw.Changed() {
				a.setCloseToTray(a.settings.CloseToTray)
			}
		})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Start at login"), "", func() {
		if sw := ui.Switch(c.Key("set-login"), &a.settings.Login); sw.Changed() {
			a.setLogin(a.settings.Login)
		}
	})
}

// updateRows is the updates page: the version, the feed, and the check
// and install of a newer one.
func (a *app) updateRows(c *ui.Context) {
	a.settingRow(c, i18n.T("Current version"), i18n.Tf("mygo %s", mygoVersion()), func() {
		ui.Text(c, "MyOCR "+appVersion()).FontSize(12).TextColor(a.pal.muted)
	})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Check for updates at launch"),
		i18n.T("Reads the release feed in the background."), func() {
			sw := ui.Switch(c.Key("set-auto-update"), &a.settings.AutoUpdate)
			sw.Disabled(!mygo.Updater.Enabled())
			if sw.Changed() {
				a.saveSettings()
				a.redraw()
			}
		})
	a.rowDivider(c)

	ui.Column(c).Padding(14, 16, 14, 16).Gap(8).Children(func() {
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, i18n.T("Update feed")).FontSize(13).TextColor(a.pal.text)
			ui.Text(c, i18n.T("Leave empty to use GitHub Releases.")).
				FontSize(11).TextColor(a.pal.faint).Wrap()
		})
		field := ui.TextInput(c.Key("set-update-url"), &a.settings.UpdateURL)
		if field.Changed() {
			a.settings.UpdateURL = strings.TrimSpace(a.settings.UpdateURL)
			a.saveSettings()
			a.applyUpdateSource()
			a.updState = updIdle
			a.redraw()
		}
	})
	a.rowDivider(c)

	label, color, busy := a.updateLabel()
	a.settingRowTint(c, i18n.T("Status"), label, color, func() {
		if busy {
			p := a.updProgress
			if p < 0 {
				p = 0
				ui.Progress(c, -1).Width(150)
				return
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Progress(c, p).Width(120)
				ui.Text(c, fmt.Sprintf("%d%%", int(p*100))).FontSize(12).TextColor(a.pal.muted)
			})
			return
		}
		switch a.updState {
		case updAvailable:
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if strings.TrimSpace(a.updNotes) != "" {
					if btn := ui.Button(c, i18n.T("What's new")); btn.Clicked() {
						a.updNotesOpen = true
					}
				}
				ui.Button(c, i18n.T("Install and Restart")).OnClick(a.installUpdate)
			})
		case updChecking:
		default:
			if sw := ui.Button(c, i18n.T("Check for Updates")); sw.Clicked() {
				a.checkUpdates(false)
			}
		}
	})

	ui.Modal(c, &a.updNotesOpen, func() {
		ui.Text(c, i18n.Tf("What's new in MyOCR %s", a.updVersion)).FontSize(15).Bold()
		ui.Scroll(c).Width(420).MaxHeight(320).Gap(6).Children(func() {
			for _, line := range cleanNoteLines(localizedNotes(a.updNotes)) {
				if line.head {
					ui.Text(c, line.text).Width(420).FontSize(12).Bold().TextColor(a.pal.text)
					continue
				}
				ui.Text(c, line.text).Width(420).FontSize(12).TextColor(a.pal.muted).Wrap()
			}
		})
		ui.Row(c).Justify(ui.End).Children(func() {
			if ui.PrimaryButton(c, i18n.T("Done")).Clicked() {
				a.updNotesOpen = false
			}
		})
	})
}

// updateLabel is the updates page's state, as words, color and whether a
// download runs.
func (a *app) updateLabel() (string, ui.Color, bool) {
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

func (a *app) textRows(c *ui.Context) {
	a.settingRow(c, i18n.T("Layout"), "", func() {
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
		if i, ok := a.choice(c, "set-layout", i18n.T("Layout"), labels, at); ok {
			a.setLayout(modes[i])
		}
	})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Copy after recognition"), "", func() {
		if sw := ui.Switch(c.Key("set-autocopy"), &a.settings.AutoCopy); sw.Changed() {
			a.saveSettings()
			a.redraw()
		}
	})
}

func (a *app) engineRows(c *ui.Context) {
	a.pathRow(c, "set-library", i18n.T("Library"),
		i18n.Tf("Bundled: %s", a.defaultLibrary()), &a.settings.Library, func() {
			a.settings.Library = strings.TrimSpace(a.settings.Library)
			a.engineChanged()
		}, a.browseLibrary)
	a.rowDivider(c)

	a.pathRow(c, "set-models", i18n.T("Models folder"),
		i18n.Tf("Bundled: %s", a.defaultModelsRoot()), &a.settings.ModelsRoot, func() {
			a.settings.ModelsRoot = strings.TrimSpace(a.settings.ModelsRoot)
			a.engineChanged()
		}, a.browseModels)
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Profile"), "", func() {
		if len(a.profiles) == 0 {
			ui.Text(c, i18n.T("No model profiles found.")).FontSize(12).TextColor(a.pal.danger)
			return
		}
		chosen := a.settings.Profile
		if chosen == "" || !contains(a.profiles, chosen) {
			chosen = a.profiles[0]
		}
		sel := ui.Select(c.Key("set-profile"), &chosen, a.profiles).
			Label(i18n.T("Model profile")).Width(220)
		if sel.Changed() && chosen != a.settings.Profile {
			a.settings.Profile = chosen
			a.engineChanged()
		}
	})
	a.rowDivider(c)

	tiny := tinyProfile(a.settings.Profile)
	chint, chintColor := a.computeHint()
	if tiny {
		chint, chintColor = i18n.T("Tiny models run on the CPU, where they are faster."), a.pal.faint
	}
	a.settingRowTint(c, i18n.T("Compute"), chint, chintColor, func() {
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
		seg := ui.Segmented(c.Key("set-compute"), &at, labels...)
		seg.Disabled(tiny)
		if seg.Changed() && !tiny {
			a.setCompute(codes[at])
		}
	})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Threads"), "", func() {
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
		sel := ui.Select(c.Key("set-threads"), &chosen, labels).Width(220)
		if sel.Changed() {
			for i, label := range labels {
				if label == chosen && values[i] != a.settings.Threads {
					a.settings.Threads = values[i]
					a.engineChanged()
				}
			}
		}
	})
	a.rowDivider(c)

	hint := a.engineNote
	if hint == "" {
		hint = a.eng.Status().Detail
	}
	if hint == "" && a.libVersion != "" {
		hint = "ppocr_capi " + a.libVersion
	}
	label, color := a.engineLabel()
	a.settingRow(c, i18n.T("Engine status"), hint, func() {
		ui.Row(c).Gap(10).Children(func() {
			ui.Box(c).Size(8, 8).Radius(4).Background(color)
			ui.Text(c, label).FontSize(12).TextColor(a.pal.text)
			ui.Button(c, i18n.T("Reload engine")).OnClick(a.reloadEngine)
		})
	})
}

// pathRow is a settings row of a file or folder path: the name and its hint
// above an input filling the card, and Browse beside it.
func (a *app) pathRow(c *ui.Context, key, label, hint string, value *string, changed func(), browse func()) {
	ui.Column(c).Padding(14, 16, 14, 16).Gap(8).Children(func() {
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13).TextColor(a.pal.text)
			ui.Text(c, hint).FontSize(11).TextColor(a.pal.faint).Wrap()
		})
		ui.Row(c).Gap(8).Children(func() {
			field := ui.TextInput(c.Key(key), value).Grow(1)
			if field.Changed() {
				changed()
			}
			ui.Button(c, i18n.T("Browse…")).OnClick(browse)
		})
	})
}

func (a *app) preprocessRows(c *ui.Context) {
	root := a.modelsRoot()
	_, docErr := ocr.OptionalModel(root, ocr.DocOrientationModel)
	_, unwarpErr := ocr.OptionalModel(root, ocr.UnwarpModel)
	_, textlineErr := ocr.OptionalModel(root, ocr.TextlineOrientationModel)

	a.toggleRow(c, "set-doc-ori", i18n.T("Document orientation"),
		&a.settings.DocOriented, docErr, ocr.DocOrientationModel)
	a.rowDivider(c)
	a.toggleRow(c, "set-unwarp", i18n.T("Document unwarping"),
		&a.settings.Unwarp, unwarpErr, ocr.UnwarpModel)
	a.rowDivider(c)
	a.toggleRow(c, "set-textline-ori", i18n.T("Text line orientation"),
		&a.settings.TextlineOriented, textlineErr, ocr.TextlineOrientationModel)
}

// toggleRow is a settings row of an option the engine needs a model for:
// off and greyed out when that model is missing, with the reason said.
func (a *app) toggleRow(c *ui.Context, key, label string, on *bool, missing error, model string) {
	hint := ""
	hintColor := a.pal.faint
	if missing != nil {
		hint = i18n.Tf("Missing %s", model)
		hintColor = a.pal.danger
	}
	a.settingRowTint(c, label, hint, hintColor, func() {
		sw := ui.Switch(c.Key(key), on)
		sw.Disabled(missing != nil)
		if sw.Changed() {
			a.engineChanged()
		}
	})
}

func (a *app) apiRows(c *ui.Context) {
	a.settingRow(c, i18n.T("Serve the HTTP API"),
		i18n.T("Let other programs recognize images over 127.0.0.1."), func() {
			if sw := ui.Switch(c.Key("set-api"), &a.settings.APIEnabled); sw.Changed() {
				a.saveSettings()
				a.startAPI()
				a.redraw()
			}
		})
	a.rowDivider(c)

	a.settingRow(c, i18n.T("Port"), "", func() {
		ui.Row(c).Gap(8).Children(func() {
			field := ui.TextInput(c.Key("set-api-port"), &a.apiPort).Width(90)
			if field.Submitted() {
				a.setAPIPort()
			}
			ui.Button(c, i18n.T("Apply")).OnClick(a.setAPIPort)
		})
	})
	a.rowDivider(c)

	label, color := i18n.T("The API is off."), a.pal.faint
	switch {
	case a.apiErr != "":
		label, color = a.apiErr, a.pal.danger
	case a.api != nil:
		label, color = i18n.Tf("Listening on %s", a.apiAddr), a.pal.success
	}
	ui.Row(c).AlignItems(ui.Center).Padding(14, 16, 14, 16).Gap(8).Children(func() {
		ui.Box(c).Size(8, 8).Radius(4).Background(color)
		ui.Text(c, label).FontSize(12).TextColor(color).Grow(1).Wrap()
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
func (a *app) section(c *ui.Context, title string, body func()) {
	ui.Column(c).Gap(8).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(700).TextColor(a.pal.muted)
		ui.Column(c).Background(a.pal.card).Radius(10).Border(1, a.pal.hairline).
			Padding(14, 14, 14, 14).Gap(10).Children(body)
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
func (a *app) computeHint() (string, ui.Color) {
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
