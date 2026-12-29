package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// powershell ส่งคำสั่งทางช่องรับ ไม่เข้ารหัสและไม่ข้ามนโยบายของเครื่อง
func powershell(ctx context.Context, script string, env ...string) (string, error) {
	c := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", "-")
	c.Env = append(os.Environ(), env...)
	c.Stdin = strings.NewReader("& {\n" + script + "\n}\n\n")
	quiet(c)
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

func quiet(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// อ่านอย่างเดียว ไม่ต้องใช้สิทธิ์ผู้ดูแล ดูกติกาของโปรแกรมนี้กับชนิดเครือข่ายที่ใช้อยู่
const doorCheck = `$ErrorActionPreference='Stop'
$f=New-Object -ComObject HNetCfg.FwPolicy2
$bits=@()
try{ $k=(Get-NetConnectionProfile -InterfaceAlias $env:KQ_IF)[0].NetworkCategory; $bits=@(@{Public=4;Private=2;DomainAuthenticated=1}["$k"]) }catch{}
if(-not $bits -or -not $bits[0]){ $c=$f.CurrentProfileTypes; $bits=@(1,2,4|?{$c -band $_}) }
$mine=@($f.Rules|?{ $_.Enabled -and $_.Direction -eq 1 -and ($_.Protocol -eq 6 -or $_.Protocol -eq 256) -and (($_.ApplicationName -and [Environment]::ExpandEnvironmentVariables($_.ApplicationName) -ieq $env:KQ_EXE) -or (-not $_.ApplicationName -and -not $_.serviceName -and ("$($_.LocalPorts)" -split ',') -contains $env:KQ_P)) }|?{ $p="$($_.LocalPorts)"; -not $p -or $p -eq '*' -or ($p -split ',') -contains $env:KQ_P })
$r='ok'
foreach($b in $bits){
 if(-not $f.FirewallEnabled($b)){continue}
 if($f.BlockAllInboundTraffic($b)){$r='all';break}
 $m=@($mine|?{$_.Profiles -band $b})
 if(@($m|?{$_.Action -eq 0}).Count -gt 0){$r='block';break}
 if($f.DefaultInboundAction($b) -ne 1 -and @($m|?{$_.Action -eq 1}).Count -eq 0){$r='none'}
}
$r`

func exePath() string {
	p, _ := os.Executable()
	u, err := syscall.UTF16FromString(p) // ชื่อย่อแบบ RUNNER~1 ไม่ตรงกับที่ไฟร์วอลล์เก็บ
	if err != nil {
		return p
	}
	b := make([]uint16, 1024)
	if n, err := syscall.GetLongPathName(&u[0], &b[0], uint32(len(b))); err == nil && n > 0 && int(n) < len(b) {
		return syscall.UTF16ToString(b[:n])
	}
	return p
}

// firewallState คืนค่าว่างเมื่อเข้าได้หรือไม่แน่ใจ จะได้ไม่เตือนผิด
func firewallState(port int, card string) string {
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Second)
	defer stop()
	s, err := powershell(ctx, doorCheck, "KQ_EXE="+exePath(), "KQ_IF="+card, fmt.Sprintf("KQ_P=%d", port))
	if err != nil || s == "ok" || s != "block" && s != "none" && s != "all" {
		return ""
	}
	return s
}

// allowWiFi ทำงานในโปรแกรมที่เปิดด้วยสิทธิ์ผู้ดูแล ล้างกติกาเดิมของโปรแกรมนี้ แล้วอนุญาตเฉพาะช่องนี้กับเครื่องในวงเดียวกัน
func allowWiFi(port int) error {
	for i, a := range [][]string{
		{"delete", "rule", "name=all", "dir=in", "program=" + exePath()},
		{"add", "rule", "name=PartyQueue", "dir=in", "action=allow", "program=" + exePath(), "protocol=TCP", fmt.Sprintf("localport=%d", port), "remoteip=localsubnet", "profile=any", "enable=yes"},
	} {
		c := exec.Command("netsh", append([]string{"advfirewall", "firewall"}, a...)...)
		quiet(c)
		if b, err := c.CombinedOutput(); err != nil && i > 0 { // ไม่มีกติกาเดิมให้ล้าง ไม่ใช่ข้อผิดพลาด
			return fmt.Errorf("%w: %s", err, b)
		}
	}
	return nil
}

// firewallFix ให้ Windows ถามสิทธิ์ผู้ดูแลเอง แล้วรอดูผล
func firewallFix(port int) error {
	u := func(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, u("runas"), u(exePath()), u(fmt.Sprintf("--allow-wifi %d", port)), 0, 0)
	if r <= 32 {
		return errors.New("ไม่ได้รับอนุญาต")
	}
	time.Sleep(3 * time.Second)
	return nil
}
