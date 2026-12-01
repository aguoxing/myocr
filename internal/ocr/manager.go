package ocr

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// LibraryName is the shared library's file name on the current platform.
func LibraryName() string {
	if runtime.GOOS == "windows" {
		return "ppocr_capi.dll"
	}
	return "libppocr_capi.so"
}

// Profiles lists the subdirectories of root that hold det and rec models.
func Profiles(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, _, _, err := ProfileDir(root, e.Name()); err == nil {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// ProfileDir resolves the det model, rec model and dictionary of a profile.
// It checks root/profile first, then root itself, so a models root and a
// single profile directory both work.
func ProfileDir(root, profile string) (det, rec, dict string, err error) {
	var dirs []string
	if profile != "" {
		dirs = append(dirs, filepath.Join(root, profile))
	}
	dirs = append(dirs, root)
	for _, dir := range dirs {
		d, errDet := modelFile(filepath.Join(dir, "det"))
		r, errRec := modelFile(filepath.Join(dir, "rec"))
		if errDet != nil || errRec != nil {
			continue
		}
		dictionary := filepath.Join(dir, "dict.txt")
		if _, statErr := os.Stat(dictionary); statErr != nil {
			dictionary = ""
		}
		return d, r, dictionary, nil
	}
	return "", "", "", fmt.Errorf("no OCR models in %s", filepath.Join(root, profile))
}

// modelFile prefers the official inference.onnx and falls back to the older
// .capi.onnx shim.
func modelFile(dir string) (string, error) {
	for _, name := range []string{"inference.onnx", "inference.capi.onnx"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no inference.onnx in %s", dir)
}

// OptionalModel resolves a model under root/opt.
func OptionalModel(root, name string) (string, error) {
	for _, rel := range []string{name + ".onnx", name + ".capi.onnx"} {
		p := filepath.Join(root, "opt", rel)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no %s under %s", name, filepath.Join(root, "opt"))
}

// Names of the optional models that come with ppocr_capi.
const (
	DocOrientationModel      = "PP-LCNet_x1_0_doc_ori_infer"
	UnwarpModel              = "UVDoc_infer"
	TextlineOrientationModel = "PP-LCNet_x0_25_textline_ori_infer"
)

// Config is everything an engine needs.
type Config struct {
	Library  string
	DetModel string
	RecModel string
	Dict     string
	Threads  int
	Modules  Modules
	Compute  Compute
}

func (c Config) key() string {
	return strings.Join([]string{
		c.Library, c.DetModel, c.RecModel, c.Dict,
		fmt.Sprint(c.Threads),
		c.Modules.DocOrientation, c.Modules.Unwarp, c.Modules.TextlineOrientation,
		fmt.Sprint(int32(c.Compute)),
	}, "\x00")
}

// State is where the engine is.
type State uint8

const (
	Idle State = iota
	Loading
	Ready
	Failed
)

// Status reports the engine's state and, when it failed, why.
type Status struct {
	State  State
	Detail string
}

// Manager owns one engine and rebuilds it when the profile, threads or
// modules change. Calls are serialized, so Recognize may run from any
// goroutine.
type Manager struct {
	run sync.Mutex

	mu        sync.Mutex
	cfg       Config
	client    *Client
	clientKey string
	stale     bool
	state     State
	detail    string
}

// NewManager returns an idle manager.
func NewManager() *Manager { return &Manager{} }

// Configure sets the engine to use next time. A changed configuration
// rebuilds the engine on the next Recognize, never while one is running.
func (m *Manager) Configure(cfg Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cfg.key() != m.cfg.key() {
		m.stale = true
	}
	m.cfg = cfg
}

// Status reports the engine's state without waiting for a running OCR.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{State: m.state, Detail: m.detail}
}

// Warm loads the engine now, and reports why it could not.
func (m *Manager) Warm() error {
	m.run.Lock()
	defer m.run.Unlock()
	_, err := m.ensure()
	return err
}

// Recognize runs detection and recognition on encoded PNG or JPEG bytes.
func (m *Manager) Recognize(image []byte) (*Result, error) {
	m.run.Lock()
	defer m.run.Unlock()
	c, err := m.ensure()
	if err != nil {
		return nil, err
	}
	raw, err := c.OCREncoded(image)
	if err != nil {
		return nil, err
	}
	return Parse(raw)
}

func (m *Manager) ensure() (*Client, error) {
	m.mu.Lock()
	cfg := m.cfg
	if m.client != nil && !m.stale && m.clientKey == cfg.key() {
		c := m.client
		m.mu.Unlock()
		return c, nil
	}
	old := m.client
	m.client = nil
	m.clientKey = ""
	m.stale = false
	m.state = Loading
	m.detail = ""
	m.mu.Unlock()

	if old != nil {
		old.Close()
	}

	if err := cfg.validate(); err != nil {
		m.fail(err)
		return nil, err
	}
	c, err := OpenWith(cfg.Library, cfg.DetModel, cfg.RecModel, cfg.Dict, cfg.Threads, cfg.Modules, cfg.Compute)
	if err != nil {
		m.fail(err)
		return nil, err
	}

	m.mu.Lock()
	m.client = c
	m.clientKey = cfg.key()
	m.state = Ready
	m.mu.Unlock()
	return c, nil
}

func (c Config) validate() error {
	if c.Library == "" {
		return fmt.Errorf("no OCR library configured")
	}
	if c.DetModel == "" || c.RecModel == "" {
		return fmt.Errorf("no OCR models configured")
	}
	for _, p := range []string{c.Library, c.DetModel, c.RecModel} {
		if _, err := os.Stat(p); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) fail(err error) {
	m.mu.Lock()
	m.state = Failed
	m.detail = err.Error()
	m.mu.Unlock()
}

// Close destroys the engine.
func (m *Manager) Close() {
	m.run.Lock()
	defer m.run.Unlock()
	m.mu.Lock()
	c := m.client
	m.client = nil
	m.clientKey = ""
	m.stale = false
	m.state = Idle
	m.mu.Unlock()
	if c != nil {
		c.Close()
	}
}
