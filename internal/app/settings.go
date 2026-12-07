package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"myocr/internal/i18n"
	"myocr/internal/layout"
)

// Settings are the listener's choices, kept in settings.json in the user data
// directory.
type Settings struct {
	// Language is i18n.English, i18n.Chinese or i18n.System.
	Language string `json:"language"`
	// Appearance is "system", "light" or "dark".
	Appearance string `json:"appearance"`
	// Library is the ppocr_capi library; empty uses the bundled one.
	Library string `json:"library"`
	// ModelsRoot holds the model profiles; empty uses the bundled models.
	ModelsRoot string `json:"modelsRoot"`
	// Profile is the model profile's directory name.
	Profile string `json:"profile"`
	// Threads is the engine's intra-op thread count; 0 uses the library's
	// default.
	Threads int `json:"threads"`
	// Compute is the OCR backend: "auto", "cpu" or "gpu".
	Compute string `json:"compute"`
	// Optional preprocessing modules.
	DocOriented      bool `json:"docOriented"`
	Unwarp           bool `json:"unwarp"`
	TextlineOriented bool `json:"textlineOriented"`
	// Layout is the name of the text layout parser.
	Layout string `json:"layout"`
	// AutoCopy copies each recognition's text to the clipboard.
	AutoCopy bool `json:"autoCopy"`
	// APIEnabled serves OCR to other programs over HTTP on APIPort.
	APIEnabled bool `json:"apiEnabled"`
	APIPort    int  `json:"apiPort"`
	// Tray shows the app in the notification area.
	Tray bool `json:"tray"`
	// CloseToTray hides the window instead of quitting when it is closed.
	CloseToTray bool `json:"closeToTray"`
	// Login starts the app when the user logs in.
	Login bool `json:"login"`
	// AutoUpdate checks for updates when the app starts.
	AutoUpdate bool `json:"autoUpdate"`
	// UpdateURL serves the update manifests instead of GitHub Releases,
	// such as a mirror; empty uses the feed the app was built with.
	UpdateURL string `json:"updateURL"`
}

func defaultSettings() Settings {
	return Settings{
		Language:    i18n.System,
		Appearance:  "system",
		Profile:     "v6_tiny",
		Compute:     "auto",
		Layout:      string(layout.Default()),
		AutoCopy:    true,
		APIPort:     1224,
		Tray:        true,
		CloseToTray: true,
		AutoUpdate:  true,
	}
}

// resourcesDir is where the app's shipped files are. A development build in
// build/ finds the project's resources directory instead of its own.
func resourcesDir() string {
	dir, err := mygo.App.Path(mygo.PathResources)
	if err == nil {
		// A packaged app has the resources' contents there; a development
		// build in build/ leaves them in the project's resources directory.
		for _, candidate := range []string{dir, filepath.Join(dir, "resources")} {
			if dirExists(filepath.Join(candidate, "models")) || dirExists(filepath.Join(candidate, "native")) {
				return candidate
			}
		}
	}
	if wd, wdErr := os.Getwd(); wdErr == nil {
		if p := filepath.Join(wd, "resources"); dirExists(p) {
			return p
		}
	}
	if err != nil {
		return "resources"
	}
	return dir
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// userDataDir is where the app keeps what's the listener's.
func userDataDir() string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		dir = filepath.Join(os.TempDir(), "myocr")
	}
	return dir
}

func settingsPath() string { return filepath.Join(userDataDir(), "settings.json") }

func loadSettings() Settings {
	s := defaultSettings()
	if data, err := os.ReadFile(settingsPath()); err == nil {
		_ = json.Unmarshal(data, &s)
		// Settings files from before the tray keep its behavior, which
		// cannot be told from a false the file has.
		var keys map[string]json.RawMessage
		if json.Unmarshal(data, &keys) == nil {
			for _, k := range []string{"tray", "closeToTray", "autoUpdate"} {
				if _, ok := keys[k]; !ok {
					switch k {
					case "tray":
						s.Tray = true
					case "closeToTray":
						s.CloseToTray = true
					case "autoUpdate":
						s.AutoUpdate = true
					}
				}
			}
		}
	}
	if s.Language == "" {
		s.Language = i18n.System
	}
	if s.Appearance == "" {
		s.Appearance = "system"
	}
	if s.Profile == "" {
		s.Profile = "v6_tiny"
	}
	if s.Compute == "" {
		s.Compute = "auto"
	}
	s.Layout = string(layout.Parse(s.Layout))
	if s.APIPort == 0 {
		s.APIPort = 1224
	}
	return s
}

func (a *app) saveSettings() {
	if a.noSave {
		return
	}
	dir := userDataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(a.settings, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(settingsPath(), data, 0o644)
}

func (s Settings) applyAppearance() {
	src := mygo.ThemeSystem
	switch s.Appearance {
	case "light":
		src = mygo.ThemeLight
	case "dark":
		src = mygo.ThemeDark
	}
	if src != mygo.Theme.Source() {
		mygo.Theme.SetSource(src)
	}
}

// setLanguage speaks another language from now on; menus are made anew.
func (a *app) setLanguage(code string) {
	a.settings.Language = code
	i18n.SetLanguage(i18n.Resolve(code, preferredLanguages()))
	a.sigLangChoice.Set(langIndex(code))
	a.saveSettings()
	if a.win != nil {
		a.setMenu()
	}
	if a.lang != nil {
		a.lang.Set(i18n.Language())
	}
}

func (a *app) setAppearance(mode string) {
	a.settings.Appearance = mode
	a.sigAppearance.Set(appearanceIndex(mode))
	a.settings.applyAppearance()
	a.saveSettings()
}
