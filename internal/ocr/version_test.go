package ocr

import "testing"

// Version reads the library's own version, which the About page shows.
func TestVersion(t *testing.T) {
	dll, _ := resources(t)
	v, err := Version(dll)
	t.Logf("version=%q err=%v", v, err)
	if err != nil || v == "" {
		t.Fatalf("version %q err %v", v, err)
	}
}
