package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myocr/internal/api"
	"myocr/internal/capture"
	"myocr/internal/i18n"
	"myocr/internal/layout"
	"myocr/internal/ocr"
)

// appVersion is the version mygo build stamped into the executable, or
// "dev" for a plain go build.
func appVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}

// versionLabel is the version as the app shows it in its window.
func versionLabel() string {
	v := appVersion()
	if v == "dev" {
		return v
	}
	return "v" + v
}

type pageKind int

const (
	pageRecognize pageKind = iota
	pageBatch
)

// engine is what the app needs from OCR; tests replace it.
type engine interface {
	Configure(ocr.Config)
	Recognize([]byte) (*ocr.Result, error)
	Status() ocr.Status
	Warm() error
	Close()
}

// app is the state of the window. Everything in it is read and changed on the
// main thread: by the views, and by goroutines through post.
type app struct {
	win   *mygo.Window
	prefs *mygo.Window
	about *mygo.Window
	icon  []byte

	iconImg ui.ImageSource

	settings   Settings
	page       pageKind
	prefsTab   prefsTab
	pal        palette
	split      float32
	batchSplit float32
	toast      string
	toastWin   *mygo.Window
	postFn     func(func())
	noSave     bool

	eng        engine
	libVersion string
	engineNote string
	profiles   []string
	caps       ocr.Capabilities
	capsErr    string
	capsReady  bool

	img        *picture
	imgSource  ui.ImageSource
	zoom       float32 // manual preview scale; 0 fits the window
	panX, panY float32
	fitScale   float32 // fit scale of the last painted preview
	result     *ocr.Result
	resultText string
	resultTab  int
	selected   int
	busy       bool
	jobGen     uint64
	errText    string

	batch     []*batchItem
	batchSel  int
	batchBusy bool
	batchGen  uint64

	shot *shot

	api     *api.Server
	apiAddr string
	apiErr  string
	apiPort string

	tray     *mygo.Tray
	trayIcon []byte

	updState     updateState
	upd          *mygo.Update
	updVersion   string
	updNotes     string
	updNotesOpen bool
	updProgress  float64
	updErr       string
}

// Run runs the app until it quits. icon is the app's PNG.
func Run(icon []byte) error {
	// Opening the app again shows the running one's window.
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	mygo.App.SetName("MyOCR")

	iconImg, err := ui.DecodeImage(icon)
	if err != nil {
		return err
	}

	a := &app{
		icon: icon, iconImg: iconImg, eng: ocr.NewManager(),
		selected: -1, batchSel: -1, split: 62, batchSplit: 58,
	}
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		a.settings.applyAppearance()
		i18n.SetLanguage(i18n.Resolve(a.settings.Language, preferredLanguages()))
		a.applyEngineSettings()
		a.apiPort = strconv.Itoa(a.settings.APIPort)
		a.startAPI()
		a.applyUpdateSource()
		a.syncTray()
		if mygo.App.OpenAtLogin() != a.settings.Login {
			_ = mygo.App.SetOpenAtLogin(a.settings.Login)
		}
		a.win = a.newMainWindow()
		a.setMenu()
		if a.settings.AutoUpdate {
			go func() {
				time.Sleep(3 * time.Second)
				a.checkUpdates(true)
			}()
		}
		a.registerHotkey()
		a.refreshEngineInfo()
		go a.warmEngine()
		// The command line asks for a screenshot, the clipboard's image, or
		// files: one to recognize, several as a batch.
		screenshot, clipboard := false, false
		var files []string
		for _, arg := range os.Args[1:] {
			switch arg {
			case "--screenshot", "-screenshot":
				screenshot = true
			case "--clipboard", "-clipboard":
				clipboard = true
			default:
				if info, statErr := os.Stat(arg); statErr == nil && !info.IsDir() {
					files = append(files, arg)
				}
			}
		}
		switch {
		case screenshot:
			a.screenshotOCR()
		case clipboard:
			a.pasteImage()
		case len(files) == 1:
			a.openImageAsync(files[0])
		case len(files) > 1:
			a.showPage(pageBatch)
			a.loadPaths(files, true)
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.stopAPI()
		mygo.GlobalShortcut.Unregister("Alt+Shift+S")
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		a.eng.Close()
		a.saveSettings()
	})
	mygo.App.OnSecondInstance(func(paths []string, _ string) {
		if hasArg(paths, "--screenshot") {
			a.screenshotOCR()
			return
		}
		if hasArg(paths, "--clipboard") {
			a.showMain()
			a.showPage(pageRecognize)
			a.pasteImage()
			return
		}
		a.showMain()
	})
	mygo.App.OnActivate(func(bool) { a.showMain() })
	mygo.App.OnOpenFile(func(path string) { a.openImageAsync(path) })
	return mygo.App.Run()
}

