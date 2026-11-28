//go:build windows

package capture

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procMonitorFromPoint   = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW    = user32.NewProc("GetMonitorInfoW")
	procGetDC              = user32.NewProc("GetDC")
	procReleaseDC          = user32.NewProc("ReleaseDC")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
)

const (
	monitorDefaultToNearest = 2
	srcCopy                 = 0x00CC0020
	birgb                   = 0
)

type point struct{ X, Y int32 }

type winRect struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	CbSize  uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
	Device  [32]uint16
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [4]uint32
}

// Supported reports whether screenshots can be taken.
func Supported() bool { return true }

// Monitor grabs the display under the cursor, and returns it with the screen
// rectangle it covers, in pixels.
func Monitor() (*Image, Rect, error) {
	var pt point
	if r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return nil, Rect{}, fmt.Errorf("capture: GetCursorPos: %w", err)
	}
	hmon, _, _ := procMonitorFromPoint.Call(uintptr(unsafe.Pointer(&pt)), monitorDefaultToNearest)
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	if r, _, err := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return nil, Rect{}, fmt.Errorf("capture: GetMonitorInfoW: %w", err)
	}
	r := Rect{
		X: int(mi.Monitor.Left),
		Y: int(mi.Monitor.Top),
		W: int(mi.Monitor.Right - mi.Monitor.Left),
		H: int(mi.Monitor.Bottom - mi.Monitor.Top),
	}
	img, err := Grab(r.X, r.Y, r.W, r.H)
	return img, r, err
}

// Grab takes the screen rectangle, in pixels.
func Grab(x, y, width, height int) (*Image, error) {
	if width <= 0 || height <= 0 {
		return nil, errors.New("capture: empty region")
	}
	screen, _, err := procGetDC.Call(0)
	if screen == 0 {
		return nil, fmt.Errorf("capture: GetDC: %w", err)
	}
	defer procReleaseDC.Call(0, screen)
	mem, _, err := procCreateCompatibleDC.Call(screen)
	if mem == 0 {
		return nil, fmt.Errorf("capture: CreateCompatibleDC: %w", err)
	}
	defer procDeleteDC.Call(mem)
	// A top-down 32bpp DIB section lets BitBlt write the pixels directly into
	// GDI-owned memory; GetDIBits is unreliable for full-screen sizes here.
	bi := bitmapInfo{Header: bitmapInfoHeader{
		Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:       int32(width),
		Height:      -int32(height),
		Planes:      1,
		BitCount:    32,
		Compression: birgb,
	}}
	var bits unsafe.Pointer
	dib, _, err := procCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&bits)), 0, 0)
	if dib == 0 || bits == nil {
		return nil, fmt.Errorf("capture: CreateDIBSection: %w", err)
	}
	defer procDeleteObject.Call(dib)
	old, _, _ := procSelectObject.Call(mem, dib)
	if r, _, err := procBitBlt.Call(mem, 0, 0, uintptr(width), uintptr(height),
		screen, uintptr(x), uintptr(y), srcCopy); r == 0 {
		procSelectObject.Call(mem, old)
		return nil, fmt.Errorf("capture: BitBlt: %w", err)
	}
	procSelectObject.Call(mem, old)
	img := &Image{Width: width, Height: height, Pix: make([]byte, width*height*4)}
	copy(img.Pix, unsafe.Slice((*byte)(bits), len(img.Pix)))
	// The DIB is BGRA, and its alpha is left as it was.
	for i := 0; i+3 < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
		img.Pix[i+3] = 0xFF
	}
	return img, nil
}
