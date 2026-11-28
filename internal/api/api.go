// Package api serves OCR to other programs on the loopback address, in the
// shape of Umi-OCR's HTTP API: POST /api/ocr with a base64 image, and
// GET /api/ocr/get_options for what the server accepts.
package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"myocr/internal/layout"
	"myocr/internal/ocr"
)

// Codes an answer's code field can take.
const (
	CodeOK         = 100
	CodeNoImage    = 800
	CodeBadImage   = 801
	CodeOCR        = 802
	CodeBadRequest = 803
)

// Engine recognizes an image.
type Engine interface {
	Recognize(data []byte) (*ocr.Result, error)
}

// Server answers OCR requests on the loopback address.
type Server struct {
	eng    Engine
	layout atomic.Value // string
	mu     sync.Mutex
	ln     net.Listener
	srv    *http.Server
}

// New returns a server recognizing with eng, laying text out by mode until
// SetLayout says otherwise.
func New(eng Engine, mode layout.Mode) *Server {
	s := &Server{eng: eng}
	s.layout.Store(string(mode))
	return s
}

// SetLayout changes how the server lays out its text.
func (s *Server) SetLayout(mode layout.Mode) { s.layout.Store(string(mode)) }

// Start listens on 127.0.0.1:port, port 0 picking a free one, and returns the
// address it listens on.
func (s *Server) Start(port int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln != nil {
		return "", fmt.Errorf("api: already listening on %s", s.ln.Addr())
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return "", fmt.Errorf("api: listen: %w", err)
	}
	s.ln = ln
	s.srv = &http.Server{Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	go func(srv *http.Server) { _ = srv.Serve(ln) }(s.srv)
	return ln.Addr().String(), nil
}

// Stop closes the listener and the connections it served.
func (s *Server) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv == nil {
		return nil
	}
	err := s.srv.Close()
	s.srv = nil
	s.ln = nil
	return err
}

// Addr returns the address the server listens on, or "" when stopped.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ocr", s.handleOCR)
	mux.HandleFunc("/api/ocr/get_options", s.handleOptions)
	return mux
}

type request struct {
	Base64  string `json:"base64"`
	Options struct {
		Format string `json:"format"`
		Layout string `json:"layout"`
	} `json:"options"`
}

type lineData struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
	Box   [4]int  `json:"box"`
}

func (s *Server) handleOCR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "POST an image to /api/ocr", http.StatusMethodNotAllowed)
		return
	}
	start := time.Now()
	var req request
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20)).Decode(&req); err != nil {
		writeAnswer(w, answer{Code: CodeBadRequest, Data: "bad request: " + err.Error()})
		return
	}
	if strings.TrimSpace(req.Base64) == "" {
		writeAnswer(w, answer{Code: CodeNoImage, Data: "no base64 image"})
		return
	}
	data, err := decodeBase64(req.Base64)
	if err != nil {
		writeAnswer(w, answer{Code: CodeBadImage, Data: "bad base64 image: " + err.Error()})
		return
	}
	mode, ok := modeOf(req.Options.Layout)
	if !ok {
		writeAnswer(w, answer{Code: CodeBadRequest, Data: "unknown layout: " + req.Options.Layout})
		return
	}
	if req.Options.Layout == "" {
		mode = layout.Mode(s.layout.Load().(string))
	}
	res, err := s.eng.Recognize(data)
	if err != nil {
		writeAnswer(w, answer{Code: CodeOCR, Data: "recognition failed: " + err.Error()})
		return
	}
	var data_ any
	switch req.Options.Format {
	case "", "text":
		data_ = layout.Text(res, mode)
	case "json":
		lines := make([]lineData, 0, len(res.Lines))
		for _, l := range res.Lines {
			lines = append(lines, lineData{
				Text:  l.Text,
				Score: l.Score,
				Box: [4]int{
					int(min(l.X1, l.X2, l.X3, l.X4)),
					int(min(l.Y1, l.Y2, l.Y3, l.Y4)),
					int(max(l.X1, l.X2, l.X3, l.X4) - min(l.X1, l.X2, l.X3, l.X4)),
					int(max(l.Y1, l.Y2, l.Y3, l.Y4) - min(l.Y1, l.Y2, l.Y3, l.Y4)),
				},
			})
		}
		data_ = lines
	default:
		writeAnswer(w, answer{Code: CodeBadRequest, Data: "unknown format: " + req.Options.Format})
		return
	}
	writeAnswer(w, answer{Code: CodeOK, Data: data_, Time: time.Since(start).Seconds()})
}

func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "GET /api/ocr/get_options", http.StatusMethodNotAllowed)
		return
	}
	modes := make([]string, 0, len(layout.Modes()))
	for _, m := range layout.Modes() {
		modes = append(modes, string(m))
	}
	writeAnswer(w, answer{Code: CodeOK, Data: map[string]any{
		"format":         []string{"text", "json"},
		"layout":         modes,
		"layout_current": s.layout.Load().(string),
	}})
}

// modeOf returns the named layout, and whether it is one. An empty name is
// the server's.
func modeOf(name string) (layout.Mode, bool) {
	if name == "" {
		return "", true
	}
	for _, m := range layout.Modes() {
		if string(m) == name {
			return m, true
		}
	}
	return "", false
}

// decodeBase64 reads the image, with or without a data: URL prefix.
func decodeBase64(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, ","); strings.HasPrefix(s, "data:") && i >= 0 {
		s = s[i+1:]
	}
	return base64.StdEncoding.DecodeString(strings.Join(strings.Fields(s), ""))
}

type answer struct {
	Code int     `json:"code"`
	Data any     `json:"data"`
	Time float64 `json:"time,omitempty"`
}

func writeAnswer(w http.ResponseWriter, a answer) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(a)
}

var _ = io.EOF
