//go:build !windows && !linux

package ocr

import (
	"fmt"
	"runtime"
	"unsafe"
)

func loadLibrary(path string) (uintptr, error) {
	return 0, fmt.Errorf("ocr: no shared library loader on %s", runtime.GOOS)
}

func bindSymbol(lib uintptr, name string) (uintptr, error) {
	return 0, fmt.Errorf("ocr: no shared library loader on %s", runtime.GOOS)
}

type wideErrorBuffer struct{}

func newWideErrorBuffer(capacity int) *wideErrorBuffer { return &wideErrorBuffer{} }

func (b *wideErrorBuffer) ptr() unsafe.Pointer { return nil }

func (b *wideErrorBuffer) capacity() int { return 0 }

func (b *wideErrorBuffer) String() string { return "" }
