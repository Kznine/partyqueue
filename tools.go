package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// เครื่องมือสำหรับเจ้าของงาน: ชุดเพลง ประวัติ ตั้งเวลาจบ จัดคิว และส่วนขยาย Chrome

//go:embed extension
var extFS embed.FS

const extOrigin = "chrome-extension://eienkfalepagnhogjdgobeaghchmagdf"

// dockURL เปิด YouTube เป็นหน้าต่างแอป ส่วนขยายเห็น kq=1 แล้ววางคิวไว้ฝั่งขวา
const dockURL = "https://www.youtube.com/?kq=1"

var extVersion = func() string {
	var m struct{ Version string }
	b, _ := extFS.ReadFile("extension/manifest.json")
	_ = json.Unmarshal(b, &m)
	return m.Version
}()

// dockLocked บอกว่าส่วนขยายในเครื่องนี้ใหม่พอจะเปิดแบบหน้าต่างเดียว
func (a *App) dockLocked() bool {
	return a.port == 8080 && a.cfg.ExtVer != "" && !newer("1.2", a.cfg.ExtVer) && time.Since(a.cfg.ExtSeen) < 30*24*time.Hour
}

// extHello รับรายงานรุ่นจากส่วนขยาย และบอกรุ่นที่วางไว้ในโฟลเดอร์ เพื่อให้โหลดตัวเองใหม่เมื่อโปรแกรมอัปเดต
func (a *App) extHello(c *ctx) (any, error) {
	var in struct{ Ver string }
	if err := c.body(&in); err != nil {
		return nil, err
	}
	if !fromExt(c.r) {
		return nil, fail(403, "ใช้ได้จากส่วนขยายเท่านั้น")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if v := cleanText(in.Ver, 12); v != a.cfg.ExtVer || time.Since(a.cfg.ExtSeen) > time.Hour {
		a.cfg.ExtVer, a.cfg.ExtSeen = v, time.Now()
		a.changedLocked()
	}
	if a.extPath == "" { // ยังวางไฟล์ไม่เสร็จ
		return map[string]string{"ver": ""}, nil
	}
	return map[string]string{"ver": extVersion}, nil
}

type Set struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Songs []Song `json:"songs"`
}

// fromExt คือคำสั่งจากส่วนขยายของเราบนเครื่องหลัก เว็บทั่วไปปลอมหัว Origin นี้ไม่ได้
func fromExt(r *http.Request) bool {
	return r.Header.Get("Origin") == extOrigin && remoteLoopback(r) && localName(r)
}

// ownPage คือหน้าเว็บของโปรแกรมเองที่เปิดบนเครื่องหลัก รวมถึงในแถบข้างของ Chrome ซึ่งส่งคุกกี้ไม่ได้
func ownPage(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Site") == "same-origin" && remoteLoopback(r) && localName(r)
}

func (a *App) extDir() string {
	if exe, err := os.Executable(); err == nil {
		d := filepath.Join(filepath.Dir(exe), "PartyQueue-Chrome")
		if os.MkdirAll(d, 0o755) == nil {
			if f, err := os.CreateTemp(d, "kq"); err == nil { // ลองเขียนไฟล์อื่น ไม่แตะไฟล์ที่ Chrome อ่านอยู่
				f.Close()
				_ = os.Remove(f.Name())
				return d
			}
		}
	}
	return filepath.Join(a.dir, "PartyQueue-Chrome")
}

// writeExt วางไฟล์ส่วนขยายไว้ข้างโปรแกรม เพื่อให้ Chrome โหลดได้
func (a *App) writeExt() {
	d := a.extDir()
	_ = os.MkdirAll(d, 0o755)
	l, _ := fs.ReadDir(extFS, "extension")
	for _, f := range l {
		if b, err := extFS.ReadFile("extension/" + f.Name()); err == nil {
			p := filepath.Join(d, f.Name())
			if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, b) {
				continue // ไม่เปลี่ยนก็ไม่เขียนทับ Chrome ที่เปิดพร้อมกันจะไม่เจอไฟล์ว่าง
			}
			_ = os.WriteFile(p, b, 0o644)
		}
	}
	a.mu.Lock()
	a.extPath = d
	a.mu.Unlock()
}

func plain(l []Song) []Song {
	out, seen := []Song{}, map[string]bool{}
	for _, s := range l {
		if !seen[s.VID] {
			seen[s.VID] = true
			s.Key, s.By, s.ByID, s.Why, s.At = "", "", "", "", 0
			out = append(out, s)
		}
	}
	return out
}

func (a *App) undoLocked(label string) {
	a.undoQ = append([]Song{}, a.st.Queue...)
	a.st.Undo = label
}

func (a *App) stopDueLocked() bool {
	if !a.st.StopAfter && (a.st.StopAt == 0 || time.Now().UnixMilli() < a.st.StopAt) {
		return false
	}
	a.st.StopAfter, a.st.StopAt = false, 0
	return true
}

