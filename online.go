package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// อัปเดตจาก GitHub และลิงก์ให้แขกเข้าจากเน็ตไหนก็ได้ (เจ้าของงานเป็นคนเปิดเอง)

const (
	repo      = "Kznine/partyqueue"
	assetName = "PartyQueue.zip"
)

type ghAsset struct {
	Name   string
	Digest string
	URL    string `json:"browser_download_url"`
}

func ghLatest(ctx context.Context, repo string) (string, []ghAsset, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", env("KQ_GH", "https://api.github.com")+"/repos/"+repo+"/releases/latest", nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "PartyQueue/"+version)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", nil, fmt.Errorf("github: %s", res.Status)
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Assets []ghAsset
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&r)
	return strings.TrimLeft(r.Tag, "vV. "), r.Assets, err
}

// ghFetch ดาวน์โหลดแล้วเทียบลายนิ้วมือไฟล์กับที่ GitHub บอก ไม่ตรงหรือไม่มีก็ไม่ใช้
func ghFetch(ctx context.Context, l []ghAsset, name string) ([]byte, error) {
	for _, x := range l {
		if x.Name != name {
			continue
		}
		want, ok := strings.CutPrefix(x.Digest, "sha256:")
		if !ok {
			return nil, fmt.Errorf("ไฟล์ %s ไม่มีลายนิ้วมือให้ตรวจ", name)
		}
		req, err := http.NewRequestWithContext(ctx, "GET", x.URL, nil)
		if err != nil {
			return nil, err
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, err := io.ReadAll(io.LimitReader(res.Body, 200<<20))
		if err != nil || res.StatusCode != 200 {
			return nil, fmt.Errorf("ดาวน์โหลด %s ไม่สำเร็จ", name)
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != want {
			return nil, fmt.Errorf("ไฟล์ %s ไม่ตรงกับต้นฉบับ", name)
		}
		return b, nil
	}
	return nil, fmt.Errorf("ไม่พบไฟล์ %s", name)
}

func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		n, m := 0, 0
		if i < len(x) {
			n, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			m, _ = strconv.Atoi(y[i])
		}
		if n != m {
			return n > m
		}
	}
	return false
}

func (a *App) checkUpdate(wait time.Duration) (string, []ghAsset) {
	ctx, stop := context.WithTimeout(context.Background(), wait)
	defer stop()
	v, l, err := ghLatest(ctx, repo)
	if err != nil || !newer(v, version) {
		v = ""
	}
	a.mu.Lock()
	if a.st.NewVer != v {
		a.st.NewVer = v
		a.changedLocked()
	}
	a.mu.Unlock()
	return v, l
}

// selfUpdate คืน true เมื่อติดตั้งแล้วและต้องเปิดใหม่
func (a *App) selfUpdate(first time.Duration) (bool, error) {
	v, l := a.checkUpdate(first)
	if v == "" {
		return false, nil
	}
	fmt.Printf("\n  กำลังดาวน์โหลดรุ่น %s\n", v)
	ctx, stop := context.WithTimeout(context.Background(), 4*time.Minute)
	defer stop()
	b, err := ghFetch(ctx, l, assetName)
	if err != nil {
		return false, err
	}
	if _, err = a.install(b); err != nil {
		return false, err
	}
	return true, nil
}

func (a *App) watchUpdates() {
	for {
		time.Sleep(3 * time.Hour)
		a.checkUpdate(20 * time.Second)
	}
}

// ---------- ลิงก์สาธารณะ

var tunnelRe = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)

func (a *App) pubFail(why string, err error) {
	a.mu.Lock()
	same := a.pubLog == why // ลองซ้ำแล้วติดเรื่องเดิม ไม่ต้องพิมพ์ซ้ำทุกรอบ
	a.pubErr, a.pubLog = why, why
	a.mu.Unlock()
	if !same {
		log.Println("ลิงก์สาธารณะ:", why, err)
	}
}

// pubSay บอกความคืบหน้าหรือข้อควรรู้ของลิงก์บนหน้าจอ
func (a *App) pubSay(why string) {
	a.mu.Lock()
	a.pubErr = why
	a.changedLocked()
	a.mu.Unlock()
}

func (a *App) setPub(state, url string) {
	a.mu.Lock()
	a.st.Pub, a.pubURL = state, url
	if state != "error" {
		a.pubErr = ""
	}
	if state == "on" || state == "" {
		a.pubLog = ""
	}
	a.changedLocked()
	a.mu.Unlock()
}

