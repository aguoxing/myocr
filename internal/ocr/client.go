// Package ocr binds the ppocr_capi shared library at run time. It never uses
// cgo: Windows loads the DLL with LoadLibrary, other platforms with purego.
package ocr

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

type createV2Fn func(det, rec, dict *byte, threads int32, options *cOptions,
	handle *unsafe.Pointer, errBuf *byte, errCap int32) int32
type ocrFn func(h uintptr, data *uint8, size int32, out *unsafe.Pointer, outLen *int32,
	errBuf unsafe.Pointer, errCap int32) int32
type freeFn func(p unsafe.Pointer)
type destroyFn func(h uintptr)
type queryCapsFn func(caps *cCaps, errBuf *byte, errCap int32) int32

const optionsVersion = 2

// Compute selects the backend for detection and recognition. The optional
// preprocessing modules always run on the CPU.
type Compute int32

const (
	// ComputeAuto uses the GPU when the library can use one, else the CPU.
	ComputeAuto Compute = 0
	// ComputeCPU forces the CPU provider.
	ComputeCPU Compute = 1
	// ComputeGPU requires the GPU provider and fails when none is usable.
	ComputeGPU Compute = 2
)

const (
	// ModuleDocOrientation rotates a page by 0/90/180/270 degrees first.
	ModuleDocOrientation = 1 << 0
	// ModuleUnwarp runs UVDoc unwarping before detection.
	ModuleUnwarp = 1 << 1
	// ModuleTextlineOrientation flips 180-degree text lines first.
	ModuleTextlineOrientation = 1 << 2
)

type cOptions struct {
	version        uint32
	flags          uint32
	docOrientation *byte
	unwarp         *byte
	textlineOri    *byte
	compute        int32
}

// capabilitiesVersion is ppocr_capabilities.version this binding fills.
const capabilitiesVersion = 1

// cCaps mirrors ppocr_capabilities. Its layout must match the header exactly,
// as the library reads version and size to know what it may write.
type cCaps struct {
	version           uint32
	size              uint32
	cpuCores          int32
	dx12Available     int32
	gpuEPAvailable    int32
	activeCompute     int32
	gpuDedicatedVRAM  int64
	gpuName           [128]byte
	dmlRuntimePresent int32
	dmlVersion        [32]byte
}

// Capabilities is what this machine and this build can do, as the library
// reports it.
type Capabilities struct {
	CPUCores         int     `json:"cpuCores"`
	DX12Available    bool    `json:"dx12Available"`
	GPUAvailable     bool    `json:"gpuAvailable"`
	ActiveCompute    Compute `json:"activeCompute"`
	GPUDedicatedVRAM int64   `json:"gpuDedicatedVRAM"`
	GPUName          string  `json:"gpuName"`
	DMLPresent       bool    `json:"dmlPresent"`
	DMLVersion       string  `json:"dmlVersion"`
}

// Modules enables optional preprocessing models; empty paths stay off.
type Modules struct {
	DocOrientation      string
	Unwarp              string
	TextlineOrientation string
}

func (o Modules) flags() uint32 {
	var flags uint32
	if o.DocOrientation != "" {
		flags |= ModuleDocOrientation
	}
	if o.Unwarp != "" {
		flags |= ModuleUnwarp
	}
	if o.TextlineOrientation != "" {
		flags |= ModuleTextlineOrientation
	}
	return flags
}

// Client is one engine handle. OCREncoded may be called from any goroutine;
// calls are serialized.
type Client struct {
	create  createV2Fn
	ocr     ocrFn
	free    freeFn
	destroy destroyFn

	lib    uintptr
	handle uintptr
	mu     sync.Mutex
}

func bind(lib uintptr, name string, out any) error {
	proc, err := bindSymbol(lib, name)
	if err != nil {
		return fmt.Errorf("missing export %s: %w", name, err)
	}
	purego.RegisterFunc(out, proc)
	return nil
}

