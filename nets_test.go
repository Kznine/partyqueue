package main

import (
	"net"
	"testing"
)

func TestRankNets(t *testing.T) {
	eth := net.FlagUp | net.FlagBroadcast | net.FlagMulticast
	wifi := netCard{"Wi-Fi", eth, "a4:b1:c1:00:00:01", net.IPv4(192, 168, 1, 5), 24}
	proton := netCard{"ProtonVPN", net.FlagUp, "", net.IPv4(10, 2, 0, 2), 32}
	for _, c := range []struct {
		why   string
		cards []netCard
		out   net.IP
		want  string
		vpn   bool
	}{
		{"VPN เป็นทางออกเน็ต ยังใช้ไวไฟจริง", []netCard{proton, wifi}, proton.ip, "192.168.1.5", true},
		{"VPN แบบการ์ด TAP ชื่อทั่วไป", []netCard{{"Ethernet 3", eth, "00:ff:12:34:56:78", net.IPv4(10, 8, 0, 6), 24}, wifi}, net.IPv4(10, 8, 0, 6), "192.168.1.5", true},
		{"ชื่อการ์ดภาษาอื่น ดูจากชนิดการ์ด", []netCard{{"การเชื่อมต่อ 2", net.FlagUp | net.FlagMulticast, "", net.IPv4(172, 16, 0, 2), 24}, wifi}, net.IPv4(172, 16, 0, 2), "192.168.1.5", true},
		{"Hyper-V และ VirtualBox ไม่แย่งที่", []netCard{{"vEthernet (WSL)", eth, "00:15:5d:01:02:03", net.IPv4(172, 28, 0, 1), 20}, {"Ethernet 4", eth, "0a:00:27:00:00:05", net.IPv4(192, 168, 56, 1), 24}, wifi}, wifi.ip, "192.168.1.5", false},
		{"สวิตช์ Hyper-V ที่ครอบการ์ดจริง ยังใช้ได้", []netCard{{"vEthernet (External)", eth, "a4:b1:c1:00:00:01", net.IPv4(192, 168, 1, 9), 24}}, net.IPv4(192, 168, 1, 9), "192.168.1.9", false},
		{"มีสายแลนกับไวไฟ ใช้ใบที่ต่อเน็ต", []netCard{{"Ethernet", eth, "a4:b1:c1:00:00:02", net.IPv4(192, 168, 137, 1), 24}, wifi}, wifi.ip, "192.168.1.5", false},
		{"ไวไฟบ้านที่ใช้เลข 10", []netCard{{"Wi-Fi", eth, "a4:b1:c1:00:00:01", net.IPv4(10, 2, 0, 9), 24}}, net.IPv4(10, 2, 0, 9), "10.2.0.9", false},
		{"Tailscale เปิดค้างไว้ ไม่นับว่าเน็ตผ่าน VPN", []netCard{{"Tailscale", net.FlagUp, "", net.IPv4(100, 90, 1, 2), 32}, wifi}, wifi.ip, "192.168.1.5", false},
		{"มีแต่ VPN", []netCard{proton}, proton.ip, "10.2.0.2", true},
	} {
		l, vpn := rankNets(c.cards, c.out)
		if len(l) != len(c.cards) || l[0].IP != c.want || vpn != c.vpn {
			t.Errorf("%s: %v %v", c.why, l, vpn)
		}
	}
	l, vpn := localNets()
	t.Log("เครื่องนี้:", l, vpn)
}
