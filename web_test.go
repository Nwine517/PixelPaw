package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebFeed(t *testing.T) {
	f := new(feed)
	get := func(path, host, last string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://"+host+path, nil)
		r.Header.Set("X-PixelPaw", "1")
		r.Header.Set("X-Last-Frame", last)
		w := httptest.NewRecorder()
		f.ServeHTTP(w, r)
		return w
	}
	if get("/", "example.com", "").Code != 403 || get("/", webAddress, "").Code != 200 || get("/frame", webAddress, "").Code != 204 {
		t.Fatal("page or access")
	}
	f.push([]uint32{0, 0xff123456, 0x80800000})
	w := get("/frame", webAddress, "")
	if !bytes.Equal(w.Body.Bytes(), []byte{0, 0, 0, 0, 18, 52, 86, 255, 255, 0, 0, 128}) {
		t.Fatal(w.Body.Bytes())
	}
	if get("/frame", webAddress, w.Header().Get("X-Frame")).Code != 204 {
		t.Fatal("duplicate")
	}
}
func TestWebLocal(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	f := new(feed)
	if err := f.start(); err != nil {
		t.Fatal(err)
	}
	defer f.server.Close()
	resetScene(t)
	sample()
	frame(0)
	dst := make([]uint32, N*N/4)
	quickResolve(dst)
	f.push(dst)
	req, _ := http.NewRequest("GET", "http://"+webAddress+"/frame", nil)
	req.Header.Set("X-PixelPaw", "1")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	if err != nil || len(b) != len(dst)*4 || b[3] != 0 {
		t.Fatal("frame")
	}
}
