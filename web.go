package main

import (
	_ "embed"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const webAddress = "127.0.0.1:17863"

//go:embed overlay.html
var page []byte

type feed struct {
	mu     sync.Mutex
	argb   [480 * 480]uint32
	count  int
	seq    uint64
	server *http.Server
}

func (f *feed) push(src []uint32) {
	f.mu.Lock()
	f.count = copy(f.argb[:], src)
	f.seq++
	f.mu.Unlock()
}
func (f *feed) start() error {
	l, err := net.Listen("tcp4", webAddress)
	if err != nil {
		return err
	}
	f.server = &http.Server{Handler: f, ReadHeaderTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	go f.server.Serve(l)
	return nil
}

var framePool = sync.Pool{New: func() any { return new([480 * 480 * 4]byte) }}

// Canvas expects straight RGBA, unlike the premultiplied Windows bitmap.
func rgba(out []byte, src []uint32) {
	for i, c := range src {
		a := c >> 24
		r, g, b := c>>16&255, c>>8&255, c&255
		if a > 0 && a < 255 {
			r = (r*255 + a/2) / a
			g = (g*255 + a/2) / a
			b = (b*255 + a/2) / a
		}
		j := i * 4
		out[j], out[j+1], out[j+2], out[j+3] = byte(r), byte(g), byte(b), byte(a)
	}
}
func (f *feed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; frame-ancestors 'none'")
	if r.Method != "GET" || r.Host != webAddress || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.URL.Path == "/" {
		h.Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.URL.Path != "/frame" || r.Header.Get("X-PixelPaw") != "1" {
		http.NotFound(w, r)
		return
	}
	buf := framePool.Get().(*[480 * 480 * 4]byte)
	defer framePool.Put(buf)
	f.mu.Lock()
	seq := strconv.FormatUint(f.seq, 10)
	if r.Header.Get("X-Last-Frame") == seq {
		f.mu.Unlock()
		w.WriteHeader(204)
		return
	}
	h.Set("X-Frame", seq)
	n := f.count
	if n > 0 {
		rgba(buf[:], f.argb[:n])
	}
	f.mu.Unlock()
	if n == 0 {
		w.WriteHeader(204)
		return
	}
	h.Set("Content-Type", "application/octet-stream")
	w.Write(buf[:n*4])
}
