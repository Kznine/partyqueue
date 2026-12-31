// คิวเพลงปาร์ตี้ — โปรแกรมไฟล์เดียวที่รันในเครื่องเจ้าของงาน
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/big"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

type Song struct {
	Key     string   `json:"key,omitempty"`
	VID     string   `json:"vid"`
	Title   string   `json:"title"`
	Channel string   `json:"channel"`
	Dur     int      `json:"dur"`
	Views   int64    `json:"views,omitempty"`
	Kara    bool     `json:"kara,omitempty"`
	Ratio   float64  `json:"ratio,omitempty"`
	ChID    string   `json:"chId,omitempty"`
	Cat     string   `json:"cat,omitempty"`
	Genre   []string `json:"genre,omitempty"`
	Why     string   `json:"why,omitempty"`
	At      int64    `json:"at,omitempty"`
	By      string   `json:"by,omitempty"`
	ByID    string   `json:"byId,omitempty"`
	From    float64  `json:"from,omitempty"` // ร้องค้างไว้ เล่นต่อจากวินาทีนี้
	Late    bool     `json:"late,omitempty"` // เคยสลับไปทีหลังเพราะโหลดไม่ขึ้น
	Kar     int      `json:"kar,omitempty"`  // ค้างไว้ตอนใช้คลิปคาราโอเกะตัวที่เท่าไร นับจาก 1
}

type State struct {
	Rev       int64    `json:"rev"`
	Now       *Song    `json:"now"`
	Queue     []Song   `json:"queue"`
	Playing   bool     `json:"playing"`
	Volume    int      `json:"volume"`
	LyricsOn  bool     `json:"lyricsOn"`
	LightOn   bool     `json:"lightOn"`
	Mode      string   `json:"mode"`
	VocalOn   bool     `json:"vocalOn"`
	Face      string   `json:"face"` // หน้าหลักของจอทีวี: ว่าง = หน้าเพลง, clock = นาฬิกา
	Fest      string   `json:"fest"` // ธีมปีใหม่: on, off หรือว่าง = เปิดเองช่วงปีใหม่
	Alts      []string `json:"alts"` // คลิปคาราโอเกะของเพลงที่กำลังเล่น
	Alt       int      `json:"alt"`
	LockMove  bool     `json:"lockMove"`
	LockAdd   bool     `json:"lockAdd"`
	TV        string   `json:"tv"`
	URL       string   `json:"url"`
	Home      string   `json:"home"` // ลิงก์ชื่อเครื่อง ใช้ได้ต่อแม้เราเตอร์เปลี่ยนเลขให้คอม
	HasKey    bool     `json:"hasKey"`
	Searches  int      `json:"searches"`
	LyricsRev int      `json:"lyricsRev"`
	CatsRev   int      `json:"catsRev"`
	AutoOff   bool     `json:"autoOff"`
	AutoBy    string   `json:"autoBy"` // mix, artist, mood, library
	AutoMood  string   `json:"autoMood"`
	Up        *Song    `json:"up"` // เพลงที่จะเล่นต่อเองเมื่อคิวหมด
	Ver       string   `json:"ver"`
	Pub       string   `json:"pub"`              // ลิงก์สาธารณะ: ว่าง, starting, on, error
	VPN       string   `json:"vpn,omitempty"`    // on เน็ตของเครื่องผ่าน VPN, only ไม่มีที่อยู่อื่นให้มือถือเข้า
	PubErr    string   `json:"pubErr,omitempty"` // เหตุผลที่ลิงก์สาธารณะยังไม่ขึ้น
	Door      string   `json:"door,omitempty"`   // ไฟร์วอลล์กั้นมือถือ: block, none, all
	Public    bool     `json:"public"`
	NewVer    string   `json:"newVer"`
	StopAfter bool     `json:"stopAfter"`
	StopAt    int64    `json:"stopAt"`
	Undo      string   `json:"undo"`
	Ratio     float64  `json:"ratio"` // สัดส่วนของคลิปที่กำลังเล่น
	Eve       Eve      `json:"eve"`
	Wheel     *Wheel   `json:"wheel,omitempty"`
	Saver     string   `json:"saver"` // ย่อวิดีโอให้ใช้เน็ตน้อย: on, off หรือว่าง = เปิดเองเมื่อเน็ตช้า
	Host      string   `json:"host"`  // ตัวเล่น: ว่าง = ปกติ, plain = ไม่ใช้บัญชีในเบราว์เซอร์
	Lite      string   `json:"lite"`  // ลดเอฟเฟกต์บนจอทีวี: on, off หรือว่าง = เปิดเองเมื่อเครื่องวาดไม่ทัน
	Slow      bool     `json:"slow"`  // พบว่าเน็ตช้าตั้งแต่เปิดโปรแกรมรอบนี้
	Net       *NetNote `json:"net,omitempty"`
	SpareN    int      `json:"spareN"` // จำนวนเพลงสำรอง รายชื่ออยู่ที่ /api/spare เพราะแขกไม่ต้องใช้
	SpareRev  int      `json:"spareRev"`
}

type Guest struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Blocked bool      `json:"blocked"`
	Added   int       `json:"added"`
	Seen    time.Time `json:"seen"`
}

type Config struct {
	HostToken    string            `json:"hostToken"`
	PIN          string            `json:"pin"`
	APIKey       string            `json:"apiKey"`
	IP           string            `json:"ip"`
	Guests       map[string]*Guest `json:"guests"` // token -> guest
	Plays        map[string]*Play  `json:"plays"`
	Offsets      map[string]float64
	Pairs        map[string][]string
	QuotaDay     string
	QuotaUsed    int
	AutoDay      string
	AutoUsed     int
	Public       bool
	NoAutoUpdate bool
	Sets         []Set
	Mods         []Set // ที่เจ้าของงานแก้หมวดพร้อมใช้ไว้ เก็บเฉพาะส่วนต่าง อัปเดตโปรแกรมแล้วไม่หาย
	ExtSeen      time.Time
	ExtBad       bool // ส่วนขยายเปิดหน้าแอปไม่ขึ้นครั้งล่าสุด มักเพราะโฟลเดอร์ถูกย้ายหรือลบ
	ExtVer       string
	Wheel        WheelCfg
	Spares       []Spare
	SpareNYE     string // ไฟล์ที่ใช้แทนเพลงเที่ยงคืนเมื่อเน็ตหลุด
}

type Play struct {
	Song  Song      `json:"song"`
	Count int       `json:"count"`
	Skips int       `json:"skips,omitempty"`
	Last  time.Time `json:"last"`
}

