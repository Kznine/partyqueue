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
	log.Println("ลิงก์สาธารณะ:", why, err)
	a.mu.Lock()
	a.pubErr = why
	a.mu.Unlock()
}

func (a *App) setPub(state, url string) {
	a.mu.Lock()
	a.st.Pub, a.pubURL = state, url
	if state == "on" || state == "" {
		a.pubErr = ""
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
		if a.runTunnel(alt) {
			wait = 5 * time.Second
		} else {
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
		wait = min(wait*2, 2*time.Minute)
	}
}

func (a *App) runTunnel(tcp bool) bool {
	bin, err := a.tunnelBinary()
	if err != nil {
		a.pubFail("ดาวน์โหลดตัวช่วยไม่สำเร็จ ตรวจอินเทอร์เน็ต VPN หรือแอนติไวรัส", err)
		return false
	}
	cfg := filepath.Join(a.dir, "tunnel.yml") // ไฟล์ว่าง กันไปหยิบค่าของโปรแกรมอื่น
	_ = os.WriteFile(cfg, nil, 0o600)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	args := []string{"tunnel", "--no-autoupdate", "--config", cfg}
	if tcp {
		args = append(args, "--protocol", "http2")
	}
	c := exec.CommandContext(ctx, bin, append(args, "--url", fmt.Sprintf("http://127.0.0.1:%d", a.port))...)
	out, err := c.StderrPipe()
	if err != nil {
		return false
	}
	a.mu.Lock()
	if !a.cfg.Public { // เพิ่งปิดสวิตช์ระหว่างดาวน์โหลด
		a.mu.Unlock()
		return false
	}
	a.pubStop = stop
	a.mu.Unlock()
	if err := c.Start(); err != nil {
		a.pubFail("เปิดตัวช่วยไม่ได้ แอนติไวรัสอาจกั้นไว้", err)
		return false
	}
	found, done, last := make(chan string, 1), make(chan struct{}), ""
	go func() {
		sc := bufio.NewScanner(out)
		sc.Buffer(nil, 1<<20)
		url := ""
		for sc.Scan() {
			t := sc.Text()
			if strings.Contains(t, " ERR ") || strings.Contains(t, "failed") {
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
		close(done)
	}()
	good, why := false, "ต่อ Cloudflare ไม่ได้ เครือข่ายหรือ VPN ของคอมอาจกั้นอยู่"
	select {
	case u := <-found:
		why = "ได้ลิงก์แล้วแต่ยังเปิดไม่ได้ เครือข่ายหรือ VPN ของคอมอาจกั้นอยู่"
		if good = a.reachable(ctx, u); good {
			a.setPub("on", u)
		} else {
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
	return good
}

// reachable รอจนลิงก์เปิดได้จริงก่อนขึ้นคิวอาร์
func (a *App) reachable(ctx context.Context, u string) bool {
	if os.Getenv("KQ_TUNNEL") != "" {
		return true
	}
	host := strings.TrimPrefix(u, "https://")
	h := http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			var d net.Dialer
			if x, port, err := net.SplitHostPort(addr); err == nil && x == host {
				if ip := lookupIP(ctx, host); ip != "" {
					addr = net.JoinHostPort(ip, port)
				}
			}
			return d.DialContext(ctx, network, addr)
		},
	}}
	// ชื่อลิงก์เพิ่งเกิด ถ้าถามเครื่องเร็วไป Windows หรือเราเตอร์จะจำว่า "ไม่มี" ไว้หลายนาที จึงถาม Cloudflare ตรงก่อน
	for i := range 15 {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(3 * time.Second):
		}
		if i < 5 && lookupIP(ctx, host) == "" {
			continue
		}
		if res, err := h.Get(u + "/healthz"); err == nil {
			b, _ := io.ReadAll(io.LimitReader(res.Body, 100))
			res.Body.Close()
			if string(b) == a.pubID {
				return true
			}
		}
	}
	return false
}

var dohURL = "https://cloudflare-dns.com/dns-query"

// lookupIP ถามที่อยู่ของลิงก์จาก Cloudflare โดยไม่ผ่าน DNS ของเครื่อง คืนค่าว่างถ้ายังไม่มี
func lookupIP(ctx context.Context, host string) string {
	ctx, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, "GET", dohURL+"?type=A&name="+host, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Accept", "application/dns-json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	var r struct {
		Answer []struct {
			Type int    `json:"type"`
			Data string `json:"data"`
		}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&r) != nil {
		return ""
	}
	for _, x := range r.Answer {
		if x.Type == 1 && net.ParseIP(x.Data) != nil {
			return x.Data
		}
	}
	return ""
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
