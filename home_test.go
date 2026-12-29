package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIcons(t *testing.T) {
	a, _ := newApp(t.TempDir())
	h := a.routes()
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 {
			t.Fatal(p, w.Code)
		}
		return w
	}
	for _, p := range []string{"/favicon.ico", "/apple-touch-icon.png", "/apple-touch-icon-precomposed.png"} {
		if k := http.DetectContentType(get(p).Body.Bytes()); k != "image/png" {
			t.Error(p, k)
		}
	}
	im, err := png.Decode(bytes.NewReader(get("/assets/icon-180.png").Body.Bytes()))
	if err != nil || im.Bounds().Dx() != 180 {
		t.Fatal(err)
	}
	if _, _, _, al := im.At(0, 0).RGBA(); al != 0xffff { // iPhone เติมพื้นดำให้ส่วนที่โปร่งใส
		t.Error("ไอคอน iPhone ต้องทึบ")
	}
	for p, start := range map[string]string{"/app.webmanifest": "/", "/control.webmanifest": "/control"} {
		var m struct {
			Start string `json:"start_url"`
			Icons []struct{ Src string }
		}
		if err := json.Unmarshal(get(p).Body.Bytes(), &m); err != nil || m.Start != start || len(m.Icons) != 3 {
			t.Error(p, err, m)
		}
		for _, i := range m.Icons {
			get(i.Src)
		}
	}
	for n, want := range map[string]bool{"desktop-ab12": true, "คอมบ้าน": false, "a_b": false, "-x": false, "": false} {
		if nameRe.MatchString(n) != want {
			t.Error(n)
		}
	}
}
