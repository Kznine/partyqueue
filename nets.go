package main

import (
	"net"
	"regexp"
	"sort"
	"time"
)

// เลือกที่อยู่ให้มือถือในบ้านเข้าได้ ไวไฟหรือสายแลนจริงมาก่อน VPN และการ์ดเสมือน

type Net struct {
	IP   string `json:"ip"`
	Name string `json:"name"`
	Kind string `json:"kind"` // lan, virtual, vpn
}

type netCard struct {
	name  string
	flags net.Flags
	mac   string
	ip    net.IP
	ones  int
}

var (
	vpnRe     = regexp.MustCompile(`(?i)vpn|wireguard|wintun|nordlynx|proton|tailscale|zerotier|hamachi|\bwarp\b|cloudflare|\btap\b|^(tun|tap|wg|ppp|utun|ipsec)\d*`)
	virtualRe = regexp.MustCompile(`(?i)vethernet|hyper-v|\bwsl\b|virtualbox|vmware|vmnet|docker|^(br-|veth|virbr|vboxnet)`)
	// การ์ดเสมือนใช้เลขผู้ผลิตของตัวเอง ดูจากตรงนี้ได้แม้ผู้ใช้เปลี่ยนชื่อการ์ด
	virtualMac = map[string]bool{"00:15:5d": true, "0a:00:27": true, "08:00:27": true, "00:50:56": true, "00:0c:29": true, "00:05:69": true, "02:42:": true}
	cgnat      = net.IPNet{IP: net.IPv4(100, 64, 0, 0).To4(), Mask: net.CIDRMask(10, 32)}
)

func (c netCard) kind() string {
	mac := ""
	if len(c.mac) >= 8 {
		mac = c.mac[:8]
	}
	switch {
	case c.flags&net.FlagPointToPoint != 0, c.flags&net.FlagBroadcast == 0, c.ones >= 31, cgnat.Contains(c.ip), vpnRe.MatchString(c.name), mac == "00:ff:00", len(mac) > 0 && mac[:5] == "00:ff":
		return "vpn"
	case virtualRe.MatchString(c.name), virtualMac[mac], len(mac) >= 6 && virtualMac[mac[:6]]:
		return "virtual"
	}
	return "lan"
}

// rankNets เรียงที่อยู่ที่มือถือน่าจะเข้าได้ขึ้นก่อน และบอกว่าเน็ตของเครื่องวิ่งผ่าน VPN อยู่ไหม
func rankNets(cards []netCard, out net.IP) ([]Net, bool) {
	l, seen, vpn := []Net{}, map[string]bool{}, false
	for _, c := range cards {
		v4 := c.ip.To4()
		if v4 == nil || c.flags&net.FlagUp == 0 || v4.IsLoopback() || v4.IsLinkLocalUnicast() || seen[v4.String()] {
			continue
		}
		seen[v4.String()] = true
		l = append(l, Net{v4.String(), c.name, c.kind()})
		vpn = vpn || v4.Equal(out) && c.kind() == "vpn"
	}
	at := func(n Net) int {
		k := map[string]int{"lan": 0, "virtual": 2, "vpn": 4}[n.Kind]
		if n.IP != out.String() {
			k++ // แบบเดียวกันหลายใบ ใช้ใบที่ต่อเน็ตอยู่
		}
		return k
	}
	sort.SliceStable(l, func(i, j int) bool { return at(l[i]) < at(l[j]) })
	return l, vpn
}

func localNets() ([]Net, bool) {
	var out net.IP
	// ไม่ได้ส่งข้อมูลออก แค่ถามระบบว่าปกติออกเน็ตทางไหน
	if c, err := net.Dial("udp4", "8.8.8.8:53"); err == nil {
		out = c.LocalAddr().(*net.UDPAddr).IP
		c.Close()
	}
	cards := []netCard{}
	ifs, _ := net.Interfaces()
	for _, f := range ifs {
		as, _ := f.Addrs()
		for _, x := range as {
			if n, ok := x.(*net.IPNet); ok {
				ones, _ := n.Mask.Size()
				cards = append(cards, netCard{f.Name, f.Flags, f.HardwareAddr.String(), n.IP, ones})
			}
		}
	}
	return rankNets(cards, out)
}

var netCache struct {
	at   time.Time
	nets []Net
	vpn  bool
}

// netLocked คืนที่อยู่ที่ใช้อยู่ และ vpn: ว่าง ไม่มี, on มี VPN แต่ใช้ที่อยู่จริงได้, only มีแต่ที่อยู่ VPN
func (a *App) netLocked() (Net, string) {
	if time.Since(netCache.at) > 5*time.Second {
		netCache.nets, netCache.vpn = localNets()
		netCache.at = time.Now()
	}
	if len(netCache.nets) == 0 {
		return Net{IP: "localhost"}, ""
	}
	n := netCache.nets[0]
	for _, x := range netCache.nets {
		if x.IP == a.cfg.IP { // ที่เจ้าของงานเลือกเองมาก่อนเสมอ
			n = x
		}
	}
	switch {
	case n.Kind == "vpn":
		return n, "only"
	case netCache.vpn:
		return n, "on"
	}
	return n, ""
}

func (a *App) ipLocked() string {
	n, _ := a.netLocked()
	return n.IP
}

// watchNet เปลี่ยนคิวอาร์ให้เองเมื่อย้ายไวไฟหรือเปิดปิด VPN ระหว่างงาน
func (a *App) watchNet() {
	was := ""
	for {
		a.mu.Lock()
		n, vpn := a.netLocked()
		if now := n.IP + vpn; now != was {
			if was != "" {
				a.lanIn = false
				a.changedLocked()
				select {
				case a.doorKick <- struct{}{}:
				default:
				}
			}
			was = now
		}
		a.mu.Unlock()
		time.Sleep(6 * time.Second)
	}
}
