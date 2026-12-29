package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// แก้ไฟร์วอลล์ของเครื่องจริง จึงรันเฉพาะบนเครื่องทดสอบ: KQ_FW_TEST=1
func TestFirewall(t *testing.T) {
	if os.Getenv("KQ_FW_TEST") == "" {
		t.Skip()
	}
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Minute)
	defer stop()
	n, _ := localNets()
	t.Log(n)
	run := func(s string) string {
		out, err := powershell(ctx, s)
		if err != nil {
			t.Fatal(s, err, out)
		}
		return out
	}
	was := run(`(Get-NetFirewallProfile|%{"$($_.Name)=$($_.Enabled)"}) -join ','`)
	t.Log(was)
	run(`Set-NetFirewallProfile -All -Enabled True`)
	at := time.Now()
	if s := firewallState(8080, n[0].Name); s != "none" {
		t.Errorf("ยังไม่มีกติกา: %q", s)
	}
	t.Log("ใช้เวลา", time.Since(at))
	exe := strings.ReplaceAll(exePath(), "'", "''")
	run(`New-NetFirewallRule -DisplayName kqtest -Direction Inbound -Program '` + exe + `' -Action Block | Out-Null`)
	t.Log(exe, run(`Get-NetFirewallRule -DisplayName kqtest|%{($_|Get-NetFirewallApplicationFilter).Program}`))
	if s := firewallState(8080, n[0].Name); s != "block" {
		t.Errorf("ถูกกั้น: %q", s)
	}
	for range 2 { // กดซ้ำได้ ไม่เพิ่มกติกาซ้อน
		if err := allowWiFi(8080); err != nil {
			t.Fatal(err)
		}
	}
	if s := firewallState(8080, n[0].Name); s != "" {
		t.Errorf("อนุญาตแล้ว: %q", s)
	}
	if c := run(`@(Get-NetFirewallRule -DisplayName PartyQueue).Count`); c != "1" {
		t.Errorf("กติกา %s ข้อ", c)
	}
	if s := firewallState(9999, n[0].Name); s != "none" {
		t.Errorf("ช่องอื่นต้องยังปิด: %q", s)
	}
	run(`Remove-NetFirewallRule -DisplayName PartyQueue`)
}
