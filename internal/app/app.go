package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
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

// capabilities is what the machine and the library can do, as the settings
// show it once it is known.
type capabilities struct {
	ready bool
	caps  ocr.Capabilities
	err   string
}

// app is the state of the window. What the views show lives in signals, read
// by the bindings and set on the main thread: by the views, and by goroutines
// through post. The rest is read and changed on the main thread alone.
type app struct {
	win   *mygo.Window
	prefs *mygo.Window
	about *mygo.Window
	icon  []byte

	iconImg ui.ImageSource

	settings Settings

	page       *ui.Signal[pageKind]
	prefsTab   *ui.Signal[prefsTab]
	lang       *ui.Signal[string]
	split      *ui.Signal[float32]
	batchSplit *ui.Signal[float32]

	// The settings as the settings window's controls hold them.
	sigLangChoice                                  *ui.Signal[int]
	sigAppearance                                  *ui.Signal[int]
	sigLayout                                      *ui.Signal[int]
	sigThreads                                     *ui.Signal[int]
	sigCompute                                     *ui.Signal[int]
	sigProfile                                     *ui.Signal[string]
	sigDocOriented, sigUnwarp, sigTextlineOriented *ui.Signal[bool]
	sigTray, sigCloseToTray, sigLogin              *ui.Signal[bool]
	sigAutoCopy, sigAutoUpdate                     *ui.Signal[bool]
	sigAPIEnabled                                  *ui.Signal[bool]
	sigLibrary, sigModelsRoot, sigUpdateURL        *ui.Signal[string]
	sigAPIPort                                     *ui.Signal[string]

	toast    string
	toastWin *mygo.Window
	ctxMain  *ui.Context
	ctxPrefs *ui.Context
	ctxAbout *ui.Context

	postFn func(func())
	noSave bool

	eng        engine
	statusTick *ui.Signal[uint64]
	libVersion *ui.Signal[string]
	engineNote *ui.Signal[string]
	profiles   *ui.Signal[[]string]
	machine    *ui.Signal[capabilities]

	img          *ui.Signal[*picture]
	imgSrc       ui.ImageSource
	zoom         *ui.Signal[float32] // manual preview scale; 0 fits the window
	panning      *ui.Signal[bool]
	panX, panY   float32
	fitScale     float32 // fit scale of the last painted preview
	previewEl    ui.Element
	dragX, dragY float32
	result       *ui.Signal[*ocr.Result]
	resultText   *ui.Signal[string]
	resultTab    *ui.Signal[int]
	selected     *ui.Signal[int]
	busy         *ui.Signal[bool]
	jobGen       uint64
	errText      *ui.Signal[string]

	batch     *ui.Signal[[]*batchItem]
	batchSel  *ui.Signal[int]
	batchBusy *ui.Signal[bool]
	batchGen  uint64

	shot *shot

	api     *api.Server
	apiAddr *ui.Signal[string]
	apiErr  *ui.Signal[string]

	tray     *mygo.Tray
	trayIcon []byte

	upd          *mygo.Update
	updState     *ui.Signal[updateState]
	updVersion   *ui.Signal[string]
	updNotes     *ui.Signal[string]
	updNotesOpen *ui.Signal[bool]
	updProgress  *ui.Signal[float64]
	updErr       *ui.Signal[string]
}