type App struct {
	mu       sync.Mutex
	st       State
	cfg      Config
	history  []Song
	dir      string
	port     int
	dirty    chan struct{}
	subs     map[chan []byte]bool
	pos      float64
	posAt    time.Time
	pinFails []time.Time
	lastAsk  map[string]time.Time
	yt       *YT
	pubURL   string
	undoQ    []Song
	extPath  string
	panelAt  time.Time // หน้าของโปรแกรมในส่วนขยายโหลดสำเร็จล่าสุด
	helloAt  time.Time
	pubID    string
	pubStop  func()
	pubKick  chan struct{}
	skipping bool // เจ้าของงานกดข้าม ไม่ใช่เล่นจบเอง
	doorKick chan struct{}
	lanIn    bool // มีมือถือในบ้านเข้ามาถึงแล้ว
	pubErr   string
	pubLog   string
	look     tvLook
	slowAt   time.Time
	seq      int64
	log      []event
	wake     chan struct{}
	autoMu   sync.Mutex
	autoGen  int
	autoWait bool
	fails    int
	restart  chan struct{}
	exe      string
	eveBad   map[string]bool // คลิปเที่ยงคืนที่ลองแล้วเล่นไม่ได้
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func newPIN() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func dataDir() string {
	if d := os.Getenv("KQ_DATA"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "PartyQueue")
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// writeJSON เขียนลงไฟล์ชั่วคราวก่อน ไฟล์เดิมจึงไม่เสียถ้าไฟดับกลางทาง
func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return rename(tmp, path)
}

// rename ลองซ้ำสั้น ๆ เพราะบน Windows โปรแกรมกันไวรัสอาจจับไฟล์ที่เพิ่งเขียนไว้ชั่วครู่
func rename(from, to string) (err error) {
	for i := range 12 {
		if err = os.Rename(from, to); err == nil || runtime.GOOS != "windows" || os.IsNotExist(err) {
			return err
		}
		time.Sleep(time.Duration(i+1) * 40 * time.Millisecond)
	}
	return err
}

type saved struct {
	State   State
	History []Song
}

func newApp(dir string) (*App, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	a := &App{dir: dir, dirty: make(chan struct{}, 1), subs: map[chan []byte]bool{}, lastAsk: map[string]time.Time{}, restart: make(chan struct{}, 1), pubKick: make(chan struct{}, 1), doorKick: make(chan struct{}, 1), wake: make(chan struct{}), seq: time.Now().UnixMilli() * 1000, pubID: randHex(8)}
	a.st = State{Volume: 100, LyricsOn: true, LightOn: true, Mode: "dark", VocalOn: true, Playing: true}
	var s saved
	if readJSON(filepath.Join(dir, "state.json"), &s) == nil {
		a.st, a.history = s.State, s.History
	}
	_ = readJSON(filepath.Join(dir, "config.json"), &a.cfg)
	c := &a.cfg
	if c.HostToken == "" {
		c.HostToken = randHex(24)
	}
	if c.PIN == "" {
		c.PIN = newPIN()
	}
	if c.Guests == nil {
		c.Guests = map[string]*Guest{}
	}
	if c.Plays == nil {
		c.Plays = map[string]*Play{}
	}
	if c.Offsets == nil {
		c.Offsets = map[string]float64{}
	}
	if c.Pairs == nil {
		c.Pairs = map[string][]string{}
	}
	if a.st.Queue == nil {
		a.st.Queue = []Song{}
	}
	if a.st.Alts == nil {
		a.st.Alts = []string{}
	}
	a.st.TV, a.st.Pub, a.st.NewVer, a.st.Undo = "", "", "", ""
	a.eveBad = map[string]bool{}
	a.st.Eve.Clock, a.st.Wheel = 0, nil
	a.st.Net, a.st.Slow = nil, false
	if e := &a.st.Eve; e.Try { // ปิดโปรแกรมกลางการซ้อม
		if isEve(a.st.Now) {
			a.st.Now = nil
		}
		e.Try, e.Arm, e.Live, e.At, e.Show = false, false, false, 0, ""
	}
	if a.st.AutoBy == "" {
		a.st.AutoBy = "mix"
	}
	a.yt = newYT(a)
	return a, nil
}

func (a *App) save() {
	a.mu.Lock()
	s := saved{State: a.st, History: append([]Song(nil), a.history...)}
	s.State.Queue = append([]Song{}, a.st.Queue...)
	cb, err := json.Marshal(a.cfg)
	sb, serr := json.Marshal(s) // แปลงก่อนปล่อยล็อก เพราะเพลงที่กำลังเล่นยังถูกแก้ค่าได้
	a.mu.Unlock()
	if err == nil {
		err = serr
	}
	if err == nil {
		err = writeJSON(filepath.Join(a.dir, "config.json"), json.RawMessage(cb))
	}
	if serr == nil {
		if e := writeJSON(filepath.Join(a.dir, "state.json"), json.RawMessage(sb)); err == nil {
			err = e
		}
	}
	if err != nil {
		log.Println("บันทึกข้อมูลไม่สำเร็จ:", err)
	}
}

func (a *App) saver() {
	for range a.dirty {
		time.Sleep(400 * time.Millisecond)
		a.save()
	}
}

// ---------- ส่งข้อมูลสดให้ทุกจอ (SSE)

func (a *App) sendLocked(name string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	a.seq++
	a.log = append(a.log, event{a.seq, name, b})
	if len(a.log) > 120 {
		a.log = append([]event(nil), a.log[len(a.log)-60:]...)
	}
	close(a.wake)
	a.wake = make(chan struct{})
	msg := []byte("event: " + name + "\ndata: " + string(b) + "\n\n")
	for ch := range a.subs {
		select {
		case ch <- msg:
		default: // เครื่องที่รับไม่ทันจะถูกตัด แล้วต่อใหม่เองพร้อมข้อมูลล่าสุด
			delete(a.subs, ch)
			close(ch)
		}
	}
}

func (a *App) viewLocked() State {
	s := a.st
	s.HasKey = a.cfg.APIKey != ""
	s.Ver = version
	s.SpareN = len(a.cfg.Spares)
	if s.Ratio = a.yt.ratio(a.playingVIDLocked()); s.Ratio == 0 {
		s.Ratio = 16.0 / 9
	}
	s.Searches = max(0, searchLimit-a.usedLocked())
	n, vpn := a.netLocked()
	s.VPN = vpn
	s.PubErr = a.pubErr
	s.URL, s.Public = fmt.Sprintf("http://%s:%d", n.IP, a.port), a.cfg.Public
	if h := homeName(); h != "" && vpn != "only" {
		s.Home = fmt.Sprintf("http://%s:%d", h, a.port)
	}
	if s.Pub == "on" {
		s.URL = a.pubURL
	}
	return s
}

func (a *App) changedLocked() {
	a.st.Rev++
	a.sendLocked("state", a.viewLocked())
	select {
	case a.dirty <- struct{}{}:
	default:
	}
}

func (a *App) toastLocked(format string, args ...any) {
	a.sendLocked("toast", map[string]string{"text": fmt.Sprintf(format, args...)})
}

func (a *App) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	ch := make(chan []byte, 64)
	a.mu.Lock()
	first, _ := json.Marshal(a.viewLocked())
	tick, _ := json.Marshal(a.tickLocked())
	a.subs[ch] = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		if a.subs[ch] {
			delete(a.subs, ch)
			close(ch)
		}
		a.mu.Unlock()
	}()
	fmt.Fprintf(w, "retry: 1000\nevent: state\ndata: %s\n\nevent: tick\ndata: %s\n\n", first, tick)
	fl.Flush()
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
		case m, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(m); err != nil {
				return
			}
		}
		fl.Flush()
	}
}

