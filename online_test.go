package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	for _, x := range []struct {
		body, ip string
		sure     bool
	}{
		{`{"Status":3}`, "", true},
		{`{"Status":2}`, "", false},
		{`{"Status":0,"Answer":[{"type":5,"data":"a.example."},{"type":1,"data":"104.16.1.2"}]}`, "104.16.1.2", true},
		{`<html>`, "", false},
	} {
		body = x.body
		if g, ok := lookupIP(context.Background(), s.URL, "x.trycloudflare.com"); g != x.ip || ok != x.sure {
			t.Errorf("%s: ได้ %q %v", x.body, g, ok)
		}
	}
}

// ชื่อลิงก์มาช้าต้องรอลิงก์เดิม ไม่ทิ้ง และคอมที่ต่อไม่ถึงต้องไม่ฆ่าลิงก์ที่แขกอาจใช้ได้
func TestReachableWaits(t *testing.T) {
	a := &App{pubID: "me", wake: make(chan struct{}), yt: &YT{}}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("me")) }))
	defer s.Close()
	oldStep, oldWait, oldFind := pubStep, pubWait, findName
	defer func() { pubStep, pubWait, findName = oldStep, oldWait, oldFind }()
	pubStep = time.Millisecond
	host := strings.TrimPrefix(s.URL, "http://")
	seen := 0
	findName = func(_ context.Context, _ string, i int) (string, bool) {
		if seen = i; i < 60 {
			return "", true
		}
		return "127.0.0.1", true
	}
	if ok, note := a.reachable(context.Background(), "http://"+host); !ok || note != "" || seen != 60 {
		t.Fatal("ต้องรอจนชื่อมา", ok, note, seen)
	}
	if a.pubErr != pubSlow {
		t.Fatal("ระหว่างรอต้องบอกว่ากำลังรอ", a.pubErr)
	}
	s.Close()
	if ok, note := a.reachable(context.Background(), "http://"+host); !ok || note != pubBlind {
		t.Fatal("ชื่อมีแล้วแต่คอมต่อไม่ถึง ต้องไม่ทิ้งลิงก์", ok, note)
	}
	findName = func(context.Context, string, int) (string, bool) { return "", true }
	pubWait = 50 * time.Millisecond
	if ok, note := a.reachable(context.Background(), "http://"+host); ok || note != pubNever {
		t.Fatal(ok, note)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if ok, _ := a.reachable(ctx, "http://"+host); ok {
		t.Fatal("ปิดสวิตช์แล้วต้องเลิกรอ")
	}
}

// ลิงก์จริงกับ Cloudflare จริง ดูว่าใช้เวลาเท่าไร: KQ_LINK_TEST=1
func TestTunnelReal(t *testing.T) {
	if os.Getenv("KQ_LINK_TEST") == "" {
		t.Skip("ไม่ได้ขอทดสอบกับลิงก์จริง")
	}
	a := &App{dir: t.TempDir(), pubID: randHex(8), wake: make(chan struct{}), yt: &YT{}, pubKick: make(chan struct{}, 1)}
	a.cfg.Public = true
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(a.pubID)) }))
	defer s.Close()
	_, p, _ := net.SplitHostPort(strings.TrimPrefix(s.URL, "http://"))
	a.port, _ = strconv.Atoi(p)
	start := time.Now()
	go a.tunnel()
	links, last := 0, ""
	for time.Since(start) < 11*time.Minute {
		time.Sleep(500 * time.Millisecond)
		a.mu.Lock()
		now, note := a.st.Pub, a.pubErr
		a.mu.Unlock()
		if now+note != last {
			last = now + note
			t.Log(time.Since(start).Round(time.Second), now, note)
			if now == "starting" && note == "" {
				links++
			}
		}
		if now == "on" {
			t.Log("ใช้ได้หลัง", time.Since(start).Round(time.Second), "ขอลิงก์", links, "ครั้ง")
			a.setPublic(false)
			time.Sleep(time.Second)
			if note != "" {
				t.Fatal(note)
			}
			return
		}
	}
	a.setPublic(false)
	t.Fatal("ลิงก์ไม่ขึ้น")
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
