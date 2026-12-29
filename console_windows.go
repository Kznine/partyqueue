package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

// setupConsole ให้หน้าต่างดำแสดงภาษาไทยได้
func setupConsole() {
	if os.Getenv("KQ_PORT") != "" { // เปิดจากการอัปเดต ต้องต่อเข้าหน้าต่างใหม่เอง
		if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
			os.Stdout, os.Stderr = f, f
			log.SetOutput(f)
		}
	}
	k := syscall.NewLazyDLL("kernel32.dll")
	_, _, _ = k.NewProc("SetConsoleOutputCP").Call(65001)
}

// ownWindow เปิดรุ่นใหม่ในหน้าต่างของตัวเอง เพราะหน้าต่างเดิมอาจปิดตามรุ่นเก่า
func ownWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x10} // CREATE_NEW_CONSOLE
}
