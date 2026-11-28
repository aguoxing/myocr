//go:build windows

package ocr

import (
	"syscall"
	"unsafe"
)

func loadLibrary(path string) (uintptr, error) {
	lib, err := syscall.LoadLibrary(path)
	if err != nil {
		return 0, err
	}
	return uintptr(lib), nil
}

func bindSymbol(lib uintptr, name string) (uintptr, error) {
	proc, err := syscall.GetProcAddress(syscall.Handle(lib), name)
	if err != nil {
		return 0, err
	}
	return uintptr(proc), nil
}

// wideErrorBuffer holds wchar_t error text; wchar_t is 16-bit on Windows.
type wideErrorBuffer struct {
	buf []uint16
}

func newWideErrorBuffer(capacity int) *wideErrorBuffer {
	return &wideErrorBuffer{buf: make([]uint16, capacity)}
}

func (b *wideErrorBuffer) ptr() unsafe.Pointer {
	return unsafe.Pointer(&b.buf[0])
}

func (b *wideErrorBuffer) capacity() int {
	return len(b.buf)
}

func (b *wideErrorBuffer) String() string {
	for i, c := range b.buf {
		if c == 0 {
			return syscall.UTF16ToString(b.buf[:i])
		}
	}
	return syscall.UTF16ToString(b.buf)
}