// fairQueue สลับให้แต่ละคนได้ร้องวนกันไป โดยยังเรียงเพลงของแต่ละคนตามเดิม
func fairQueue(q []Song, now *Song) []Song {
	by, order := map[string][]Song{}, []string{}
	for _, s := range q {
		if _, ok := by[s.ByID]; !ok {
			order = append(order, s.ByID)
		}
		by[s.ByID] = append(by[s.ByID], s)
	}
	if now != nil && len(order) > 1 && order[0] == now.ByID { // คนที่กำลังร้องไปต่อท้ายรอบ
		order = append(order[1:], order[0])
	}
	out := []Song{}
	for len(out) < len(q) {
		for _, id := range order {
			if l := by[id]; len(l) > 0 {
				out = append(out, l[0])
				by[id] = l[1:]
			}
		}
	}
	return out
}

// tool ทำคำสั่งจัดคิว คืน false ถ้าไม่ใช่คำสั่งกลุ่มนี้
func (a *App) toolLocked(do string, on bool, v float64) bool {
	switch do {
	case "toggle":
		if a.st.Now == nil {
			a.nextLocked()
		} else {
			a.st.Playing = !a.st.Playing
		}
	case "stopAfter":
		a.st.StopAfter, a.st.StopAt = on, 0
	case "stopAt":
		a.st.StopAfter, a.st.StopAt = false, 0
		if v > 0 && v <= 24*60 {
			a.st.StopAt = time.Now().Add(time.Duration(v * float64(time.Minute))).UnixMilli()
		}
	case "shuffle":
		a.undoLocked("สุ่มคิว")
		q := append([]Song{}, a.st.Queue...)
		rand.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
		a.st.Queue = q
	case "fair":
		a.undoLocked("จัดคิวให้ทั่วถึง")
		a.st.Queue = fairQueue(a.st.Queue, a.st.Now)
	case "undo":
		if a.st.Undo != "" {
			a.st.Queue, a.st.Undo = append([]Song{}, a.undoQ...), ""
		}
	default:
		return false
	}
	return true
}

// enqueueLocked ใส่หลายเพลงต่อท้ายคิว ข้ามเพลงที่มีอยู่แล้ว
func (a *App) enqueueLocked(l []Song, c *ctx) int {
	have, n := map[string]bool{}, 0
	for _, q := range a.st.Queue {
		have[q.VID] = true
	}
	for _, s := range l {
		if have[s.VID] || len(a.st.Queue) >= 200 || n >= 100 {
			continue
		}
		s.Key, s.By, s.ByID, s.Why, s.At = randHex(6), c.name, c.id, "", 0
		a.st.Queue = append(a.st.Queue, s)
		have[s.VID] = true
		n++
	}
	if a.st.Now == nil && n > 0 {
		a.nextLocked()
	}
	return n
}

func (a *App) setsGet(c *ctx) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	h := []Song{}
	for i := len(a.history) - 1; i >= 0 && len(h) < 200; i-- {
		h = append(h, a.history[i])
	}
	return map[string]any{"sets": append([]Set{}, a.cfg.Sets...), "history": h}, nil
}

func (a *App) setsDo(c *ctx) (any, error) {
	var in struct{ Do, ID, Name, From string }
	if err := c.body(&in); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	at := -1
	for i := range a.cfg.Sets {
		if a.cfg.Sets[i].ID == in.ID {
			at = i
		}
	}
	if in.Do != "save" && at < 0 {
		return nil, fail(404, "ไม่พบชุดเพลงนี้")
	}
	n := 0
	switch in.Do {
	case "save":
		l := append([]Song{}, a.history...)
		if in.From == "queue" {
			l = l[:0]
			if a.st.Now != nil {
				l = append(l, *a.st.Now)
			}
			l = append(l, a.st.Queue...)
		}
		l = plain(l)
		name := cleanText(in.Name, 40)
		if len(l) == 0 {
			return nil, fail(409, "ยังไม่มีเพลงให้บันทึก")
		}
		if name == "" {
			return nil, fail(400, "ตั้งชื่อชุดเพลงก่อนครับ")
		}
		if len(a.cfg.Sets) >= 60 {
			return nil, fail(409, "บันทึกได้ไม่เกิน 60 ชุด")
		}
		a.cfg.Sets = append([]Set{{randHex(4), name, l[max(0, len(l)-200):]}}, a.cfg.Sets...)
		n = len(l)
	case "queue":
		a.undoLocked("ใส่ชุดเพลง")
		n = a.enqueueLocked(a.cfg.Sets[at].Songs, c)
	case "delete":
		a.cfg.Sets = append(a.cfg.Sets[:at:at], a.cfg.Sets[at+1:]...)
	default:
		return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	a.changedLocked()
	return map[string]int{"count": n}, nil
}

// openExt เปิดโฟลเดอร์ส่วนขยายให้เห็น จะได้ลากหรือเลือกใน Chrome ง่าย ๆ
func (a *App) openExt(c *ctx) (any, error) {
	if !remoteLoopback(c.r) || !localName(c.r) {
		return nil, fail(403, "ทำได้จากเครื่องหลักเท่านั้น")
	}
	a.mu.Lock()
	d := a.extPath
	a.mu.Unlock()
	if runtime.GOOS == "windows" {
		_ = exec.Command("explorer", "/select,", d).Start()
	}
	return map[string]string{"path": d}, nil
}