// tunnelBinary เตรียมโปรแกรม cloudflared ของ Cloudflare ดาวน์โหลดจากต้นทางครั้งแรกครั้งเดียว
func (a *App) tunnelBinary() (string, error) {
	if p := os.Getenv("KQ_TUNNEL"); p != "" {
		return p, nil
	}
	name, asset := "cloudflared.exe", "cloudflared-windows-"+runtime.GOARCH+".exe"
	if runtime.GOOS != "windows" {
		name, asset = "cloudflared", "cloudflared-"+runtime.GOOS+"-"+runtime.GOARCH
	}
	p := filepath.Join(a.dir, name)
	st, statErr := os.Stat(p)
	if statErr == nil && time.Since(st.ModTime()) < 120*24*time.Hour {
		return p, nil
	}
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Minute)
	defer stop()
	_, l, err := ghLatest(ctx, "cloudflare/cloudflared")
	var b []byte
	if err == nil {
		b, err = ghFetch(ctx, l, asset)
	}
	if err == nil {
		if err = os.WriteFile(p+".new", b, 0o755); err == nil {
			err = rename(p+".new", p)
		}
	}
	if err != nil && statErr == nil {
		return p, nil // ต่ออายุไม่ได้ ใช้ตัวเดิมไปก่อน
	}
	return p, err
}

func (a *App) publicOn() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Public
}

// tunnel เปิดลิงก์ไว้ตลอดที่สวิตช์เปิดอยู่ หลุดแล้วต่อใหม่เอง
func (a *App) tunnel() {
	wait, alt := 5*time.Second, false
	for {
		if !a.publicOn() {
			a.setPub("", "")
			<-a.pubKick
			alt = false
			wait = 5 * time.Second
			continue
		}
		a.setPub("starting", "")
		good, joined := a.runTunnel(alt)
		if good {
			wait = 5 * time.Second
		} else if !joined {
			alt = !alt // Wi-Fi บางที่กัน UDP สลับไปลองทาง TCP
		}
		if !a.publicOn() {
			continue
		}
		a.setPub("error", "")
		select {
		case <-time.After(wait):
		case <-a.pubKick:
		}
		wait = min(wait*2, 5*time.Minute)
	}
}

// noise คือบรรทัดที่ตัวช่วยพิมพ์ทุกครั้งแม้ใช้งานได้ ไม่ใช่สาเหตุ
func noise(t string) bool {
	return strings.Contains(t, "was empty") || strings.Contains(t, "DNS local resolver")
}

// runTunnel คืน (เคยขึ้นลิงก์ให้ใช้ได้, ต่อถึง Cloudflare แล้ว)
func (a *App) runTunnel(tcp bool) (good, joined bool) {
	bin, err := a.tunnelBinary()
	if err != nil {
		a.pubFail("ดาวน์โหลดตัวช่วยไม่สำเร็จ ตรวจอินเทอร์เน็ต VPN หรือแอนติไวรัส", err)
		return
	}
	cfg := filepath.Join(a.dir, "tunnel.yml") // ไฟล์ของเราเอง กันไปหยิบค่าของโปรแกรมอื่น
	_ = os.WriteFile(cfg, []byte("no-autoupdate: true\n"), 0o600)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	args := []string{"tunnel", "--no-autoupdate", "--config", cfg}
	if tcp {
		args = append(args, "--protocol", "http2")
	}
	c := exec.CommandContext(ctx, bin, append(args, "--url", fmt.Sprintf("http://127.0.0.1:%d", a.port))...)
	out, err := c.StderrPipe()
	if err != nil {
		return
	}
	a.mu.Lock()
	if !a.cfg.Public { // เพิ่งปิดสวิตช์ระหว่างดาวน์โหลด
		a.mu.Unlock()
		return
	}
	a.pubStop = stop
	a.mu.Unlock()
	if err := c.Start(); err != nil {
		a.pubFail("เปิดตัวช่วยไม่ได้ แอนติไวรัสอาจกั้นไว้", err)
		return
	}
	found, done, last := make(chan string, 1), make(chan struct{}), ""
	go func() {
		sc := bufio.NewScanner(out)
		sc.Buffer(nil, 1<<20)
		url := ""
		for sc.Scan() {
			t := sc.Text()
			if (strings.Contains(t, " ERR ") || strings.Contains(t, "failed")) && !noise(t) {
				last = t // อ่านหลัง done ปิดแล้วเท่านั้น
			}
			if u := tunnelRe.FindString(t); u != "" && !strings.Contains(u, "//api.") && url == "" {
				url = u
			}
			if url != "" && strings.Contains(t, "Registered tunnel connection") {
				select {
				case found <- url:
				default:
				}
			}
		}
		_ = c.Wait()
		stop() // ตัวช่วยหยุดเอง เลิกรอชื่อลิงก์ด้วย
		close(done)
	}()
	why := "ต่อ Cloudflare ไม่ได้ เครือข่ายหรือ VPN ของคอมอาจกั้นอยู่"
	select {
	case u := <-found:
		joined = true
		var note string
		if good, note = a.reachable(ctx, u); good {
			a.setPub("on", u)
			if note != "" {
				a.pubSay(note)
			}
		} else {
			why = note
			stop()
		}
	case <-time.After(50 * time.Second):
		stop()
	case <-done:
	}
	<-done
	if !good && a.publicOn() {
		if strings.Contains(last, "429") || strings.Contains(last, "Too Many") {
			why = "ขอลิงก์ถี่เกินไป Cloudflare ให้รอสักครู่"
		}
		a.pubFail(why, errors.New(last))
	}
	return
}

