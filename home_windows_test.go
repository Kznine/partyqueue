package main

import (
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// Windows ต้องตอบชื่อเครื่องทางมัลติแคสต์เอง แบบที่ iPhone ถาม
func TestWindowsAnswersName(t *testing.T) {
	if os.Getenv("KQ_FW_TEST") == "" {
		t.Skip()
	}
	name := homeName()
	if name == "" {
		t.Fatal("ไม่มีชื่อเครื่อง")
	}
	nets, _ := localNets()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(nets[0].IP)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	q := []byte{0, 7, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, p := range strings.Split(name, ".") {
		q = append(append(q, byte(len(p))), p...)
	}
	q = append(q, 0, 0, 1, 0x80, 1) // A ขอคำตอบกลับตรง ๆ
	b := make([]byte, 1500)
	for range 5 {
		_, _ = c.WriteToUDP(q, &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353})
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, from, err := c.ReadFromUDP(b)
		if err == nil && n > 12 && b[7] > 0 && strings.Contains(string(b[:n]), string(net.ParseIP(nets[0].IP).To4())) {
			t.Log(name, "ตอบโดย", from, nets[0].IP)
			return
		}
		t.Log(n, from, err)
	}
	t.Error("Windows ไม่ตอบชื่อเครื่อง", name)
}
