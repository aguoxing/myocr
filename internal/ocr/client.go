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

const optionsVersion = 1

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

// Open loads the library and creates an engine. Paths are UTF-8 on every
// platform. An empty dict reads the dictionary from the ONNX metadata.
func Open(libPath, detModel, recModel, dict string, threads int) (*Client, error) {
	return OpenWith(libPath, detModel, recModel, dict, threads, Modules{})
}

// OpenWith is Open plus optional preprocessing modules. The library stays
// loaded for the process lifetime, so callers keep one Client rather than
// opening an engine per image.
func OpenWith(libPath, detModel, recModel, dict string, threads int, mods Modules) (*Client, error) {
	lib, err := loadLibrary(libPath)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", libPath, err)
	}
	var c Client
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

	var options *cOptions
	if flags := mods.flags(); flags != 0 {
		options = &cOptions{
			version:        optionsVersion,
			flags:          flags,
			docOrientation: doc8,
			unwarp:         unwarp8,
			textlineOri:    textline8,
		}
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
