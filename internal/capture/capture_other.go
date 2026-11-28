//go:build !windows

package capture

import "errors"

// Supported reports whether screenshots can be taken.
func Supported() bool { return false }

// Monitor grabs the display under the cursor, and returns it with the screen
// rectangle it covers, in pixels.
func Monitor() (*Image, Rect, error) {
	return nil, Rect{}, errors.New("capture: screenshots are not supported here")
}

// Grab takes the screen rectangle, in pixels.
func Grab(x, y, width, height int) (*Image, error) {
	return nil, errors.New("capture: screenshots are not supported here")
}