const (
	pubSlow  = "Cloudflare กำลังเปิดใช้ชื่อลิงก์ ช่วงนี้อาจรอหลายนาที เปิดโปรแกรมทิ้งไว้ได้เลย"
	pubNever = "รอชื่อลิงก์จาก Cloudflare นานเกินไป"
	pubBlind = "ลิงก์ขึ้นแล้ว แต่คอมเครื่องนี้เปิดเองไม่ได้ ลองสแกนด้วยเน็ตมือถือก่อนส่งให้แขก"
)

// จังหวะการรอ ชุดทดสอบย่อให้สั้น
var pubStep, pubWait = 4 * time.Second, 30 * time.Minute

// reachable รอจนลิงก์เปิดได้จริงก่อนขึ้นคิวอาร์ ชื่อใหม่ของ Cloudflare บางช่วงใช้เวลาหลายนาที
// ห้ามทิ้งแล้วขอใหม่ระหว่างรอ เพราะชื่อใหม่ต้องเริ่มรอตั้งแต่ต้น
func (a *App) reachable(ctx context.Context, u string) (bool, string) {
	if os.Getenv("KQ_TUNNEL") != "" {
		return true, ""
	}
	host := strings.TrimPrefix(u, "https://")
	start, dead := time.Now(), 0
	for i := 0; time.Since(start) < pubWait; i++ {
		select {
		case <-ctx.Done():
			return false, "ตัวช่วยหยุดทำงานระหว่างรอลิงก์"
		case <-time.After(pubStep):
		}
		if i == 10 {
			a.pubSay(pubSlow)
			log.Println("ลิงก์สาธารณะ: ได้ลิงก์แล้ว", pubSlow)
		}
		ip, sure := findName(ctx, host, i)
		if ip == "" && (sure || i < 15 || i%5 != 0) {
			continue // ยังไม่มีชื่อ อย่าถาม DNS ของเครื่อง เพราะ Windows กับเราเตอร์จะจำว่า "ไม่มี" ไว้นาน
		}
		ok, edge := a.tryLink(ctx, u, host, ip)
		if ok {
			if i >= 10 {
				log.Println("ลิงก์สาธารณะ: พร้อมแล้ว หลังรอ", time.Since(start).Round(time.Second))
			}
			return true, ""
		}
		if ip != "" && !edge {
			if dead++; dead >= 8 { // ชื่อมีจริงแล้วแต่คอมนี้ต่อไม่ถึง มือถือของแขกอาจเข้าได้ อย่าทิ้งลิงก์
				log.Println("ลิงก์สาธารณะ:", pubBlind)
				return true, pubBlind
			}
		}
	}
	return false, pubNever
}

// tryLink เปิดลิงก์จริงหนึ่งครั้ง คืน (ถึงโปรแกรมนี้, ต่อถึง Cloudflare)
func (a *App) tryLink(ctx context.Context, u, host, ip string) (bool, bool) {
	h := http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			var d net.Dialer
			if x, port, err := net.SplitHostPort(addr); err == nil && x == host && ip != "" {
				addr = net.JoinHostPort(ip, port)
			}
			return d.DialContext(ctx, network, addr)
		},
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", u+"/healthz", nil)
	if err != nil {
		return false, false
	}
	res, err := h.Do(req)
	if err != nil {
		return false, false
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 100))
	return string(b) == a.pubID, true
}

