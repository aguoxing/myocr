package app

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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

func (a *app) settingsView(tab prefsTab) {
	ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
		a.prefsNav(tab)
		a.prefsPage(tab)
	})
}

// prefsNav is the sidebar of the settings window: the pages, as icons and
// names, with the one showing picked out.
func (a *app) prefsNav(sel prefsTab) {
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
	ui.Column().Style(s.Width(200), s.Background(clrSidebar), s.Padding(12, 10, 12, 10), s.Gap(2)).
		Children(func() {
			for _, it := range items {
				a.prefsNavItem(sel, it.tab, it.icon, it.name)
			}
		})
}

func (a *app) prefsNavItem(sel, tab prefsTab, icon *ui.SVG, label string) {
	b := ui.ButtonBase().
		Style(s.Height(38), s.Radius(8), s.Padding(0, 12, 0, 12), s.Gap(10), s.Justify(s.Start), s.Align(s.Center),
			s.TextColor(clrText), s.Hover(s.Background(clrHover))).
		Label(label)
	iconColor := clrMuted
	if sel == tab {
		b.Style(s.Background(clrHover))
		iconColor = clrAccent
	}
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(17), s.Height(17), s.TextColor(iconColor))
		ui.Text(label).Style(s.FontSize(13), s.TextColor(clrText))
	})
	b.OnClick(func() {
		a.prefsTab.Set(tab)
	})
}

