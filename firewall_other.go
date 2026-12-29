//go:build !windows

package main

import "os"

// บนระบบอื่นไม่ตรวจ ชุดทดสอบใช้ไฟล์แทนผลของ Windows
func firewallState(int, string) string {
	if b, err := os.ReadFile(os.Getenv("KQ_DOOR")); err == nil {
		return string(b)
	}
	return ""
}

func firewallFix(int) error {
	if p := os.Getenv("KQ_DOOR"); p != "" {
		return os.WriteFile(p, nil, 0o600)
	}
	return nil
}

func allowWiFi(int) error { return nil }