// initSignals makes the signals the views bind to, from the settings and the
// language as they are.
func (a *app) initSignals() {
	a.page = ui.NewSignal(pageRecognize)
	a.prefsTab = ui.NewSignal(prefsGeneral)
	a.lang = ui.NewSignal(i18n.Language())
	a.split = ui.NewSignal[float32](62)
	a.batchSplit = ui.NewSignal[float32](58)

	a.sigLangChoice = ui.NewSignal(langIndex(a.settings.Language))
	a.sigAppearance = ui.NewSignal(appearanceIndex(a.settings.Appearance))
	a.sigLayout = ui.NewSignal(layoutIndex(a.settings.Layout))
	a.sigThreads = ui.NewSignal(threadsIndex(a.settings.Threads))
	a.sigCompute = ui.NewSignal(computeIndex(a.settings.Compute))
	a.sigProfile = ui.NewSignal(a.settings.Profile)
	a.sigDocOriented = ui.NewSignal(a.settings.DocOriented)
	a.sigUnwarp = ui.NewSignal(a.settings.Unwarp)
	a.sigTextlineOriented = ui.NewSignal(a.settings.TextlineOriented)
	a.sigTray = ui.NewSignal(a.settings.Tray)
	a.sigCloseToTray = ui.NewSignal(a.settings.CloseToTray)
	a.sigLogin = ui.NewSignal(a.settings.Login)
	a.sigAutoCopy = ui.NewSignal(a.settings.AutoCopy)
	a.sigAutoUpdate = ui.NewSignal(a.settings.AutoUpdate)
	a.sigAPIEnabled = ui.NewSignal(a.settings.APIEnabled)
	a.sigLibrary = ui.NewSignal(a.settings.Library)
	a.sigModelsRoot = ui.NewSignal(a.settings.ModelsRoot)
	a.sigUpdateURL = ui.NewSignal(a.settings.UpdateURL)
	a.sigAPIPort = ui.NewSignal(strconv.Itoa(a.settings.APIPort))

	a.statusTick = ui.NewSignal[uint64](0)
	a.libVersion = ui.NewSignal("")
	a.engineNote = ui.NewSignal("")
	a.profiles = ui.NewSignalFunc([]string(nil), func(x, y []string) bool { return slices.Equal(x, y) })
	a.machine = ui.NewSignal(capabilities{})

	a.img = ui.NewSignal[*picture](nil)
	a.zoom = ui.NewSignal[float32](0)
	a.panning = ui.NewSignal(false)
	a.result = ui.NewSignal[*ocr.Result](nil)
	a.resultText = ui.NewSignal("")
	a.resultTab = ui.NewSignal(0)
	a.selected = ui.NewSignal(-1)
	a.busy = ui.NewSignal(false)
	a.errText = ui.NewSignal("")

	a.batch = ui.NewSignalFunc([]*batchItem(nil), func(x, y []*batchItem) bool { return slices.Equal(x, y) })
	a.batchSel = ui.NewSignal(-1)
	a.batchBusy = ui.NewSignal(false)

	a.apiAddr = ui.NewSignal("")
	a.apiErr = ui.NewSignal("")

	a.updState = ui.NewSignal(updIdle)
	a.updVersion = ui.NewSignal("")
	a.updNotes = ui.NewSignal("")
	a.updNotesOpen = ui.NewSignal(false)
	a.updProgress = ui.NewSignal[float64](0)
	a.updErr = ui.NewSignal("")
}

func langIndex(code string) int {
	for i, c := range []string{i18n.System, i18n.English, i18n.Chinese} {
		if c == code {
			return i
		}
	}
	return 0
}

func appearanceIndex(code string) int {
	switch code {
	case "light":
		return 1
	case "dark":
		return 2
	}
	return 0
}

func layoutIndex(code string) int {
	modes := layout.Modes()
	for i, m := range modes {
		if string(m) == code {
			return i
		}
	}
	return 0
}

func threadsIndex(n int) int {
	values := []int{0, 1, 2, 4, 8, 12, 16}
	for i, v := range values {
		if v == n {
			return i
		}
	}
	return 0
}

