//go:build linux

package ocr

import (
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

func loadLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func bindSymbol(lib uintptr, name string) (uintptr, error) {
	return purego.Dlsym(lib, name)
}

// wideErrorBuffer holds wchar_t error text; wchar_t is 32-bit on Linux.
type wideErrorBuffer struct {
	buf []uint32
}

func newWideErrorBuffer(capacity int) *wideErrorBuffer {
	return &wideErrorBuffer{buf: make([]uint32, capacity)}
}

func (b *wideErrorBuffer) ptr() unsafe.Pointer {
	return unsafe.Pointer(&b.buf[0])
}

func (b *wideErrorBuffer) capacity() int {
	return len(b.buf)
}

func (b *wideErrorBuffer) String() string {
	var out strings.Builder
	for _, c := range b.buf {
		if c == 0 {
			break
		}
		if c > 0x10FFFF || (c >= 0xD800 && c <= 0xDFFF) {
			c = 0xFFFD
		}
		out.WriteRune(rune(c))
	}
	return out.String()
}