func (a *App) tickLocked() map[string]any {
	p := a.pos
	if a.st.Playing && !a.posAt.IsZero() && time.Since(a.posAt) < 5*time.Second {
		p += time.Since(a.posAt).Seconds()
	}
	key := ""
	if a.st.Now != nil {
		key = a.st.Now.Key
	}
	return map[string]any{"key": key, "pos": p, "live": !a.posAt.IsZero() && time.Since(a.posAt) < 5*time.Second}
}

// ---------- คิว

// posNowLocked คืนเวลาที่เล่นถึง known เป็นเท็จเมื่อไม่มีจอไหนรายงาน
func (a *App) posNowLocked() (p float64, known bool) {
	p = a.pos
	if a.st.Playing && !a.posAt.IsZero() && time.Since(a.posAt) < 5*time.Second {
		p += time.Since(a.posAt).Seconds()
	}
	return p, !a.posAt.IsZero()
}

// nowDoneLocked เก็บเพลงที่เพิ่งร้องลงประวัติ
func (a *App) nowDoneLocked() {
	n := a.st.Now
	if n == nil {
		return
	}
	n.From, n.Kar, n.Late = 0, 0, false
	if isEve(n) {
		if !a.st.Eve.Try {
			n.At = time.Now().UnixMilli()
			a.history = append(a.history, *n)
		}
		return
	}
	n.At = time.Now().UnixMilli()
	a.history = append(a.history, *n)
	if len(a.history) > 200 {
		a.history = a.history[len(a.history)-200:]
	}
	p := a.cfg.Plays[n.VID]
	if p == nil {
		c := *n
		c.Key, c.By, c.ByID = "", "", ""
		p = &Play{Song: c}
		a.cfg.Plays[n.VID] = p
	}
	if at, ok := a.posNowLocked(); ok && a.skipping && n.Dur > 60 && at < float64(n.Dur)*.35 { // กดข้ามตั้งแต่ต้น ไม่นับว่าชอบ
		p.Skips++
	} else {
		p.Count++
		p.Last = time.Now()
	}
}

func (a *App) nextLocked() {
	if e := &a.st.Eve; e.Arm { // นับถอยหลังอยู่ เพลงเที่ยงคืนโหลดรอแล้ว
		return
	} else if isEve(a.st.Now) {
		a.nowDoneLocked()
		a.st.Now = nil
		e.Live, e.Try, e.At, e.Show = false, false, 0, ""
	}
	a.nowDoneLocked()
	a.st.Now = nil
	if len(a.st.Queue) > 0 {
		n := a.st.Queue[0]
		a.st.Queue = append([]Song{}, a.st.Queue[1:]...)
		a.startLocked(n)
	} else if !a.st.AutoOff {
		if a.st.Up != nil {
			n := *a.st.Up
			a.st.Up = nil
			a.startLocked(n)
		} else {
			a.autoWait = true
			a.autoDirtyLocked()
		}
	}
}

func (a *App) startLocked(n Song) {
	a.st.Now, a.st.Playing, a.st.VocalOn, a.st.Net = &n, true, true, nil
	a.st.Alts, a.st.Alt = append([]string{}, a.cfg.Pairs[n.VID]...), 0
	if n.Kar > 0 && n.Kar <= len(a.st.Alts) {
		a.st.VocalOn, a.st.Alt = false, n.Kar-1
	}
	a.pos, a.posAt = n.From, time.Time{}
	go a.yt.prepareLyrics(n)
	go a.yt.ensureRatio(n.VID)
	a.autoDirtyLocked()
}

func (a *App) indexLocked(key string) int {
	for i := range a.st.Queue {
		if a.st.Queue[i].Key == key {
			return i
		}
	}
	return -1
}

// ---------- ตัวตนและสิทธิ์

func remoteLoopback(r *http.Request) bool {
	if r.Header.Get("Cf-Ray") != "" || r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("X-Forwarded-For") != "" {
		return false // มาทางลิงก์สาธารณะ ไม่ใช่คนหน้าเครื่อง
	}
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	return err == nil && ip != nil && ip.IsLoopback()
}

func localName(r *http.Request) bool {
	h := r.Host
	if x, _, err := net.SplitHostPort(h); err == nil {
		h = x
	}
	return h == "localhost" || h == "127.0.0.1"
}

func (a *App) isHost(r *http.Request) bool {
	if fromExt(r) || ownPage(r) {
		return true
	}
	c, err := r.Cookie("kq_host")
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(a.cfg.HostToken)) == 1
}

func (a *App) guest(r *http.Request) *Guest {
	c, err := r.Cookie("kq_guest")
	if err != nil {
		return nil
	}
	return a.cfg.Guests[c.Value]
}

func setCookie(w http.ResponseWriter, name, val string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: val, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 86400 * 90})
}

type apiErr struct {
	code int
	msg  string
}

func (e apiErr) Error() string { return e.msg }
func fail(code int, msg string) error {
	return apiErr{code, msg}
}

type ctx struct {
	r     *http.Request
	w     http.ResponseWriter
	host  bool
	guest *Guest
	name  string
	id    string
}

func (c *ctx) body(v any) error {
	d := json.NewDecoder(http.MaxBytesReader(c.w, c.r.Body, 200_000))
	if err := d.Decode(v); err != nil {
		return fail(400, "ข้อมูลไม่ถูกต้อง")
	}
	return nil
}

const (
	anyone = iota
	member
	hostOnly
)

func (a *App) api(level int, method string, fn func(*ctx) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		write := func(code int, v any) {
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(v)
		}
		if r.Method != method {
			write(405, map[string]string{"error": "method"})
			return
		}
		if method == "POST" { // กันเว็บอื่นแอบสั่ง
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host && o != "https://"+r.Host && !fromExt(r) {
				write(403, map[string]string{"error": "origin"})
				return
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				write(415, map[string]string{"error": "content type"})
				return
			}
		}
		c := &ctx{r: r, w: w}
		a.mu.Lock()
		c.host = a.isHost(r)
		a.lanLocked(r)
		if g := a.guest(r); g != nil {
			g.Seen = time.Now()
			cp := *g
			c.guest, c.name, c.id = &cp, cp.Name, cp.ID
		}
		a.mu.Unlock()
		if c.guest == nil && c.host {
			c.name, c.id = "เจ้าของงาน", "host"
		}
		if level == hostOnly && !c.host {
			write(403, map[string]string{"error": "ต้องเป็นเจ้าของงาน"})
			return
		}
		if level == member && c.id == "" {
			write(401, map[string]string{"error": "ใส่ชื่อเล่นก่อนครับ"})
			return
		}
		if level == member && !c.host && c.guest.Blocked {
			write(403, map[string]string{"error": "เจ้าของงานปิดสิทธิ์เครื่องนี้ไว้"})
			return
		}
		v, err := fn(c)
		if err != nil {
			var e apiErr
			if errors.As(err, &e) {
				write(e.code, map[string]string{"error": e.msg})
			} else {
				log.Println(r.URL.Path, err)
				write(500, map[string]string{"error": "เครื่องหลักมีปัญหา ลองอีกครั้ง"})
			}
			return
		}
		if v == nil {
			v = map[string]bool{"ok": true}
		}
		write(200, v)
	}
}

