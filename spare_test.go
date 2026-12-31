package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSpareGuests(t *testing.T) { // แขกฟังหรือส่งไฟล์ไม่ได้
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.cfg.Spares = []Spare{{"abc.mp3", "ก"}}
	h := a.routes()
	do := func(method, path, typ string, host bool) int {
		r := httptest.NewRequest(method, path, strings.NewReader("x"))
		r.RemoteAddr, r.Host = "192.168.1.9:5000", "192.168.1.5:8080"
		if typ != "" {
			r.Header.Set("Content-Type", typ)
		}
		if host {
			r.AddCookie(&http.Cookie{Name: "kq_host", Value: a.cfg.HostToken})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range []struct {
		m, p, typ string
		host      bool
		want      int
	}{{"GET", "/spare/abc.mp3", "", false, 404}, {"GET", "/api/spare", "", false, 403}, {"GET", "/api/net", "", false, 403}, {"POST", "/api/spare/add?name=a.mp3", "application/octet-stream", false, 403}, {"POST", "/api/spare/add?name=a.mp3", "text/plain", true, 415}, {"POST", "/api/spare/add?name=a.exe", "application/octet-stream", true, 400}, {"POST", "/api/spare/add?name=..%5C..%2Fa.mp3", "application/octet-stream", true, 200}, {"GET", "/spare/..%2Fconfig.json", "", true, 404}} {
		if got := do(c.m, c.p, c.typ, c.host); got != c.want {
			t.Errorf("%s %s host=%v ได้ %d ต้องได้ %d", c.m, c.p, c.host, got, c.want)
		}
	}
	if n := a.cfg.Spares[1].Name; n != "a" {
		t.Errorf("ชื่อไฟล์ %q", n)
	}
}

func TestLate(t *testing.T) { // โหลดไม่ขึ้นสลับไปทีหลังหนึ่งครั้ง เพลงไม่หาย
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.st.AutoOff = true
	a.startLocked(Song{Key: "a", VID: "demoSong000", Title: "ก"})
	a.lateLocked()
	if a.st.Now.Key != "a" {
		t.Fatal("ไม่มีเพลงอื่น ต้องอยู่เพลงเดิม")
	}
	a.st.Queue = []Song{{Key: "b", VID: "demoSong001"}, {Key: "c", VID: "demoSong002"}}
	a.lateLocked()
	if a.st.Now.Key != "b" || len(a.st.Queue) != 2 || a.st.Queue[0].Key != "a" || !a.st.Queue[0].Late {
		t.Fatal(a.st.Now, a.st.Queue)
	}
	a.nextLocked()
	a.lateLocked()
	if a.st.Now.Key != "c" || len(a.st.Queue) != 0 {
		t.Fatal(a.st.Now, a.st.Queue)
	}
}
