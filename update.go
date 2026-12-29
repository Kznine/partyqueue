package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const version = "1.5"

// update รับไฟล์ PartyQueue.zip รุ่นใหม่จากหน้าควบคุมบนเครื่องหลักเท่านั้น
// เครื่องอื่นในวง Wi-Fi ทำไม่ได้ แม้รู้รหัส เพราะเป็นการเปลี่ยนตัวโปรแกรม
func (a *App) update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	say := func(code int, k, v string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{k: v})
	}
	a.mu.Lock()
	host := a.isHost(r)
	a.mu.Unlock()
	if !host || !remoteLoopback(r) || !localName(r) || r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("X-Party-Update") != "1" {
		say(403, "error", "อัปเดตได้จากหน้าควบคุมบนเครื่องหลักเท่านั้น (localhost)")
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 80<<20))
	if err != nil {
		say(400, "error", "อ่านไฟล์ไม่ครบ ลองอีกครั้ง")
		return
	}
	v, err := a.install(b)
	if err != nil {
		log.Println("อัปเดต:", err)
		say(400, "error", err.Error())
		return
	}
	say(200, "version", v)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go func() {
		time.Sleep(600 * time.Millisecond)
		a.restart <- struct{}{}
	}()
}

func (a *App) install(b []byte) (string, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "", fmt.Errorf("ไฟล์นี้ไม่ใช่ PartyQueue.zip")
	}
	var bin []byte
	for _, f := range z.File {
		if path.Base(f.Name) == "PartyQueue.exe" && f.UncompressedSize64 < 100<<20 {
			rc, err := f.Open()
			if err != nil {
				return "", fmt.Errorf("ไฟล์อัปเดตเสียหาย ดาวน์โหลดใหม่อีกครั้ง")
			}
			bin, err = io.ReadAll(io.LimitReader(rc, 100<<20))
			rc.Close()
			if err != nil { // zip ตรวจ checksum ให้ตอนอ่านจบ
				return "", fmt.Errorf("ไฟล์อัปเดตเสียหาย ดาวน์โหลดใหม่อีกครั้ง")
			}
		}
	}
	if bin == nil {
		return "", fmt.Errorf("ไม่พบ PartyQueue.exe ในไฟล์นี้")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	next := filepath.Join(filepath.Dir(exe), "PartyQueue-new.exe")
	if err := os.WriteFile(next, bin, 0o755); err != nil {
		return "", fmt.Errorf("เขียนไฟล์ในโฟลเดอร์โปรแกรมไม่ได้ ย้ายโปรแกรมไปไว้ที่ Desktop แล้วลองใหม่")
	}
	// ลองเปิดตัวใหม่ก่อน ถ้าเปิดไม่ได้ ตัวเดิมยังอยู่ครบ
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	out, err := exec.CommandContext(ctx, next, "--version").Output()
	v, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "PartyQueue ")
	if err != nil || !ok {
		_ = os.Remove(next)
		return "", fmt.Errorf("โปรแกรมรุ่นใหม่เปิดไม่ได้ จึงใช้รุ่นเดิมต่อ")
	}
	old := exe + ".old"
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return "", fmt.Errorf("เปลี่ยนไฟล์โปรแกรมไม่ได้: %w", err)
	}
	if err := os.Rename(next, exe); err != nil {
		_ = os.Rename(old, exe)
		return "", fmt.Errorf("เปลี่ยนไฟล์โปรแกรมไม่ได้: %w", err)
	}
	a.exe = exe
	return v, nil
}

func (a *App) relaunch(browser bool) {
	a.save()
	c := exec.Command(a.exe)
	c.Env = append(os.Environ(), fmt.Sprintf("KQ_PORT=%d", a.port))
	if !browser {
		c.Env = append(c.Env, "KQ_NO_BROWSER=1")
	}
	ownWindow(c)
	if err := c.Start(); err != nil {
		log.Println("เปิดรุ่นใหม่ไม่ได้ ให้ดับเบิลคลิก PartyQueue.exe เอง:", err)
	}
}

func cleanOld() {
	if exe, err := os.Executable(); err == nil {
		for range 10 {
			if err := os.Remove(exe + ".old"); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(time.Second)
		}
	}
}
