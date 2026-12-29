package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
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
