package main

import (
	"net"
	"net/http"
	"time"
)

// ไฟร์วอลล์ของ Windows กั้นมือถือเงียบ ๆ ได้ จึงตรวจให้และบอกบนหน้าจอ แก้เฉพาะเมื่อเจ้าของงานกดเอง

// watchDoor ตรวจตอนเปิดโปรแกรม แล้วตรวจซ้ำห่าง ๆ เผื่อย้ายไวไฟหรือเพิ่งกดอนุญาต
func (a *App) watchDoor() {
	for {
		a.checkDoor()
		a.mu.Lock()
		wait := 3 * time.Minute
		if a.st.Door != "" {
			wait = 20 * time.Second
		}
		a.mu.Unlock()
		select {
		case <-time.After(wait):
		case <-a.doorKick:
		}
	}
}

func (a *App) checkDoor() {
	a.mu.Lock()
	n, _ := a.netLocked()
	port, in := a.port, a.lanIn
	a.mu.Unlock()
	door := ""
	if !in && n.Kind != "vpn" { // มีมือถือเข้ามาถึงแล้ว แปลว่าไม่ได้กั้น
		door = firewallState(port, n.Name)
	}
	a.mu.Lock()
	if a.st.Door != door && !(door != "" && a.lanIn) {
		a.st.Door = door
		a.changedLocked()
	}
	a.mu.Unlock()
}

// lanLocked จำว่ามีเครื่องอื่นในบ้านเข้ามาถึงแล้ว
func (a *App) lanLocked(r *http.Request) {
	if a.lanIn || r.Header.Get("Cf-Ray") != "" {
		return
	}
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	if err != nil || ip == nil || ip.IsLoopback() {
		return
	}
	for _, n := range netCache.nets {
		if n.IP == ip.String() {
			return
		}
	}
	a.lanIn = true
	if a.st.Door != "" {
		a.st.Door = ""
		a.changedLocked()
	}
}

func (a *App) fixDoor(c *ctx) (any, error) {
	if !remoteLoopback(c.r) || !localName(c.r) {
		return nil, fail(403, "กดได้จากคอมเครื่องหลักเท่านั้น")
	}
	a.mu.Lock()
	port := a.port
	a.mu.Unlock()
	if err := firewallFix(port); err != nil {
		return nil, fail(409, "ยังไม่ได้อนุญาต กดอีกครั้งแล้วเลือก ใช่ ในหน้าต่างของ Windows")
	}
	a.checkDoor()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.Door != "" {
		return nil, fail(409, "ยังถูกกั้นอยู่ อาจเป็นแอนติไวรัส เปิดสวิตช์ แขกใช้เน็ตไหนก็เข้าได้ แทนได้")
	}
	return nil, nil
}