func cleanText(s string, n int) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}
		return r
	}, s)), " ")
	rs := []rune(s)
	if len(rs) > n {
		rs = rs[:n]
	}
	return string(rs)
}

func (a *App) routes() http.Handler {
	m := http.NewServeMux()
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	m.Handle("GET /assets/", http.FileServerFS(sub))
	page := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if remoteLoopback(r) && localName(r) {
				a.mu.Lock()
				tok := a.cfg.HostToken
				a.mu.Unlock()
				setCookie(w, "kq_host", tok)
			}
			b, err := fs.ReadFile(sub, name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			if name == "control.html" && r.URL.Query().Get("panel") == "1" && remoteLoopback(r) && localName(r) {
				w.Header().Del("X-Frame-Options") // ให้เฉพาะส่วนขยายของเราฝังได้
				who := "frame-ancestors " + extOrigin
				if r.URL.Query().Get("dock") == "1" { // หน้าต่างเดียว: ส่วนขยายวางแถบนี้ไว้ในหน้า YouTube
					who += " https://www.youtube.com"
				}
				w.Header().Set("Content-Security-Policy", who)
				a.mu.Lock()
				a.panelAt = time.Now()
				if a.cfg.ExtBad {
					a.cfg.ExtBad = false
					a.changedLocked()
				}
				a.cfg.ExtSeen = time.Now()
				a.mu.Unlock()
			}
			if name == "tv.html" && (r.URL.Query().Get("mini") == "1" || r.URL.Query().Get("watch") == "1") && remoteLoopback(r) && localName(r) { // ตัวเล่นในหน้าต่างแอป
				w.Header().Del("X-Frame-Options")
				w.Header().Set("Content-Security-Policy", "frame-ancestors 'self' "+extOrigin+" https://www.youtube.com")
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin") // YouTube ต้องรู้ว่าเว็บไหนฝังคลิป
			_, _ = w.Write(b)
		}
	}
	icons(m, sub)
	m.HandleFunc("GET /{$}", page("phone.html"))
	m.HandleFunc("GET /tv", page("tv.html"))
	m.HandleFunc("GET /control", page("control.html"))
	m.HandleFunc("GET /send", page("send.html"))
	m.HandleFunc("POST /api/update", a.update)
	m.HandleFunc("GET /events", a.events)
	m.HandleFunc("GET /api/poll", a.poll)
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == extOrigin { // ช่วงที่ส่วนขยายกำลังโหลดตัวเองใหม่ Chrome ยังไม่คืนสิทธิ์ให้
			w.Header().Set("Access-Control-Allow-Origin", extOrigin)
		}
		_, _ = io.WriteString(w, a.pubID)
	})
	m.HandleFunc("GET /cover/{vid}", a.yt.cover)

	m.HandleFunc("/api/me", a.api(anyone, "GET", func(c *ctx) (any, error) {
		return map[string]any{"id": c.id, "name": c.name, "host": c.host, "joined": c.guest != nil}, nil
	}))
	m.HandleFunc("/api/join", a.api(anyone, "POST", func(c *ctx) (any, error) {
		var in struct{ Name string }
		if err := c.body(&in); err != nil {
			return nil, err
		}
		name := cleanText(in.Name, 20)
		if name == "" {
			return nil, fail(400, "ใส่ชื่อเล่นก่อนครับ")
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if g := a.guest(c.r); g != nil {
			g.Name = name
			for i := range a.st.Queue {
				if a.st.Queue[i].ByID == g.ID {
					a.st.Queue[i].By = name
				}
			}
			a.changedLocked()
			return map[string]any{"id": g.ID, "name": name}, nil
		}
		if len(a.cfg.Guests) > 500 {
			for t, g := range a.cfg.Guests {
				if time.Since(g.Seen) > 24*time.Hour {
					delete(a.cfg.Guests, t)
				}
			}
			if len(a.cfg.Guests) > 500 {
				return nil, fail(429, "คนในห้องเต็มแล้ว")
			}
		}
		tok, g := randHex(24), &Guest{ID: randHex(4), Name: name, Seen: time.Now()}
		a.cfg.Guests[tok] = g
		setCookie(c.w, "kq_guest", tok)
		a.toastLocked("%s เข้าห้องแล้ว", name)
		a.changedLocked()
		return map[string]any{"id": g.ID, "name": name}, nil
	}))
	m.HandleFunc("/api/pin", a.api(anyone, "POST", func(c *ctx) (any, error) {
		var in struct{ PIN string }
		if err := c.body(&in); err != nil {
			return nil, err
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		keep := a.pinFails[:0]
		for _, t := range a.pinFails {
			if time.Since(t) < 5*time.Minute {
				keep = append(keep, t)
			}
		}
		a.pinFails = keep
		if len(keep) >= 8 {
			return nil, fail(429, "ใส่ผิดหลายครั้ง รอ 5 นาทีแล้วลองใหม่")
		}
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.PIN)), []byte(a.cfg.PIN)) != 1 {
			a.pinFails = append(a.pinFails, time.Now())
			return nil, fail(403, "รหัสไม่ถูกต้อง")
		}
		setCookie(c.w, "kq_host", a.cfg.HostToken)
		return nil, nil
	}))

	// ค้นหาและเพิ่มเพลง
	m.HandleFunc("/api/search", a.api(member, "GET", func(c *ctx) (any, error) {
		q := cleanText(c.r.URL.Query().Get("q"), 120)
		if q == "" {
			return nil, fail(400, "พิมพ์ชื่อเพลงก่อนครับ")
		}
		if id := videoID(q); id != "" {
			s, err := a.yt.video(id)
			if err != nil {
				return nil, err
			}
			return map[string]any{"songs": []Song{s}, "link": true}, nil
		}
		if n, _ := strconv.Atoi(c.r.URL.Query().Get("page")); n > 1 {
			return a.yt.morePage(q, n, c.host)
		}
		p, err := a.yt.firstPage(q, c.id)
		if err != nil { // โควตาหมดหรือเน็ตหลุด ยังเลือกเพลงที่มีในเครื่องได้
			if f := a.yt.find(q, nil, 100); len(f.Songs) > 0 {
				return map[string]any{"songs": f.Songs, "mix": []Song{}, "local": err.Error()}, nil
			}
			return nil, err
		}
		return p, nil
	}))
	m.HandleFunc("/api/artist", a.api(member, "GET", func(c *ctx) (any, error) {
		l, err := a.yt.artistSongs(c.r.URL.Query().Get("ch"))
		return map[string]any{"songs": l}, err
	}))
	m.HandleFunc("/api/suggest", a.api(member, "GET", func(c *ctx) (any, error) {
		q, own, n := c.r.URL.Query(), []Song{}, 60
		if c.host && q.Get("own") != "" {
			a.mu.Lock()
			own = a.ownSongsLocked()
			a.mu.Unlock()
			n = 200
		}
		return a.yt.find(cleanText(q.Get("q"), 120), own, n), nil
	}))
	m.HandleFunc("/api/ready", a.api(member, "GET", func(c *ctx) (any, error) { return map[string]any{"cats": a.yt.readyList()}, nil }))
	m.HandleFunc("/api/home", a.api(member, "GET", func(c *ctx) (any, error) { return a.yt.home(c.id), nil }))
	m.HandleFunc("/api/add", a.api(member, "POST", func(c *ctx) (any, error) {
		var in struct {
			VID  string
			Next bool
		}
		if err := c.body(&in); err != nil {
			return nil, err
		}
		if !vidRe.MatchString(in.VID) {
			return nil, fail(400, "ลิงก์นี้ไม่ใช่คลิป YouTube")
		}
		s, err := a.yt.video(in.VID)
		if err != nil {
			return nil, err
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.st.LockAdd && !c.host {
			return nil, fail(403, "เจ้าของงานปิดรับเพลงอยู่")
		}
		if len(a.st.Queue) >= 200 {
			return nil, fail(409, "คิวเต็มแล้ว")
		}
		for _, q := range a.st.Queue {
			if q.VID == s.VID {
				return nil, fail(409, "เพลงนี้อยู่ในคิวแล้ว "+q.By+" เป็นคนเพิ่ม")
			}
		}
		s.Key, s.By, s.ByID = randHex(6), c.name, c.id
		if c.guest != nil {
			if g := a.guest(c.r); g != nil {
				g.Added++
			}
		}
		if a.st.Now == nil && len(a.st.Queue) == 0 {
			a.startLocked(s)
		} else if in.Next && c.host {
			a.st.Queue = append([]Song{s}, a.st.Queue...)
		} else {
			a.st.Queue = append(a.st.Queue, s)
		}
		if a.st.Now == nil {
			a.nextLocked()
		}
		a.toastLocked("%s เพิ่ม %s", c.name, s.Title)
		go a.yt.prepareLyrics(s) // หาเนื้อไว้ก่อนถึงคิว
		a.changedLocked()
		return map[string]any{"key": s.Key}, nil
	}))
	m.HandleFunc("/api/remove", a.api(member, "POST", func(c *ctx) (any, error) {
		var in struct{ Key string }
		if err := c.body(&in); err != nil {
			return nil, err
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		i := a.indexLocked(in.Key)
		if i < 0 {
			return nil, nil
		}
		if !c.host && a.st.Queue[i].ByID != c.id {
			return nil, fail(403, "เอาออกได้เฉพาะเพลงที่คุณเพิ่ม")
		}
		a.undoLocked("เอาเพลงออก")
		a.st.Queue = append(append([]Song{}, a.st.Queue[:i]...), a.st.Queue[i+1:]...)
		if len(a.st.Queue) == 0 && a.st.Up == nil && a.st.Now != nil {
			a.autoDirtyLocked()
		}
		a.changedLocked()
		return nil, nil
	}))
	m.HandleFunc("/api/move", a.api(member, "POST", func(c *ctx) (any, error) {
		var in struct{ Key, Before string } // Before ว่าง = ไปท้ายคิว
		if err := c.body(&in); err != nil {
			return nil, err
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.st.LockMove && !c.host {
			return nil, fail(403, "เจ้าของงานล็อกคิวอยู่")
		}
		i := a.indexLocked(in.Key)
		if i < 0 || in.Key == in.Before {
			return nil, nil
		}
		s := a.st.Queue[i]
		rest := append(append([]Song{}, a.st.Queue[:i]...), a.st.Queue[i+1:]...)
		j := len(rest)
		for k := range rest {
			if in.Before != "" && rest[k].Key == in.Before {
				j = k
			}
		}
		out := append([]Song{}, rest[:j]...)
		out = append(append(out, s), rest[j:]...)
		a.st.Queue = out
		if i != j {
			a.toastLocked("%s ย้าย %s ไปคิวที่ %d", c.name, s.Title, j+1)
		}
		a.changedLocked()
		return nil, nil
	}))

	// ควบคุมทั้งหมด (เจ้าของงาน)
	m.HandleFunc("/api/ctl", a.api(hostOnly, "POST", a.control))
	m.HandleFunc("/api/wheel", a.api(hostOnly, "GET", a.wheelGet))
	m.HandleFunc("/api/wheel/set", a.api(hostOnly, "POST", a.wheelSet))
	m.HandleFunc("/api/sets", a.api(hostOnly, "GET", a.setsGet))
	m.HandleFunc("/api/sets/do", a.api(hostOnly, "POST", a.setsDo))
	m.HandleFunc("/api/ext/open", a.api(hostOnly, "POST", a.openExt))
	m.HandleFunc("/api/ext/hello", a.api(hostOnly, "POST", a.extHello))
	m.HandleFunc("/api/open", a.api(hostOnly, "POST", a.openWindow))
	m.HandleFunc("GET /api/spare", a.api(hostOnly, "GET", a.spareGet))
	m.HandleFunc("POST /api/spare/add", a.spareAdd)
	m.HandleFunc("POST /api/spare/set", a.api(hostOnly, "POST", a.spareSet))
	m.HandleFunc("GET /spare/{id}", a.spareFile)
	m.HandleFunc("GET /api/net", a.api(hostOnly, "GET", a.netTest))
	m.HandleFunc("GET /api/tv/look", a.api(hostOnly, "GET", a.tvSee))
	m.HandleFunc("/api/tv", a.api(hostOnly, "POST", a.tvReport))
	m.HandleFunc("/api/lyrics", a.api(anyone, "GET", func(c *ctx) (any, error) { return a.yt.lyricsView(), nil }))
	m.HandleFunc("GET /api/lyrics/prep", a.api(hostOnly, "GET", a.yt.prepLyrics))
	m.HandleFunc("POST /api/lyrics/prep", a.api(hostOnly, "POST", a.yt.prepLyrics))
	m.HandleFunc("/api/lyrics/tap", a.api(member, "POST", a.yt.tapLyrics))
	m.HandleFunc("/api/lyrics/set", a.api(hostOnly, "POST", a.yt.setLyrics))
	m.HandleFunc("/api/settings", a.api(hostOnly, "GET", func(c *ctx) (any, error) {
		a.mu.Lock()
		gs := []Guest{}
		for _, g := range a.cfg.Guests {
			if time.Since(g.Seen) < 24*time.Hour || g.Blocked {
				gs = append(gs, *g)
			}
		}
		out := map[string]any{"pin": a.cfg.PIN, "hasKey": a.cfg.APIKey != "", "used": a.usedLocked(), "limit": searchLimit, "ip": a.ipLocked(), "nets": append([]Net{}, netCache.nets...), "port": a.port, "ver": version, "dock": a.dockLocked(), "ext": time.Since(a.cfg.ExtSeen) < 30*24*time.Hour, "extPath": a.extPath, "autoUpdate": !a.cfg.NoAutoUpdate, "moods": moods, "local": remoteLoopback(c.r) && localName(c.r)}
		a.mu.Unlock()
		sort.Slice(gs, func(i, j int) bool { return gs[i].Seen.After(gs[j].Seen) })
		out["guests"], out["library"] = gs, a.yt.sources()
		return out, nil
	}))
	m.HandleFunc("/api/door/fix", a.api(hostOnly, "POST", a.fixDoor))
	m.HandleFunc("/api/settings/set", a.api(hostOnly, "POST", a.setSettings))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		m.ServeHTTP(w, r)
	})
}