// prefsPage is the settings page showing: its named card of rows.
func (a *app) prefsPage(tab prefsTab) {
	titles := map[prefsTab]string{
		prefsGeneral:    i18n.T("General"),
		prefsText:       i18n.T("Text"),
		prefsEngine:     i18n.T("OCR engine"),
		prefsPreprocess: i18n.T("Preprocessing"),
		prefsAPI:        i18n.T("HTTP API"),
		prefsUpdates:    i18n.T("Updates"),
	}
	ui.ScrollView().Key("prefs-scroll-" + strconv.Itoa(int(tab))).Style(s.Grow(1)).
		Children(func() {
			ui.Column().Style(s.Padding(22, 26, 22, 26), s.Gap(16)).Children(func() {
				ui.Text(titles[tab]).Style(s.FontSize(19), s.FontWeight(700), s.TextColor(clrText))
				ui.Column().Style(s.Background(clrCard), s.Radius(12), s.BorderWidth(1), s.BorderColor(clrHairline)).
					Children(func() {
						switch tab {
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
	a.settingRowAt(label, staticText(hint), nil, control)
}

// settingRowHint is settingRow with a hint that the view follows, and its
// color.
func (a *app) settingRowHint(label string, hint func() string, hintColor func() s.Color, control func()) {
	a.settingRowAt(label, hint, hintColor, control)
}

func staticText(v string) func() string {
	if v == "" {
		return nil
	}
	return func() string { return v }
}

func (a *app) settingRowAt(label string, hint func() string, hintColor func() s.Color, control func()) {
	ui.Row().Style(s.Align(s.Center), s.Padding(14, 16, 14, 16), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text(label).Style(s.FontSize(13), s.TextColor(clrText))
			if hint != nil {
				ui.Show(func() bool { return hint() != "" }, func() {
					t := ui.Text(hint).Style(s.FontSize(11))
					if hintColor != nil {
						t.Style(s.TextColor(hintColor))
					} else {
						t.Style(s.TextColor(clrFaint))
					}
				})
			}
		})
		if control != nil {
			control()
		}
	})
}

func (a *app) rowDivider() {
	ui.Box().Style(s.Height(1), s.Background(clrHairline))
}

func (a *app) generalRows() {
	a.settingRow(i18n.T("Language"), "", func() {
		codes := []string{i18n.System, i18n.English, i18n.Chinese}
		labels := []string{"Follow the system", "English", "Chinese"}
		a.choice("set-lang", i18n.T("Language"), labels, a.sigLangChoice.Peek(), func(i int) {
			a.setLanguage(codes[i])
		})
	})
	a.rowDivider()

	a.settingRow(i18n.T("Appearance"), "", func() {
		codes := []string{"system", "light", "dark"}
		labels := []string{i18n.T("Follow the system"), i18n.T("Light"), i18n.T("Dark")}
		ui.Segmented(a.sigAppearance, labels...).Key("set-theme").OnChange(func() {
			a.setAppearance(codes[a.sigAppearance.Peek()])
		})
	})
	a.rowDivider()

	a.settingRow(i18n.T("Show tray icon"),
		i18n.T("Keeps MyOCR in the notification area."), func() {
			sw := ui.Switch(a.sigTray, "").Key("set-tray")
			sw.OnChange(func() {
				a.setTray(a.sigTray.Peek())
			})
		})
	a.rowDivider()

	a.settingRow(i18n.T("Keep running when closed"),
		i18n.T("Hides the window instead of quitting."), func() {
			sw := ui.Switch(a.sigCloseToTray, "").Key("set-close-to-tray")
			sw.Disabled(func() bool { return !a.sigTray.Get() })
			sw.OnChange(func() {
				a.setCloseToTray(a.sigCloseToTray.Peek())
			})
		})
	a.rowDivider()

	a.settingRow(i18n.T("Start at login"), "", func() {
		sw := ui.Switch(a.sigLogin, "").Key("set-login")
		sw.OnChange(func() {
			a.setLogin(a.sigLogin.Peek())
		})
	})
}

// updateRows is the updates page: the version, the feed, and the check
// and install of a newer one.
func (a *app) updateRows() {
	a.settingRow(i18n.T("Current version"), i18n.Tf("mygo %s", mygoVersion()), func() {
		ui.Text("MyOCR "+appVersion()).Style(s.FontSize(12), s.TextColor(clrMuted))
	})
	a.rowDivider()

	a.settingRow(i18n.T("Check for updates at launch"),
		i18n.T("Reads the release feed in the background."), func() {
			sw := ui.Switch(a.sigAutoUpdate, "").Key("set-auto-update")
			sw.Disabled(func() bool { return !mygo.Updater.Enabled() })
			sw.OnChange(func() {
				a.settings.AutoUpdate = a.sigAutoUpdate.Peek()
				a.saveSettings()
			})
		})
	a.rowDivider()

	ui.Column().Style(s.Padding(14, 16, 14, 16), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Gap(3)).Children(func() {
			ui.Text(i18n.T("Update feed")).Style(s.FontSize(13), s.TextColor(clrText))
			ui.Text(i18n.T("Leave empty to use GitHub Releases.")).
				Style(s.FontSize(11), s.TextColor(clrFaint))
		})
		ui.TextInput(a.sigUpdateURL).Key("set-update-url").OnChange(func() {
			a.settings.UpdateURL = strings.TrimSpace(a.sigUpdateURL.Peek())
			a.saveSettings()
			a.applyUpdateSource()
			a.updState.Set(updIdle)
		})
	})
	a.rowDivider()

	a.updateStatusRow()

	ui.Dialog(a.updNotesOpen, func(panel ui.Element) {
		ui.Text(i18n.Tf("What's new in MyOCR %s", a.updVersion.Peek())).
			Style(s.FontSize(15), s.FontWeight(s.Bold))
		ui.ScrollView().Style(s.Width(420), s.MaxHeight(320), s.Gap(6)).Children(func() {
			for _, line := range cleanNoteLines(localizedNotes(a.updNotes.Peek())) {
				if line.head {
					ui.Text(line.text).Style(s.Width(420), s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(clrText))
					continue
				}
				ui.Text(line.text).Style(s.Width(420), s.FontSize(12), s.TextColor(clrMuted))
			}
		})
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.PrimaryButton(i18n.T("Done")).OnClick(func() {
				a.updNotesOpen.Set(false)
			})
		})
	})
}

// updateStatusRow is the updates page's state and the buttons to act on it.
func (a *app) updateStatusRow() {
	ui.Row().Style(s.Align(s.Center), s.Padding(14, 16, 14, 16), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("Status")).Style(s.FontSize(13), s.TextColor(clrText))
			ui.Text(func() string {
				label, _, _ := a.updateLabel()
				return label
			}).Style(s.FontSize(11), s.TextColor(func() s.Color {
				_, color, _ := a.updateLabel()
				return color
			}))
		})
		ui.Dynamic(func() {
			_, _, busy := a.updateLabel()
			if busy {
				p := a.updProgress.Get()
				if p < 0 {
					ui.ProgressBar(-1).Style(s.Width(150))
					return
				}
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.ProgressBar(p).Style(s.Width(120))
					ui.Textf("%d%%", int(p*100)).Style(s.FontSize(12), s.TextColor(clrMuted))
				})
				return
			}
			switch a.updState.Get() {
			case updAvailable:
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					if strings.TrimSpace(a.updNotes.Peek()) != "" {
						ui.Button(i18n.T("What's new")).OnClick(func() {
							a.updNotesOpen.Set(true)
						})
					}
					ui.Button(i18n.T("Install and Restart")).OnClick(a.installUpdate)
				})
			case updChecking:
			default:
				ui.Button(i18n.T("Check for Updates")).OnClick(func() {
					a.checkUpdates(false)
				})
			}
		})
	})
}