// findName หาที่อยู่ของลิงก์ คืน (ที่อยู่, คำตอบเชื่อได้) ถามเครื่องต้นทางของ Cloudflare ก่อน เพราะไม่จำคำตอบ "ไม่มี" ไว้
// ถาม DNS สาธารณะถี่ ๆ ไม่ได้ เพราะมันจะจำว่า "ไม่มี" แล้วแขกที่ใช้ DNS เดียวกันเข้าไม่ได้ไปด้วย
var findName = func(ctx context.Context, host string, i int) (string, bool) {
	ip, sure := askOwner(ctx, host)
	if ip != "" {
		return ip, true
	}
	if !sure && i%4 == 3 || i%20 == 19 { // ถามตรงไม่ได้ หรือเผื่อเราเตอร์ตอบแทนด้วยคำตอบเก่า
		for _, d := range dohURLs {
			if x, ok := lookupIP(ctx, d, host); x != "" {
				return x, true
			} else if ok {
				return "", true
			}
		}
	}
	return "", sure
}

func askOwner(ctx context.Context, host string) (string, bool) {
	sure := false
	for _, ns := range []string{"kevin.ns.cloudflare.com:53", "marjory.ns.cloudflare.com:53"} {
		c, stop := context.WithTimeout(ctx, 3*time.Second)
		r := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, ns)
		}}
		l, err := r.LookupIP(c, "ip4", host+".")
		stop()
		if err == nil && len(l) > 0 {
			return l[0].String(), true
		}
		var e *net.DNSError
		if errors.As(err, &e) && e.IsNotFound {
			sure = true
		}
	}
	return "", sure
}

var dohURLs = []string{"https://dns.google/resolve", "https://cloudflare-dns.com/dns-query"}

// lookupIP ถามที่อยู่ของลิงก์ผ่าน https โดยไม่ผ่าน DNS ของเครื่อง คืน (ที่อยู่, ได้คำตอบ)
func lookupIP(ctx context.Context, doh, host string) (string, bool) {
	ctx, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, "GET", doh+"?type=A&name="+host, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("Accept", "application/dns-json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", false
	}
	defer res.Body.Close()
	var r struct {
		Status *int
		Answer []struct {
			Type int    `json:"type"`
			Data string `json:"data"`
		}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&r) != nil {
		return "", false
	}
	for _, x := range r.Answer {
		if x.Type == 1 && net.ParseIP(x.Data) != nil {
			return x.Data, true
		}
	}
	return "", r.Status != nil && (*r.Status == 0 || *r.Status == 3)
}

func (a *App) setPublic(on bool) {
	a.mu.Lock()
	a.cfg.Public = on
	stop := a.pubStop
	if !on {
		a.pubStop = nil
	}
	a.changedLocked()
	a.mu.Unlock()
	if !on && stop != nil {
		stop()
	}
	select {
	case a.pubKick <- struct{}{}:
	default:
	}
}

// ---------- รับข้อมูลสดแบบถามเป็นรอบ เพราะลิงก์สาธารณะส่งแบบต่อเนื่องไม่ได้

type event struct {
	seq  int64
	name string
	data json.RawMessage
}

func (a *App) poll(w http.ResponseWriter, r *http.Request) {
	since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	type item struct {
		E string          `json:"e"`
		D json.RawMessage `json:"d"`
	}
	start := time.Now()
	for {
		a.mu.Lock()
		seq, wake := a.seq, a.wake
		out, only := []item{}, true
		if since <= 0 || since > seq || since < seq && (len(a.log) == 0 || since < a.log[0].seq-1) {
			s, _ := json.Marshal(a.viewLocked())
			t, _ := json.Marshal(a.tickLocked())
			out, only = []item{{"state", s}, {"tick", t}}, false
		} else {
			var st, tk json.RawMessage
			for _, e := range a.log {
				if e.seq <= since {
					continue
				}
				switch e.name {
				case "state":
					st, only = e.data, false
				case "tick":
					tk = e.data
				default:
					out, only = append(out, item{e.name, e.data}), false
				}
			}
			if tk != nil {
				out = append([]item{{"tick", tk}}, out...)
			}
			if st != nil {
				out = append([]item{{"state", st}}, out...)
			}
		}
		a.mu.Unlock()
		age := time.Since(start)
		// เวลาเพลงอย่างเดียวไม่ต้องรีบส่ง เครื่องแขกเดินนาฬิกาเองได้
		if len(out) > 0 && (!only || age > 3500*time.Millisecond) || age > 20*time.Second {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(map[string]any{"seq": seq, "events": out})
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-wake:
		case <-time.After(500 * time.Millisecond):
		}
	}
}
