package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"myocr/internal/layout"
	"myocr/internal/ocr"
)

type fakeEngine struct {
	mu     sync.Mutex
	result *ocr.Result
	err    error
	calls  int
}

func (f *fakeEngine) Recognize([]byte) (*ocr.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.result, f.err
}

func twoLines() *ocr.Result {
	return &ocr.Result{Lines: []ocr.Line{
		{Text: "one", Score: 0.9, X1: 0, Y1: 0, X2: 50, Y2: 0, X3: 50, Y3: 20, X4: 0, Y4: 20},
		{Text: "two", Score: 0.8, X1: 0, Y1: 30, X2: 50, Y2: 30, X3: 50, Y3: 50, X4: 0, Y4: 50},
	}}
}

func newServer(mode layout.Mode) (*Server, *fakeEngine) {
	fake := &fakeEngine{result: twoLines()}
	return New(fake, mode), fake
}

type answerEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
	Time float64         `json:"time"`
}

func call(t *testing.T, s *Server, method, path, body string) (int, answerEnvelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	var env answerEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
	}
	return rec.Code, env
}

func ocrRequest(base64 string, options string) string {
	opts := "{}"
	if options != "" {
		opts = options
	}
	return `{"base64":"` + base64 + `","options":` + opts + `}`
}

func TestOCRText(t *testing.T) {
	s, fake := newServer(layout.MultiPara)
	code, env := call(t, s, http.MethodPost, "/api/ocr", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), ""))
	if code != http.StatusOK || env.Code != CodeOK {
		t.Fatalf("code = %d, body code = %d: %s", code, env.Code, env.Data)
	}
	var text string
	if err := json.Unmarshal(env.Data, &text); err != nil {
		t.Fatal(err)
	}
	if text != "one two" {
		t.Errorf("text = %q", text)
	}
	if fake.calls != 1 {
		t.Errorf("calls = %d", fake.calls)
	}
}

// A layout in the request wins over the server's.
func TestOCRLayout(t *testing.T) {
	s, _ := newServer(layout.MultiPara)
	_, env := call(t, s, http.MethodPost, "/api/ocr", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), `{"layout":"none"}`))
	if env.Code != CodeOK {
		t.Fatalf("code = %d: %s", env.Code, env.Data)
	}
	var text string
	_ = json.Unmarshal(env.Data, &text)
	if text != "one\ntwo" {
		t.Errorf("text = %q", text)
	}

	s.SetLayout(layout.MultiLine)
	_, env = call(t, s, http.MethodPost, "/api/ocr", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), ""))
	_ = json.Unmarshal(env.Data, &text)
	if text != "one\ntwo" {
		t.Errorf("server layout text = %q", text)
	}
}

func TestOCRDataURL(t *testing.T) {
	s, _ := newServer(layout.MultiPara)
	body := ocrRequest("data:image/png;base64,"+base64.StdEncoding.EncodeToString([]byte("image")), "")
	_, env := call(t, s, http.MethodPost, "/api/ocr", body)
	if env.Code != CodeOK {
		t.Fatalf("code = %d: %s", env.Code, env.Data)
	}
}

func TestOCRJSON(t *testing.T) {
	s, _ := newServer(layout.MultiPara)
	_, env := call(t, s, http.MethodPost, "/api/ocr", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), `{"format":"json"}`))
	if env.Code != CodeOK {
		t.Fatalf("code = %d: %s", env.Code, env.Data)
	}
	var lines []lineData
	if err := json.Unmarshal(env.Data, &lines); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[1].Text != "two" || lines[1].Box != [4]int{0, 30, 50, 20} {
		t.Errorf("lines = %+v", lines)
	}
}

func TestAnswers(t *testing.T) {
	s, fake := newServer(layout.MultiPara)
	for _, c := range []struct {
		name string
		body string
		code int
	}{
		{"no image", ocrRequest("", ""), CodeNoImage},
		{"bad base64", ocrRequest("!!!", ""), CodeBadImage},
		{"bad json", "{", CodeBadRequest},
		{"bad layout", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), `{"layout":"nope"}`), CodeBadRequest},
		{"bad format", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), `{"format":"html"}`), CodeBadRequest},
	} {
		if _, env := call(t, s, http.MethodPost, "/api/ocr", c.body); env.Code != c.code {
			t.Errorf("%s: code = %d, want %d", c.name, env.Code, c.code)
		}
	}
	fake.err = errors.New("engine down")
	s2, _ := newServer(layout.MultiPara)
	s2.eng.(*fakeEngine).err = errors.New("engine down")
	if _, env := call(t, s2, http.MethodPost, "/api/ocr", ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), "")); env.Code != CodeOCR {
		t.Errorf("engine error: code = %d", env.Code)
	}
}

func TestOptions(t *testing.T) {
	s, _ := newServer(layout.SingleCode)
	code, env := call(t, s, http.MethodGet, "/api/ocr/get_options", "")
	if code != http.StatusOK || env.Code != CodeOK {
		t.Fatalf("code = %d: %s", code, env.Data)
	}
	var opts struct {
		Format  []string `json:"format"`
		Layout  []string `json:"layout"`
		Current string   `json:"layout_current"`
	}
	if err := json.Unmarshal(env.Data, &opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.Layout) != 8 || len(opts.Format) != 2 || opts.Current != "single_code" {
		t.Errorf("options = %+v", opts)
	}
}

func TestMethods(t *testing.T) {
	s, _ := newServer(layout.MultiPara)
	status := func(method, path string) int {
		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		s.routes().ServeHTTP(rec, req)
		return rec.Code
	}
	if code := status(http.MethodGet, "/api/ocr"); code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/ocr = %d", code)
	}
	if code := status(http.MethodPost, "/api/ocr/get_options"); code != http.StatusMethodNotAllowed {
		t.Errorf("POST options = %d", code)
	}
}

// The server listens on the loopback address, and stops.
func TestStartStop(t *testing.T) {
	s, _ := newServer(layout.MultiPara)
	addr, err := s.Start(0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Errorf("addr = %q", addr)
	}
	resp, err := http.Post("http://"+addr+"/api/ocr", "application/json",
		strings.NewReader(ocrRequest(base64.StdEncoding.EncodeToString([]byte("image")), "")))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d", resp.StatusCode)
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if s.Addr() != "" {
		t.Errorf("addr after stop = %q", s.Addr())
	}
	if _, err := http.Get("http://" + addr + "/api/ocr/get_options"); err == nil {
		t.Error("still listening")
	}
}