// updateLabel is the updates page's state, as words, color and whether a
// download runs.
func (a *app) updateLabel() (string, s.Color, bool) {
	switch a.updState.Get() {
	case updChecking:
		return i18n.T("Checking for updates…"), clrMuted, false
	case updCurrent:
		return i18n.T("You're on the latest version."), clrSuccess, false
	case updAvailable:
		return i18n.Tf("Version %s is available.", a.updVersion.Get()), clrAccent, false
	case updDownloading:
		p := a.updProgress.Get()
		if p < 0 {
			return i18n.T("Downloading the update…"), clrMuted, true
		}
		return i18n.Tf("Downloading the update… %d%%", int(p*100)), clrMuted, true
	case updFailed:
		return a.updErr.Get(), clrDanger, false
	}
	if !mygo.Updater.Enabled() {
		return i18n.T("Updates are not enabled in this build."), clrFaint, false
	}
	return i18n.T("Not checked yet."), clrFaint, false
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
		a.choice("set-layout", i18n.T("Layout"), labels, a.sigLayout.Peek(), func(i int) {
			a.setLayout(modes[i])
		})
	})
	a.rowDivider()

	a.settingRow(i18n.T("Copy after recognition"), "", func() {
		sw := ui.Switch(a.sigAutoCopy, "").Key("set-autocopy")
		sw.OnChange(func() {
			a.settings.AutoCopy = a.sigAutoCopy.Peek()
			a.saveSettings()
		})
	})
}

func (a *app) engineRows() {
	a.pathRow("set-library", i18n.T("Library"),
		i18n.Tf("Bundled: %s", a.defaultLibrary()), a.sigLibrary, "library", a.browseLibrary)
	a.rowDivider()

	a.pathRow("set-models", i18n.T("Models folder"),
		i18n.Tf("Bundled: %s", a.defaultModelsRoot()), a.sigModelsRoot, "models", a.browseModels)
	a.rowDivider()

	a.settingRow(i18n.T("Profile"), "", func() {
		ui.Show(func() bool { return len(a.profiles.Get()) == 0 }, func() {
			ui.Text(i18n.T("No model profiles found.")).Style(s.FontSize(12), s.TextColor(clrDanger))
		}, func() {
			ui.DynamicOn(func() string { return strings.Join(a.profiles.Get(), "\x00") }, func(string) {
				list := a.profiles.Peek()
				if len(list) == 0 {
					return
				}
				chosen := a.sigProfile.Peek()
				if chosen == "" || !contains(list, chosen) {
					chosen = list[0]
				}
				sel := ui.NewSignal(chosen)
				ui.Select(sel, list).Key("set-profile").
					Label(i18n.T("Model profile")).Style(s.Width(220)).OnChange(func() {
					a.setProfile(sel.Peek())
				})
			})
		})
	})
	a.rowDivider()

	ui.DynamicOn(func() string { return a.sigProfile.Get() }, func(string) {
		a.computeRow()
	})
	a.rowDivider()

	a.settingRow(i18n.T("Threads"), "", func() {
		values := []int{0, 1, 2, 4, 8, 12, 16}
		labels := make([]string, len(values))
		at := a.sigThreads.Peek()
		if at < 0 || at >= len(values) {
			at = 0
		}
		for i, v := range values {
			if v == 0 {
				labels[i] = i18n.T("Auto")
			} else {
				labels[i] = fmt.Sprint(v)
			}
		}
		chosen := ui.NewSignal(labels[at])
		ui.Select(chosen, labels).Key("set-threads").Style(s.Width(220)).OnChange(func() {
			for i, label := range labels {
				if label == chosen.Peek() {
					a.setThreads(values[i])
					return
				}
			}
		})
	})
	a.rowDivider()

	a.engineStatusRow()
}