// preferredLanguages are those the system prefers; tests replace it.
var preferredLanguages = func() []string { return mygo.App.PreferredLanguages() }

func (a *app) showMain() {
	if a.win == nil {
		return
	}
	if a.win.IsMinimized() {
		a.win.Restore()
	}
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
}

// post runs fn on the main thread and redraws the window.
func (a *app) post(fn func()) {
	if a.postFn != nil {
		a.postFn(fn)
		return
	}
	if a.win == nil {
		return
	}
	a.win.Update(func() {
		fn()
		a.redraw()
	})
}

func (a *app) redraw() {
	for _, w := range []*mygo.Window{a.win, a.prefs, a.about} {
		if w != nil && !w.IsDestroyed() {
			// TODO(mygo 1.0): w.Invalidate() only repaints in 1.0, and runs no view again: keep what the view shows in signals, and set them (from a goroutine, in c.Post or w.Update)
			w.Invalidate()
		}
	}
}

func (a *app) showPage(p pageKind) {
	a.page = p
	a.redraw()
}

func (a *app) showToast(message string) { a.showToastIn(a.win, message) }

// showToastIn shows message in the window it belongs to: a toast for the
// settings window must not appear behind it, in the main one.
func (a *app) showToastIn(win *mygo.Window, message string) {
	a.toast, a.toastWin = message, win
	a.redraw()
}

// flushToast draws the window's pending toast, if it is this window's.
func (a *app) flushToast(win *mygo.Window) {
	c := ui.Current()
	if a.toast == "" || a.toastWin != win {
		return
	}
	c.Toast(a.toast)
	a.toast, a.toastWin = "", nil
}

// libraryPath is the ppocr_capi shared library to load.
func (a *app) libraryPath() string {
	if p := os.Getenv("MYOCR_PPOCR_DLL"); p != "" {
		return p
	}
	if a.settings.Library != "" {
		return a.settings.Library
	}
	return filepath.Join(resourcesDir(), "native", ocr.LibraryName())
}

// modelsRoot is where the model profiles are.
func (a *app) modelsRoot() string {
	if p := os.Getenv("MYOCR_MODELS_DIR"); p != "" {
		return p
	}
	if a.settings.ModelsRoot != "" {
		return a.settings.ModelsRoot
	}
	return filepath.Join(resourcesDir(), "models")
}

// refreshEngineInfo lists the model profiles, reads the library version, and
// asks what the machine and library can do.
func (a *app) refreshEngineInfo() {
	a.profiles = ocr.Profiles(a.modelsRoot())
	lib := a.libraryPath()
	go func() {
		v, verr := ocr.Version(lib)
		caps, cerr := ocr.QueryCapabilities(lib)
		a.post(func() {
			if verr == nil {
				a.libVersion = v
			}
			if cerr == nil {
				a.caps, a.capsErr, a.capsReady = caps, "", true
			} else {
				a.caps, a.capsErr, a.capsReady = ocr.Capabilities{}, cerr.Error(), false
			}
		})
	}()
}

// parseCompute maps the setting to the library's compute backend.
func parseCompute(s string) ocr.Compute {
	switch s {
	case "cpu":
		return ocr.ComputeCPU
	case "gpu":
		return ocr.ComputeGPU
	}
	return ocr.ComputeAuto
}

// tinyProfile reports a model profile small enough that the GPU runs it
// slower than the CPU; those stay on the CPU.
func tinyProfile(profile string) bool {
	return strings.Contains(strings.ToLower(profile), "tiny")
}

// effectiveCompute is the backend the engine uses: the setting, except that a
// tiny profile stays on the CPU however the setting reads.
func (a *app) effectiveCompute() ocr.Compute {
	if tinyProfile(a.settings.Profile) {
		return ocr.ComputeCPU
	}
	return parseCompute(a.settings.Compute)
}

