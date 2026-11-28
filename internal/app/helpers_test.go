package app

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"myocr/internal/i18n"
	"myocr/internal/ocr"
)

// mainThread takes what has to run on the main thread, which TestMain keeps
// serving: a test runs on another.
var mainThread = make(chan func())

func onMainThread(fn func()) {
	done := make(chan struct{})
	mainThread <- func() {
		defer close(done)
		fn()
	}
	<-done
}

// TestMain keeps the tests' settings out of the user's, and serves the main
// thread while they run.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "myocr-test")
	if err != nil {
		panic(err)
	}
	mygo.App.SetPath(mygo.PathUserData, dir)
	preferredLanguages = func() []string { return []string{"en-US"} }
	i18n.SetLanguage(i18n.English)
	result := make(chan int)
	go func() { result <- m.Run() }()
	code := 0
	for running := true; running; {
		select {
		case fn := <-mainThread:
			fn()
		case code = <-result:
			running = false
		}
	}
	os.RemoveAll(dir)
	os.Exit(code)
}

// newTestApp is the shell with nothing saved or loaded, and an engine that
// answers without the library.
func newTestApp() *app {
	a := &app{
		settings: defaultSettings(),
		noSave:   true,
		selected: -1,
		batchSel: -1,
		eng:      newFakeEngine("hello world"),
	}
	a.settings.AutoCopy = false
	a.profiles = []string{"v6_tiny"}
	return a
}

func viewOf(a *app) *ui.Tester {
	return ui.NewTester(a.view, 1280, 820)
}

// posts collects what the app posts to the main thread, for a test to run
// with runPost once what it waits for is on its way.
func posts(a *app) chan func() {
	ch := make(chan func(), 16)
	a.postFn = func(fn func()) { ch <- fn }
	return ch
}

func runPost(t *testing.T, ch chan func()) {
	t.Helper()
	select {
	case fn := <-ch:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("nothing was posted")
	}
}

// fakeEngine answers like the library, and can hold an answer to test stale
// results.
type fakeEngine struct {
	mu      sync.Mutex
	cfg     ocr.Config
	status  ocr.Status
	result  *ocr.Result
	err     error
	calls   int
	started chan struct{}
	gate    chan struct{}
}

func newFakeEngine(text string) *fakeEngine {
	return &fakeEngine{
		status: ocr.Status{State: ocr.Ready},
		result: &ocr.Result{Lines: []ocr.Line{
			{Text: text, Score: 0.98, X1: 0, Y1: 0, X2: 100, Y2: 0, X3: 100, Y3: 20, X4: 0, Y4: 20},
		}},
		started: make(chan struct{}, 8),
	}
}

func (f *fakeEngine) Configure(cfg ocr.Config) {
	f.mu.Lock()
	f.cfg = cfg
	f.mu.Unlock()
}

func (f *fakeEngine) Recognize([]byte) (*ocr.Result, error) {
	f.mu.Lock()
	f.calls++
	result, err, gate := f.result, f.err, f.gate
	f.mu.Unlock()
	f.started <- struct{}{}
	if gate != nil {
		<-gate
	}
	return result, err
}

func (f *fakeEngine) Status() ocr.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeEngine) Warm() error { return nil }

func (f *fakeEngine) Close() {}

func (f *fakeEngine) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}
