package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
)

// เซฟลิงก์ลงหน้าจอมือถือหรือคอม: ไอคอน ชื่อ และที่อยู่ที่ไม่เปลี่ยน

var nameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// homeName คือชื่อคอมในวง Wi-Fi เช่น desktop-ab12.local
// Windows 10 ขึ้นไปตอบชื่อนี้เอง (mDNS) iPhone และ Android 12 ขึ้นไปถามหาได้ มือถือลองเปิดก่อนแล้วจึงเสนอให้เซฟ
var homeName = sync.OnceValue(func() string {
	h, ok := os.LookupEnv("KQ_HOSTNAME")
	if !ok {
		h, _ = os.Hostname()
	}
	h, _, _ = strings.Cut(strings.ToLower(h), ".")
	if !nameRe.MatchString(h) || h == "localhost" {
		return ""
	}
	return h + ".local"
})

func webManifest(name, short, start string) []byte {
	type icon struct {
		Src     string `json:"src"`
		Sizes   string `json:"sizes"`
		Type    string `json:"type"`
		Purpose string `json:"purpose"`
	}
	b, _ := json.Marshal(map[string]any{
		"id": start, "name": name, "short_name": short, "lang": "th", "start_url": start, "scope": "/", "display": "standalone",
		"background_color": "#1B0B33", "theme_color": "#1B0B33",
		"icons": []icon{{"/assets/icon-512.png", "512x512", "image/png", "any"}, {"/assets/icon.png", "192x192", "image/png", "any"}, {"/assets/icon-mask.png", "512x512", "image/png", "maskable"}},
	})
	return b
}

func icons(m *http.ServeMux, web fs.FS) {
	send := func(path, kind string, b []byte) {
		m.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(b)
		})
	}
	send("/app.webmanifest", "application/manifest+json", webManifest("คิวเพลงปาร์ตี้", "คิวเพลง", "/"))
	send("/control.webmanifest", "application/manifest+json", webManifest("หน้าควบคุม คิวเพลงปาร์ตี้", "คุมคิวเพลง", "/control"))
	for path, f := range map[string]string{"/favicon.ico": "icon.png", "/apple-touch-icon.png": "icon-180.png", "/apple-touch-icon-precomposed.png": "icon-180.png"} { // บางเครื่องขอที่อยู่นี้เองโดยไม่ดูในหน้า
		b, _ := fs.ReadFile(web, "assets/"+f)
		send(path, "image/png", b)
	}
}
