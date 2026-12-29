package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ใช้เน็ตจริง จึงรันเฉพาะเมื่อสั่ง: KQ_NET_TEST=1
func TestTunnelDownload(t *testing.T) {
	if os.Getenv("KQ_NET_TEST") == "" {
		t.Skip("ไม่ได้ขอทดสอบกับเน็ตจริง")
	}
	a := &App{dir: t.TempDir()}
	p, err := a.tunnelBinary()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(p, "--version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "cloudflared version") {
		t.Fatal(string(out), err)
	}
	t.Log(strings.TrimSpace(string(out)))
}

func TestLookupIP(t *testing.T) {
	body := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
	defer s.Close()
	old := dohURL
	dohURL = s.URL
	defer func() { dohURL = old }()
	for _, x := range [][2]string{
		{`{"Status":3}`, ""},
		{`{"Answer":[{"type":5,"data":"a.example."},{"type":1,"data":"104.16.1.2"}]}`, "104.16.1.2"},
		{`<html>`, ""},
	} {
		body = x[0]
		if g := lookupIP(context.Background(), "x.trycloudflare.com"); g != x[1] {
			t.Errorf("%s: ได้ %q", x[0], g)
		}
	}
}

// เปิดโปรแกรมซ้ำต้องไม่เขียนทับไฟล์ส่วนขยายที่ Chrome อาจกำลังอ่าน
func TestWriteExtKeepsFiles(t *testing.T) {
	a := &App{dir: t.TempDir()}
	a.writeExt()
	defer os.RemoveAll(a.extPath)
	p := filepath.Join(a.extPath, "manifest.json")
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(p, past, past); err != nil {
		t.Fatal(err)
	}
	a.writeExt()
	st, err := os.Stat(p)
	if err != nil || time.Since(st.ModTime()) < 30*time.Minute || st.Size() < 200 {
		t.Fatal("ไฟล์ถูกเขียนทับ", err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.writeExt()
	if st, _ := os.Stat(p); st.Size() < 200 {
		t.Fatal("ไฟล์เก่าไม่ถูกแก้ให้ตรงรุ่น")
	}
}