func computeIndex(code string) int {
	switch code {
	case "cpu":
		return 1
	case "gpu":
		return 2
	}
	return 0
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

	a := &app{icon: icon, iconImg: iconImg, eng: ocr.NewManager()}
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		a.initSignals()
		a.settings.applyAppearance()
		i18n.SetLanguage(i18n.Resolve(a.settings.Language, preferredLanguages()))
		a.lang.Set(i18n.Language())
		a.applyEngineSettings()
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

// post runs fn on the main thread.
func (a *app) post(fn func()) {
	if a.postFn != nil {
		a.postFn(fn)
		return
	}
	if a.win == nil {
		return
	}
	a.win.Update(fn)
}

func (a *app) showPage(p pageKind) {
	a.page.Set(p)
}

func (a *app) showToast(message string) { a.showToastIn(a.win, message) }

// showToastIn shows message in the window it belongs to: a toast for the
// settings window must not appear behind it, in the main one.
func (a *app) showToastIn(win *mygo.Window, message string) {
	if c := a.ctxFor(win); c != nil {
		c.Toast(message)
		return
	}
	a.toast, a.toastWin = message, win
}

func (a *app) ctxFor(win *mygo.Window) *ui.Context {
	switch {
	case win == nil:
		return nil
	case win == a.win:
		return a.ctxMain
	case win == a.prefs:
		return a.ctxPrefs
	case win == a.about:
		return a.ctxAbout
	}
	return nil
}

// flushToast keeps the window's context, and shows the toast that waited for
// the window's view to be made.
func (a *app) flushToast(win *mygo.Window) {
	c := ui.Current()
	switch win {
	case a.win:
		a.ctxMain = c
	case a.prefs:
		a.ctxPrefs = c
	case a.about:
		a.ctxAbout = c
	}
	if a.toast == "" || a.toastWin != win {
		return
	}
	c.Toast(a.toast)
	a.toast, a.toastWin = "", nil
}

// bumpStatus tells what shows the engine's state that it may have changed.
func (a *app) bumpStatus() { a.statusTick.Set(a.statusTick.Peek() + 1) }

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
	a.setProfiles(ocr.Profiles(a.modelsRoot()))
	lib := a.libraryPath()
	go func() {
		v, verr := ocr.Version(lib)
		caps, cerr := ocr.QueryCapabilities(lib)
		a.post(func() {
			if verr == nil {
				a.libVersion.Set(v)
			}
			if cerr == nil {
				a.machine.Set(capabilities{ready: true, caps: caps})
			} else {
				a.machine.Set(capabilities{err: cerr.Error()})
			}
			a.bumpStatus()
		})
	}()
}

func (a *app) setProfiles(list []string) {
	a.profiles.Set(list)
	a.bumpStatus()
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
		a.setProfiles(list)
		found := false
		for _, p := range list {
			if p == a.settings.Profile {
				found = true
				break
			}
		}
		if !found {
			a.settings.Profile = list[0]
			a.sigProfile.Set(list[0])
			a.saveSettings()
		}
	} else {
		a.setProfiles(nil)
	}
	cfg, err := a.engineConfig()
	if err != nil {
		a.engineNote.Set(err.Error())
	} else {
		a.engineNote.Set("")
	}
	a.eng.Configure(cfg)
	a.bumpStatus()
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
	a.bumpStatus()
	err := a.eng.Warm()
	a.post(func() {
		if err != nil {
			a.engineNote.Set(err.Error())
		} else {
			a.engineNote.Set("")
		}
		a.bumpStatus()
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
	if r := a.result.Peek(); r != nil {
		a.resultText.Set(layout.Text(r, mode))
	}
	for _, it := range a.batch.Peek() {
		if it.result != nil {
			it.text = layout.Text(it.result, mode)
			it.textSig.Set(it.text)
		}
	}
	if a.api != nil {
		a.api.SetLayout(mode)
	}
}

// startAPI closes the API server, then opens it if the settings ask for it.
func (a *app) startAPI() {
	a.stopAPI()
	a.apiErr.Set("")
	if !a.settings.APIEnabled {
		return
	}
	srv := api.New(a.eng, a.layoutMode())
	addr, err := srv.Start(a.settings.APIPort)
	if err != nil {
		a.apiErr.Set(err.Error())
		return
	}
	a.api = srv
	a.apiAddr.Set(addr)
}

func (a *app) stopAPI() {
	if a.api != nil {
		_ = a.api.Stop()
		a.api = nil
	}
	a.apiAddr.Set("")
}

// engineLabel is the engine status in the listener's language. Its callers in
// bindings read the status tick, so it follows the engine.
func (a *app) engineLabel() (string, style.Color) {
	a.statusTick.Get()
	st := a.eng.Status()
	switch st.State {
	case ocr.Loading:
		return i18n.T("Loading models…"), clrMuted
	case ocr.Ready:
		return i18n.T("Engine ready"), clrSuccess
	case ocr.Failed:
		return i18n.T("Engine failed"), clrDanger
	}
	return i18n.T("Engine not loaded"), clrFaint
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