// applyEngineSettings points the engine at the configured library and models.
func (a *app) applyEngineSettings() {
	if list := ocr.Profiles(a.modelsRoot()); len(list) > 0 {
		a.profiles = list
		found := false
		for _, p := range list {
			if p == a.settings.Profile {
				found = true
				break
			}
		}
		if !found {
			a.settings.Profile = list[0]
			a.saveSettings()
		}
	} else {
		a.profiles = nil
	}
	cfg, err := a.engineConfig()
	if err != nil {
		a.engineNote = err.Error()
	} else {
		a.engineNote = ""
	}
	a.eng.Configure(cfg)
}

func (a *app) engineConfig() (ocr.Config, error) {
	cfg := ocr.Config{Library: a.libraryPath(), Threads: a.settings.Threads, Compute: a.effectiveCompute()}
	root := a.modelsRoot()
	det, rec, dict, err := ocr.ProfileDir(root, a.settings.Profile)
	if err != nil {
		return cfg, fmt.Errorf("%s: %w", i18n.T("No OCR models found"), err)
	}
	cfg.DetModel, cfg.RecModel, cfg.Dict = det, rec, dict

	var missing []string
	if a.settings.DocOriented {
		if p, err := ocr.OptionalModel(root, ocr.DocOrientationModel); err == nil {
			cfg.Modules.DocOrientation = p
		} else {
			missing = append(missing, ocr.DocOrientationModel)
		}
	}
	if a.settings.Unwarp {
		if p, err := ocr.OptionalModel(root, ocr.UnwarpModel); err == nil {
			cfg.Modules.Unwarp = p
		} else {
			missing = append(missing, ocr.UnwarpModel)
		}
	}
	if a.settings.TextlineOriented {
		if p, err := ocr.OptionalModel(root, ocr.TextlineOrientationModel); err == nil {
			cfg.Modules.TextlineOrientation = p
		} else {
			missing = append(missing, ocr.TextlineOrientationModel)
		}
	}
	if len(missing) > 0 {
		return cfg, fmt.Errorf("%s: %s", i18n.T("Missing preprocessing models"), strings.Join(missing, ", "))
	}
	return cfg, nil
}

func (a *app) warmEngine() {
	err := a.eng.Warm()
	a.post(func() {
		if err != nil {
			a.engineNote = err.Error()
		} else {
			a.engineNote = ""
		}
	})
}

func hasArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}

// registerHotkey takes a screenshot from anywhere with Alt+Shift+S, where
// the platform can take one.
func (a *app) registerHotkey() {
	if !capture.Supported() {
		return
	}
	if err := mygo.GlobalShortcut.Register("Alt+Shift+S", func() { a.post(a.screenshotOCR) }); err != nil {
		a.showToast(err.Error())
	}
}

func (a *app) layoutMode() layout.Mode { return layout.Parse(a.settings.Layout) }

// applyLayout lays the results the app holds out anew, and tells the API.
func (a *app) applyLayout() {
	mode := a.layoutMode()
	if a.result != nil {
		a.resultText = layout.Text(a.result, mode)
	}
	for _, it := range a.batch {
		if it.result != nil {
			it.text = layout.Text(it.result, mode)
		}
	}
	if a.api != nil {
		a.api.SetLayout(mode)
	}
}

// startAPI closes the API server, then opens it if the settings ask for it.
func (a *app) startAPI() {
	a.stopAPI()
	a.apiErr = ""
	if !a.settings.APIEnabled {
		return
	}
	srv := api.New(a.eng, a.layoutMode())
	addr, err := srv.Start(a.settings.APIPort)
	if err != nil {
		a.apiErr = err.Error()
		return
	}
	a.api = srv
	a.apiAddr = addr
}

func (a *app) stopAPI() {
	if a.api != nil {
		_ = a.api.Stop()
		a.api = nil
	}
	a.apiAddr = ""
}

// engineLabel is the engine status in the listener's language.
func (a *app) engineLabel() (string, style.Color) {
	st := a.eng.Status()
	switch st.State {
	case ocr.Loading:
		return i18n.T("Loading models…"), a.pal.muted
	case ocr.Ready:
		return i18n.T("Engine ready"), a.pal.success
	case ocr.Failed:
		return i18n.T("Engine failed"), a.pal.danger
	}
	return i18n.T("Engine not loaded"), a.pal.faint
}

func mygoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	for _, d := range info.Deps {
		if d.Path == "github.com/egoist/mygo" {
			return strings.TrimPrefix(d.Version, "v")
		}
	}
	return "dev"
}