func (a *App) control(c *ctx) (any, error) {
	var in struct {
		Do    string
		On    bool
		Value float64
		Key   string
		Text  string
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	if in.Do == "autoSkip" {
		a.refreshAuto(true)
		return nil, nil
	}
	if in.Do == "vocal" && !in.On || in.Do == "vocalnext" {
		if err := a.yt.findKaraoke(in.Do == "vocalnext"); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if strings.HasPrefix(in.Do, "eve") {
		return nil, a.eveControl(in.Do, in.Text, in.On)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.Eve.Arm && (in.Do == "next" || in.Do == "now" || in.Do == "seek" || in.Do == "restart" || in.Do == "play" || in.Do == "toggle") {
		return nil, fail(409, "กำลังนับถอยหลัง เพลงจะเริ่มเองตอนครบเวลา")
	}
	if a.toolLocked(in.Do, in.On, in.Value) {
		a.changedLocked()
		return nil, nil
	}
	switch in.Do {
	case "play":
		a.st.Playing = in.On
		if in.On && a.st.Now == nil {
			a.nextLocked()
		}
	case "next":
		a.skipping = true
		a.nextLocked()
		a.skipping = false
	case "restart":
		a.pos, a.posAt = 0, time.Now()
		a.sendLocked("seek", map[string]float64{"pos": 0})
	case "seek":
		if in.Value < 0 || in.Value > 86400 {
			return nil, fail(400, "ตำแหน่งไม่ถูกต้อง")
		}
		a.pos, a.posAt = in.Value, time.Now()
		a.sendLocked("seek", map[string]float64{"pos": in.Value})
		a.sendLocked("tick", a.tickLocked())
		return nil, nil
	case "now": // เล่นเพลงนี้เลย
		i := a.indexLocked(in.Key)
		if i < 0 {
			return nil, fail(404, "ไม่พบเพลงในคิว")
		}
		s := a.st.Queue[i]
		a.st.Queue = append([]Song{s}, append(append([]Song{}, a.st.Queue[:i]...), a.st.Queue[i+1:]...)...)
		a.nextLocked()
	case "volume":
		a.st.Volume = int(max(0, min(100, in.Value)))
	case "lyrics":
		a.st.LyricsOn = in.On
	case "light":
		a.st.LightOn = in.On
	case "face":
		if in.Text != "" && in.Text != "clock" {
			return nil, fail(400, "ไม่มีหน้านี้")
		}
		a.st.Face = in.Text
	case "saver":
		a.st.Saver = map[bool]string{true: "on", false: "off"}[in.On]
	case "host":
		a.st.Host = map[bool]string{true: "plain"}[in.On]
	case "lite":
		a.st.Lite = map[bool]string{true: "on", false: "off"}[in.On]
	case "spare": // เล่นเพลงสำรองเลย หรือกลับไปเพลงในคิว จอทีวีเป็นคนทำ
		if !in.On {
			a.st.Net = nil
		} else if a.st.Now == nil || isEve(a.st.Now) {
			return nil, fail(409, "ต้องมีเพลงในคิวเล่นอยู่ก่อน")
		} else if len(a.cfg.Spares) == 0 {
			return nil, fail(409, "ยังไม่มีเพลงสำรอง เพิ่มไฟล์เสียงก่อน")
		} else if a.st.Net == nil || a.st.Net.Kind != "spare" {
			a.st.Net = &NetNote{Kind: "ask"}
		}
	case "fest":
		a.st.Fest = map[bool]string{true: "on", false: "off"}[in.On]
	case "vocal":
		a.st.VocalOn = true
	case "mode":
		if in.Text == "light" || in.Text == "dark" {
			a.st.Mode = in.Text
		}
	case "lockMove":
		a.st.LockMove = in.On
	case "lockAdd":
		a.st.LockAdd = in.On
	case "clear":
		a.undoLocked("ล้างคิว")
		a.st.Queue = []Song{}
		if a.st.Now != nil {
			a.autoDirtyLocked()
		}
	case "offset":
		if n := a.st.Now; n != nil {
			a.cfg.Offsets[a.playingVIDLocked()] = max(-600, min(600, in.Value))
			a.st.LyricsRev++
		}
	case "auto":
		a.st.AutoOff = !in.On
		if in.On {
			a.autoDirtyLocked()
		} else {
			a.st.Up = nil
			a.autoGen++
		}
	case "autoBy":
		if in.Text != "mix" && in.Text != "artist" && in.Text != "mood" && in.Text != "library" {
			return nil, fail(400, "ไม่รู้จักรูปแบบนี้")
		}
		if in.Key != "" && moodByID(in.Key) == nil {
			return nil, fail(400, "ไม่รู้จักแนวนี้")
		}
		a.st.AutoBy, a.st.AutoMood, a.st.AutoOff = in.Text, in.Key, false
		a.autoDirtyLocked()
	case "autoStart":
		a.st.AutoOff = false
		if a.st.Now == nil {
			a.nextLocked()
		}
	case "say":
		if t := cleanText(in.Text, 120); t != "" {
			a.sendLocked("say", map[string]string{"text": t})
		}
	default:
		return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	a.changedLocked()
	return nil, nil
}

func (a *App) playingVIDLocked() string {
	if a.st.Now == nil {
		return ""
	}
	if !a.st.VocalOn && a.st.Alt < len(a.st.Alts) {
		return a.st.Alts[a.st.Alt]
	}
	return a.st.Now.VID
}

// tvReport รับรายงานจากจอทีวี ซึ่งเป็นเครื่องเดียวที่มีเสียง
// tvLook สภาพจอทีวีล่าสุด ให้ช่องดูจอในหน้าควบคุมถาม
type tvLook struct {
	w, h, ps int
	q        string
	ahead    float64
	fps      int
	hits     int
	lite     bool
	hid      bool
	at       time.Time
}

func (a *App) tvSee(*ctx) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	seen := int64(-1)
	if l := a.look; !l.at.IsZero() && a.st.TV != "" {
		seen = time.Since(l.at).Milliseconds()
	}
	return map[string]any{"w": a.look.w, "h": a.look.h, "ps": a.look.ps, "hid": a.look.hid, "seen": seen, "q": a.look.q, "ahead": a.look.ahead, "fps": a.look.fps, "hits": a.look.hits, "lite": a.look.lite}, nil
}

func (a *App) tvReport(c *ctx) (any, error) {
	var in struct {
		Do, TV, Key string
		Kind, Song  string
		Pos         float64
		Dur         int
		Code        int
		Playing     bool
		W, H, PS    int
		FPS, Hits   int
		Q           string
		Ahead       float64
		Lite        bool
		Hid         bool
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.Do == "look" {
		if in.TV == a.st.TV {
			a.look = tvLook{min(max(in.W, 0), 10000), min(max(in.H, 0), 10000), in.PS, cleanText(in.Q, 20), in.Ahead, in.FPS, in.Hits, in.Lite, in.Hid, time.Now()}
		}
		return nil, nil
	}
	if in.Do == "start" {
		a.st.Net = nil
		a.st.TV = cleanText(in.TV, 40)
		a.changedLocked()
		return nil, nil
	}
	if in.TV != a.st.TV || a.st.Now == nil || in.Key != a.st.Now.Key {
		return nil, nil // รายงานจากจอเก่า หรือเพลงที่ข้ามไปแล้ว
	}
	switch in.Do {
	case "net":
		a.netNoteLocked(in.Kind, in.Song)
		a.changedLocked()
	case "late":
		if !isEve(a.st.Now) {
			a.lateLocked()
			a.changedLocked()
		}
	case "tick":
		a.pos, a.posAt = max(0, in.Pos), time.Now()
		if in.Pos > 5 {
			a.fails = 0
		}
		if in.Dur > 0 && a.st.VocalOn && a.st.Now.Dur != in.Dur {
			unknown := a.st.Now.Dur == 0
			a.st.Now.Dur = in.Dur
			a.changedLocked()
			if unknown { // เพิ่มด้วยลิงก์จึงเพิ่งรู้ความยาว ลองหาเนื้อร้องอีกครั้ง
				go a.yt.retryLyrics(*a.st.Now)
			}
		}
		a.sendLocked("tick", a.tickLocked())
	case "playing": // กดหยุดหรือเล่นที่ตัวคลิปโดยตรง
		if a.st.Playing != in.Playing {
			a.st.Playing = in.Playing
			a.changedLocked()
		}
	case "ended":
		if !isEve(a.st.Now) && a.stopDueLocked() {
			n := *a.st.Now
			n.At = time.Now().UnixMilli()
			a.history, a.st.Now = append(a.history, n), nil
			a.toastLocked("จบงานตามที่ตั้งไว้ กดเล่นเมื่ออยากต่อ")
		} else {
			a.nextLocked()
		}
		a.changedLocked()
	case "error":
		if isEve(a.st.Now) {
			a.eveBrokeLocked(in.Code)
			return nil, nil
		}
		if !a.st.VocalOn && len(a.st.Alts) > 0 {
			i := a.st.Alt
			a.st.Alts = append(append([]string{}, a.st.Alts[:i]...), a.st.Alts[i+1:]...)
			a.cfg.Pairs[a.st.Now.VID] = a.st.Alts
			a.st.Alt, a.st.VocalOn = 0, true
			a.toastLocked("คลิปคาราโอเกะนี้เล่นไม่ได้ กลับไปใช้ต้นฉบับ")
		} else {
			a.toastLocked("ข้าม %s เพราะเจ้าของคลิปไม่ให้เล่นนอก YouTube", a.st.Now.Title)
			a.yt.markBad(a.st.Now.VID)
			if a.fails++; a.fails >= 6 && len(a.st.Queue) == 0 { // เน็ตหลุดหรือ YouTube ล่ม อย่าไล่ข้ามไม่รู้จบ
				a.st.AutoOff, a.st.Up = true, nil
				a.toastLocked("เล่นไม่ได้หลายเพลงติดกัน จึงหยุดเล่นอัตโนมัติไว้ก่อน")
			}
			a.nextLocked()
		}
		a.changedLocked()
	}
	return nil, nil
}

// openWindow เปิดหน้าของโปรแกรมเป็นหน้าต่างแอปบนเครื่องหลัก
func (a *App) openWindow(c *ctx) (any, error) {
	var in struct{ Page string }
	if err := c.body(&in); err != nil {
		return nil, err
	}
	if !remoteLoopback(c.r) || !localName(c.r) || in.Page != "tv" && in.Page != "control" && in.Page != "panel" {
		return nil, fail(403, "เปิดได้จากเครื่องหลักเท่านั้น")
	}
	a.mu.Lock()
	one := in.Page == "control" && a.dockLocked()
	a.mu.Unlock()
	if one {
		a.openDock(22*time.Second, 10*time.Second)
	} else {
		if in.Page == "panel" { // หน้าควบคุมแบบเดิม แยกหน้าต่าง
			in.Page = "control"
		}
		openBrowser(fmt.Sprintf("http://localhost:%d/%s", a.port, in.Page))
	}
	return nil, nil
}

func (a *App) setSettings(c *ctx) (any, error) {
	var in struct {
		Do, Value, ID string
		On            bool
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	switch in.Do {
	case "key":
		k := strings.TrimSpace(in.Value)
		if k != "" {
			if err := a.yt.testKey(k); err != nil {
				return nil, err
			}
		}
		a.mu.Lock()
		a.cfg.APIKey = k
		a.changedLocked()
		a.mu.Unlock()
		go a.yt.popular()
		return nil, nil
	case "library":
		n, err := a.yt.importSource(cleanText(in.Value, 300))
		return map[string]int{"count": n}, err
	case "public":
		a.setPublic(in.On)
		return nil, nil
	case "checkUpdate":
		v, _ := a.checkUpdate(12 * time.Second)
		return map[string]string{"version": v}, nil
	case "update":
		ok, err := a.selfUpdate(12 * time.Second)
		if err != nil {
			return nil, fail(502, "อัปเดตไม่สำเร็จ: "+err.Error())
		}
		if !ok {
			return nil, fail(409, "ใช้รุ่นล่าสุดอยู่แล้ว")
		}
		time.AfterFunc(600*time.Millisecond, func() { a.restart <- struct{}{} })
		return nil, nil
	case "queueList":
		id, err := playlistID(in.Value)
		if err != nil {
			return nil, err
		}
		if _, err := a.yt.importSource("https://www.youtube.com/playlist?list=" + url.QueryEscape(id)); err != nil {
			return nil, err
		}
		return a.queueSource(id, c)
	case "libraryQueue":
		return a.queueSource(in.Value, c)
	case "libraryRemove":
		a.yt.removeSource(in.Value)
		return nil, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch in.Do {
	case "pin":
		p := strings.TrimSpace(in.Value)
		if len(p) < 6 || len(p) > 12 || strings.Trim(p, "0123456789") != "" {
			return nil, fail(400, "รหัสต้องเป็นตัวเลข 6 ถึง 12 หลัก")
		}
		a.cfg.PIN, a.cfg.HostToken = p, randHex(24) // เครื่องอื่นที่เคยเข้าไว้ต้องใส่รหัสใหม่
		setCookie(c.w, "kq_host", a.cfg.HostToken)
	case "autoUpdate":
		a.cfg.NoAutoUpdate = !in.On
	case "ip":
		for _, n := range netCache.nets {
			if n.IP == in.Value {
				a.cfg.IP = n.IP
			}
		}
	case "block":
		for _, g := range a.cfg.Guests {
			if g.ID == in.ID {
				g.Blocked = in.On
			}
		}
	default:
		return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	a.changedLocked()
	return nil, nil
}

// queueSource ใส่ทั้งเพลย์ลิสต์ลงคิว ข้ามเพลงที่มีอยู่แล้ว
func (a *App) queueSource(id string, c *ctx) (any, error) {
	l := a.yt.sourceSongs(id)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.undoLocked("ใส่เพลย์ลิสต์")
	n := a.enqueueLocked(l, c)
	a.changedLocked()
	return map[string]int{"count": n}, nil
}

// ---------- เครือข่าย

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// หน้าต่างแบบแอป ไม่มีแท็บและแถบที่อยู่ ใช้โปรไฟล์เดิม จึงยังล็อกอิน YouTube อยู่
		for _, p := range []string{`Google\Chrome\Application\chrome.exe`, `Microsoft\Edge\Application\msedge.exe`} {
			for _, d := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
				if full := filepath.Join(d, p); d != "" && c == nil {
					if _, err := os.Stat(full); err == nil {
						c = exec.Command(full, "--app="+url)
					}
				}
			}
		}
		if c == nil {
			c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		}
	case "darwin":
		c = exec.Command("open", url)
	default:
		if p := os.Getenv("KQ_OPENED"); p != "" { // ชุดทดสอบดูว่าเปิดหน้าไหน
			if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				_, _ = fmt.Fprintln(f, url)
				_ = f.Close()
			}
		}
		return
	}
	_ = c.Start()
}

// alreadyRunning กันเปิดซ้อนสองตัว ซึ่งจะทำให้คิวสองชุดเขียนทับกัน
func alreadyRunning() bool {
	c := http.Client{Timeout: 1500 * time.Millisecond}
	res, err := c.Get("http://127.0.0.1:8080/control")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	return strings.Contains(string(b), "คิวเพลงปาร์ตี้")
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--allow-wifi" { // เปิดด้วยสิทธิ์ผู้ดูแลหลังเจ้าของงานกดอนุญาต ทำเรื่องเดียวแล้วจบ
		if p, err := strconv.Atoi(os.Args[2]); err != nil || p < 1024 || p > 65535 || allowWiFi(p) != nil {
			os.Exit(1)
		}
		return
	}
	// ต้องตอบก่อนยุ่งกับหน้าต่างดำ ไม่งั้นคำตอบไม่ถึงตัวติดตั้ง เมื่ออัปเดตซ้ำในรอบเดียวกัน
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("PartyQueue " + version)
		return
	}
	setupConsole()
	go cleanOld()
	// Windows บางเครื่องตั้งชนิดไฟล์ .js ผิด ทำให้หน้าเว็บไม่ทำงาน
	for ext, t := range map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".woff2": "font/woff2"} {
		_ = mime.AddExtensionType(ext, t)
	}
	if os.Getenv("KQ_PORT") == "" && alreadyRunning() {
		fmt.Print("\n  โปรแกรมเปิดอยู่แล้ว จึงพากลับไปที่หน้าเดิม\n  ถ้าต้องการเปิดรุ่นใหม่ ให้ปิดหน้าต่างดำอันเก่าก่อน แล้วเปิดอีกครั้ง\n\n  กด Enter เพื่อปิดหน้าต่างนี้\n")
		openBrowser("http://localhost:8080/tv")
		_, _ = fmt.Scanln()
		return
	}
	a, err := newApp(dataDir())
	if err != nil {
		log.Fatal(err)
	}
	if os.Getenv("KQ_PORT") == "" && !a.cfg.NoAutoUpdate {
		if ok, err := a.selfUpdate(5 * time.Second); err != nil {
			log.Println("อัปเดต:", err)
		} else if ok {
			fmt.Print("\n  อัปเดตแล้ว กำลังเปิดรุ่นใหม่\n")
			a.port = 8080
			a.relaunch(true)
			return
		}
	}
	var ln net.Listener
	if p := os.Getenv("KQ_PORT"); p != "" { // เพิ่งอัปเดต รอรุ่นเก่าคืนพอร์ตเดิม
		for range 40 {
			if ln, err = net.Listen("tcp4", ":"+p); err == nil {
				a.port = ln.Addr().(*net.TCPAddr).Port
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
	}
	for p := 8080; p < 8100 && ln == nil; p++ {
		if ln, err = net.Listen("tcp4", fmt.Sprintf(":%d", p)); err == nil {
			a.port = p
			break
		}
	}
	if ln == nil {
		log.Fatal("เปิดพอร์ตไม่ได้: ", err)
	}
	go a.saver()
	go a.writeExt()
	go a.watchUpdates()
	go a.tunnel()
	go a.watchNet()
	go a.watchDoor()
	go a.watchClock()
	go a.watchEve()
	go a.yt.background()
	if a.st.Now != nil {
		go a.yt.prepareLyrics(*a.st.Now)
	}
	a.mu.Lock()
	addr, pin := a.viewLocked().URL, a.cfg.PIN
	a.mu.Unlock()
	fmt.Printf("\n  คิวเพลงปาร์ตี้ (Party Queue %s)\n\n  TV       http://localhost:%d/tv\n  Control  %s/control   PIN %s\n  Guests   %s\n\n  อย่าปิดหน้าต่างนี้ระหว่างงาน (keep this window open)\n\n", version, a.port, addr, pin, addr)
	if os.Getenv("KQ_NO_BROWSER") == "" {
		a.mu.Lock()
		one, bad := a.dockLocked(), a.cfg.ExtBad
		a.mu.Unlock()
		if one && bad {
			openBrowser(fixURL)
		} else if one { // แอปเล่นเพลงในตัวได้ จอทีวีเปิดจากปุ่มในแอปเมื่อจัดปาร์ตี้
			a.openDock(22*time.Second, 10*time.Second)
		} else {
			openBrowser(fmt.Sprintf("http://localhost:%d/tv", a.port))
		}
	}
	srv := &http.Server{Handler: a.routes(), ReadHeaderTimeout: 10 * time.Second}
	go func() { log.Println(srv.Serve(ln)) }()
	<-a.restart
	a.mu.Lock()
	if a.pubStop != nil {
		a.pubStop()
	}
	a.mu.Unlock()
	_ = srv.Close()
	a.relaunch(false)
}