func cString(buf []byte) string {
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

// Open loads the library and creates an engine on the CPU. Paths are UTF-8 on
// every platform. An empty dict reads the dictionary from the ONNX metadata.
// Use OpenWith to choose a GPU build's compute backend.
func Open(libPath, detModel, recModel, dict string, threads int) (*Client, error) {
	return OpenWith(libPath, detModel, recModel, dict, threads, Modules{}, ComputeCPU)
}

// OpenWith is Open plus optional preprocessing modules and the compute
// backend. The library stays loaded for the process lifetime, so callers keep
// one Client rather than opening an engine per image.
func OpenWith(libPath, detModel, recModel, dict string, threads int, mods Modules, compute Compute) (*Client, error) {
	lib, err := loadLibrary(libPath)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", libPath, err)
	}
	c := Client{lib: lib}
	if err := bind(lib, "ppocr_create_v2", &c.create); err != nil {
		return nil, err
	}
	if err := bind(lib, "ppocr_ocr_encoded", &c.ocr); err != nil {
		return nil, err
	}
	if err := bind(lib, "ppocr_free", &c.free); err != nil {
		return nil, err
	}
	if err := bind(lib, "ppocr_destroy", &c.destroy); err != nil {
		return nil, err
	}

	det8, err := syscall.BytePtrFromString(detModel)
	if err != nil {
		return nil, fmt.Errorf("det path: %w", err)
	}
	rec8, err := syscall.BytePtrFromString(recModel)
	if err != nil {
		return nil, fmt.Errorf("rec path: %w", err)
	}
	var dict8 *byte
	if dict != "" {
		if dict8, err = syscall.BytePtrFromString(dict); err != nil {
			return nil, fmt.Errorf("dict path: %w", err)
		}
	}
	var doc8, unwarp8, textline8 *byte
	if mods.DocOrientation != "" {
		if doc8, err = syscall.BytePtrFromString(mods.DocOrientation); err != nil {
			return nil, fmt.Errorf("document orientation path: %w", err)
		}
	}
	if mods.Unwarp != "" {
		if unwarp8, err = syscall.BytePtrFromString(mods.Unwarp); err != nil {
			return nil, fmt.Errorf("unwarp path: %w", err)
		}
	}
	if mods.TextlineOrientation != "" {
		if textline8, err = syscall.BytePtrFromString(mods.TextlineOrientation); err != nil {
			return nil, fmt.Errorf("textline orientation path: %w", err)
		}
	}

	options := &cOptions{
		version:        optionsVersion,
		flags:          mods.flags(),
		docOrientation: doc8,
		unwarp:         unwarp8,
		textlineOri:    textline8,
		compute:        int32(compute),
	}

	errBuf := make([]byte, 512)
	var handle unsafe.Pointer
	rc := c.create(det8, rec8, dict8, int32(threads), options, &handle, &errBuf[0], int32(len(errBuf)))
	runtime.KeepAlive(det8)
	runtime.KeepAlive(rec8)
	runtime.KeepAlive(dict8)
	runtime.KeepAlive(doc8)
	runtime.KeepAlive(unwarp8)
	runtime.KeepAlive(textline8)
	runtime.KeepAlive(options)
	if rc != 0 || handle == nil {
		return nil, fmt.Errorf("ppocr_create_v2 rc=%d: %s", rc, cString(errBuf))
	}
	c.handle = uintptr(handle)
	return &c, nil
}

// OCREncoded runs detection and recognition on encoded PNG or JPEG bytes and
// returns the library's UTF-8 JSON.
func (c *Client) OCREncoded(image []byte) ([]byte, error) {
	if len(image) == 0 {
		return nil, fmt.Errorf("empty image")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handle == 0 {
		return nil, fmt.Errorf("client closed")
	}
	errBuf := newWideErrorBuffer(512)
	var out unsafe.Pointer
	var outLen int32
	rc := c.ocr(c.handle, &image[0], int32(len(image)), &out, &outLen, errBuf.ptr(),
		int32(errBuf.capacity()))
	runtime.KeepAlive(image)
	message := errBuf.String()
	runtime.KeepAlive(errBuf)
	if rc != 0 {
		if out != nil {
			c.free(out)
		}
		return nil, fmt.Errorf("ppocr_ocr_encoded rc=%d: %s", rc, message)
	}
	if out == nil || outLen <= 0 {
		return nil, fmt.Errorf("ppocr_ocr_encoded returned empty result")
	}
	defer c.free(out)
	src := unsafe.Slice((*byte)(out), int(outLen))
	res := make([]byte, len(src))
	copy(res, src)
	return res, nil
}

// Close destroys the engine handle; it is safe to call more than once.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handle != 0 {
		c.destroy(c.handle)
		c.handle = 0
	}
}

// Version returns the library version string.
func Version(libPath string) (string, error) {
	lib, err := loadLibrary(libPath)
	if err != nil {
		return "", fmt.Errorf("load %s: %w", libPath, err)
	}
	var get func() *byte
	if err := bind(lib, "ppocr_get_version", &get); err != nil {
		return "", err
	}
	ptr := get()
	if ptr == nil {
		return "", nil
	}
	buf := unsafe.Slice(ptr, 256)
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i]), nil
		}
	}
	return string(buf), nil
}

// QueryCapabilities reports what the machine and this library can do, such as
// whether a GPU provider is usable and what ComputeAuto would resolve to.
func QueryCapabilities(libPath string) (Capabilities, error) {
	lib, err := loadLibrary(libPath)
	if err != nil {
		return Capabilities{}, fmt.Errorf("load %s: %w", libPath, err)
	}
	var query queryCapsFn
	if err := bind(lib, "ppocr_query_capabilities", &query); err != nil {
		return Capabilities{}, err
	}
	caps := cCaps{version: capabilitiesVersion, size: uint32(unsafe.Sizeof(cCaps{}))}
	errBuf := make([]byte, 512)
	rc := query(&caps, &errBuf[0], int32(len(errBuf)))
	runtime.KeepAlive(&caps)
	if rc != 0 {
		return Capabilities{}, fmt.Errorf("ppocr_query_capabilities rc=%d: %s", rc, cString(errBuf))
	}
	return Capabilities{
		CPUCores:         int(caps.cpuCores),
		DX12Available:    caps.dx12Available != 0,
		GPUAvailable:     caps.gpuEPAvailable != 0,
		ActiveCompute:    Compute(caps.activeCompute),
		GPUDedicatedVRAM: caps.gpuDedicatedVRAM,
		GPUName:          cString(caps.gpuName[:]),
		DMLPresent:       caps.dmlRuntimePresent != 0,
		DMLVersion:       cString(caps.dmlVersion[:]),
	}, nil
}