// computeRow is the compute setting, with the machine's answer under it; the
// view makes it anew as the profile changes, which decides whether it can.
func (a *app) computeRow() {
	a.settingRowHint(i18n.T("Compute"), func() string {
		if tinyProfile(a.sigProfile.Get()) {
			return i18n.T("Tiny models run on the CPU, where they are faster.")
		}
		hint, _ := a.computeHint()
		return hint
	}, func() s.Color {
		if tinyProfile(a.sigProfile.Get()) {
			return clrFaint
		}
		_, color := a.computeHint()
		return color
	}, func() {
		codes := []string{"auto", "cpu", "gpu"}
		labels := []string{i18n.T("Auto"), "CPU", i18n.T("GPU")}
		at := a.sigCompute.Peek()
		if at < 0 || at >= len(codes) {
			at = 0
		}
		if tinyProfile(a.sigProfile.Get()) {
			at = 1 // shown as CPU, which is what runs
		}
		seg := ui.Segmented(a.sigCompute, labels...).Key("set-compute")
		seg.Disabled(tinyProfile(a.sigProfile.Get()))
		seg.OnChange(func() {
			if tinyProfile(a.sigProfile.Peek()) {
				return
			}
			a.setCompute(codes[a.sigCompute.Peek()])
		})
	})
}

func (a *app) engineStatusRow() {
	hint := func() string {
		a.statusTick.Get()
		if note := a.engineNote.Get(); note != "" {
			return note
		}
		if detail := a.eng.Status().Detail; detail != "" {
			return detail
		}
		if lib := a.libVersion.Get(); lib != "" {
			return "ppocr_capi " + lib
		}
		return ""
	}
	a.settingRowHint(i18n.T("Engine status"), hint, nil, func() {
		ui.Row().Style(s.Gap(10)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4),
				s.Background(func() s.Color { _, c := a.engineLabel(); return c }))
			ui.Text(func() string {
				label, _ := a.engineLabel()
				return label
			}).Style(s.FontSize(12), s.TextColor(clrText))
			ui.Button(i18n.T("Reload engine")).OnClick(a.reloadEngine)
		})
	})
}

// pathRow is a settings row of a file or folder path: the name and its hint
// above an input filling the card, and Browse beside it.
func (a *app) pathRow(key, label, hint string, value *ui.Signal[string], which string, browse func()) {
	ui.Column().Style(s.Padding(14, 16, 14, 16), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Gap(3)).Children(func() {
			ui.Text(label).Style(s.FontSize(13), s.TextColor(clrText))
			ui.Text(hint).Style(s.FontSize(11), s.TextColor(clrFaint))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			input := ui.TextInput(value)
			input.Key(key).Style(s.Grow(1))
			input.OnChange(func() {
				v := strings.TrimSpace(value.Peek())
				switch which {
				case "library":
					a.settings.Library = v
				case "models":
					a.settings.ModelsRoot = v
				}
				a.saveSettings()
			})
			input.OnSubmit(func() {
				value.Set(strings.TrimSpace(value.Peek()))
				a.engineChanged()
			})
			ui.Button(i18n.T("Browse…")).OnClick(browse)
		})
	})
}

func (a *app) preprocessRows() {
	ui.DynamicOn(func() string { return a.sigModelsRoot.Get() }, func(string) {
		root := a.modelsRoot()
		_, docErr := ocr.OptionalModel(root, ocr.DocOrientationModel)
		_, unwarpErr := ocr.OptionalModel(root, ocr.UnwarpModel)
		_, textlineErr := ocr.OptionalModel(root, ocr.TextlineOrientationModel)

		a.toggleRow("set-doc-ori", i18n.T("Document orientation"),
			a.sigDocOriented, docErr, ocr.DocOrientationModel, func(on bool) {
				a.settings.DocOriented = on
			})
		a.rowDivider()
		a.toggleRow("set-unwarp", i18n.T("Document unwarping"),
			a.sigUnwarp, unwarpErr, ocr.UnwarpModel, func(on bool) {
				a.settings.Unwarp = on
			})
		a.rowDivider()
		a.toggleRow("set-textline-ori", i18n.T("Text line orientation"),
			a.sigTextlineOriented, textlineErr, ocr.TextlineOrientationModel, func(on bool) {
				a.settings.TextlineOriented = on
			})
	})
}

// toggleRow is a settings row of an option the engine needs a model for:
// off and greyed out when that model is missing, with the reason said.
func (a *app) toggleRow(key, label string, on *ui.Signal[bool], missing error, model string, apply func(bool)) {
	var hint func() string
	var hintColor func() s.Color
	if missing != nil {
		hint = func() string { return i18n.Tf("Missing %s", model) }
		hintColor = func() s.Color { return clrDanger }
	}
	a.settingRowHint(label, hint, hintColor, func() {
		sw := ui.Switch(on, "").Key(key)
		sw.Disabled(missing != nil)
		sw.OnChange(func() {
			apply(on.Peek())
			a.engineChanged()
		})
	})
}

func (a *app) apiRows() {
	a.settingRow(i18n.T("Serve the HTTP API"),
		i18n.T("Let other programs recognize images over 127.0.0.1."), func() {
			sw := ui.Switch(a.sigAPIEnabled, "").Key("set-api")
			sw.OnChange(func() {
				a.settings.APIEnabled = a.sigAPIEnabled.Peek()
				a.saveSettings()
				a.startAPI()
			})
		})
	a.rowDivider()

	a.settingRow(i18n.T("Port"), "", func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			input := ui.TextInput(a.sigAPIPort)
			input.Key("set-api-port").Style(s.Width(90))
			input.OnSubmit(a.setAPIPort)
			ui.Button(i18n.T("Apply")).OnClick(a.setAPIPort)
		})
	})
	a.rowDivider()

	ui.Row().Style(s.Align(s.Center), s.Padding(14, 16, 14, 16), s.Gap(8)).Children(func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(func() s.Color {
			switch {
			case a.apiErr.Get() != "":
				return clrDanger
			case a.apiAddr.Get() != "":
				return clrSuccess
			}
			return clrFaint
		}))
		ui.Text(func() string {
			switch {
			case a.apiErr.Get() != "":
				return a.apiErr.Get()
			case a.apiAddr.Get() != "":
				return i18n.Tf("Listening on %s", a.apiAddr.Get())
			}
			return i18n.T("The API is off.")
		}).Style(s.FontSize(12), s.TextColor(func() s.Color {
			switch {
			case a.apiErr.Get() != "":
				return clrDanger
			case a.apiAddr.Get() != "":
				return clrSuccess
			}
			return clrFaint
		}), s.Grow(1))
	})
}

// setLayout lays out the results the app holds in the chosen way.
func (a *app) setLayout(mode layout.Mode) {
	a.settings.Layout = string(mode)
	a.sigLayout.Set(layoutIndex(a.settings.Layout))
	a.saveSettings()
	a.applyLayout()
}

func (a *app) setThreads(n int) {
	if n == a.settings.Threads {
		return
	}
	a.settings.Threads = n
	a.sigThreads.Set(threadsIndex(n))
	a.engineChanged()
}

func (a *app) setProfile(profile string) {
	if profile == a.settings.Profile {
		return
	}
	a.settings.Profile = profile
	a.sigProfile.Set(profile)
	a.engineChanged()
}

func (a *app) setAPIPort() {
	port, err := strconv.Atoi(strings.TrimSpace(a.sigAPIPort.Peek()))
	if err != nil || port < 1 || port > 65535 {
		a.showToastIn(a.prefs, i18n.T("The port must be a number from 1 to 65535"))
		return
	}
	a.sigAPIPort.Set(strconv.Itoa(port))
	if port == a.settings.APIPort {
		return
	}
	a.settings.APIPort = port
	a.saveSettings()
	a.startAPI()
}

// section is a named card, for the about window.
func (a *app) section(title string, body func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(700), s.TextColor(clrMuted))
		ui.Column().Style(s.Background(clrCard), s.Radius(10), s.BorderWidth(1), s.BorderColor(clrHairline), s.Padding(14, 14, 14, 14), s.Gap(10)).Children(body)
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
			a.sigLibrary.Set(paths[0])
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
			a.sigModelsRoot.Set(paths[0])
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
	go a.warmEngine()
}

func (a *app) reloadEngine() {
	a.engineChanged()
	a.showToastIn(a.prefs, i18n.T("Reloading the engine…"))
}

// computeHint tells what the machine can do for the compute setting: the GPU
// found, or that only the CPU is available.
func (a *app) computeHint() (string, s.Color) {
	m := a.machine.Get()
	if m.err != "" {
		return i18n.T("GPU status unknown"), clrFaint
	}
	if !m.ready {
		return "", clrFaint
	}
	if !m.caps.GPUAvailable {
		return i18n.T("No usable GPU; runs on CPU."), clrFaint
	}
	name := m.caps.GPUName
	if name == "" {
		return i18n.T("GPU available"), clrSuccess
	}
	return i18n.Tf("GPU: %s", name), clrSuccess
}

func (a *app) setCompute(code string) {
	if code == a.settings.Compute {
		return
	}
	a.settings.Compute = code
	a.sigCompute.Set(computeIndex(code))
	a.engineChanged()
}
