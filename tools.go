package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"time"
)

// เครื่องมือสำหรับเจ้าของงาน: ชุดเพลง ประวัติ ตั้งเวลาจบ จัดคิว และส่วนขยาย Chrome

//go:embed extension
var extFS embed.FS

const extOrigin = "chrome-extension://eienkfalepagnhogjdgobeaghchmagdf"

// dockURL เปิด YouTube เป็นหน้าต่างแอป ส่วนขยายเห็น kq=1 แล้ววางคิวไว้ฝั่งขวา
const dockURL = "https://www.youtube.com/?kq=1"

// fixURL แอปแบบไม่พึ่งส่วนขยาย พร้อมวิธีติดตั้งส่วนขยายใหม่
const fixURL = "http://localhost:8080/control?app=1&ext=1"

// openDock เปิดหน้าต่าง YouTube แล้วเฝ้าดูว่าหน้าแอปขึ้นจริง ถ้าไม่ขึ้นภายในเวลา เปิดแอปแบบไม่พึ่งส่วนขยายแทน
// เกิดเมื่อโฟลเดอร์ส่วนขยายถูกย้ายหรือลบ Chrome จะแสดงหน้าเทาว่าหาไฟล์ไม่เจอ และส่วนขยายแก้ตัวเองไม่ได้
func (a *App) openDock(wait, after time.Duration) {
	from := time.Now()
	openBrowser(dockURL)
	go func() {
		for end := from.Add(wait); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
			a.mu.Lock()
			ok, hi := a.panelAt.After(from), a.helloAt
			a.mu.Unlock()
			if ok {
				return
			}
			if hi.After(from) && time.Since(hi) > after { // หน้าต่างเปิดแล้ว แต่หน้าแอปไม่มา
				break
			}
		}
		a.mu.Lock()
		ok := a.panelAt.After(from)
		if !ok {
			a.cfg.ExtBad = true
			a.changedLocked()
		}
		a.mu.Unlock()
		if !ok {
			openBrowser(fixURL)
		}
	}()
}

var extVersion = func() string {
	var m struct{ Version string }
	b, _ := extFS.ReadFile("extension/manifest.json")
	_ = json.Unmarshal(b, &m)
	return m.Version
}()

// dockLocked บอกว่าส่วนขยายในเครื่องนี้เปิดแบบหน้าต่างเดียวได้ รุ่น 1.2 ขึ้นไปโหลดตัวเองใหม่ได้เมื่อหน้าต่างเปิด จึงไม่ต้องรอให้ตรงรุ่น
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
	if a.helloAt.IsZero() || time.Since(a.helloAt) > time.Minute {
		a.helloAt = time.Now()
	}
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
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Songs []Song   `json:"songs"`
	Cat   bool     `json:"cat,omitempty"`  // ขึ้นเป็นหมวดให้ทุกคนเห็น รวมถึงมือถือแขก
	Src   string   `json:"src,omitempty"`  // เพลย์ลิสต์ YouTube ที่ดึงมา
	Drop  []string `json:"drop,omitempty"` // เพลงของหมวดพร้อมใช้ที่เอาออก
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

// writeExt วางไฟล์ส่วนขยายไว้ในโฟลเดอร์ข้อมูล ซึ่งไม่หายเมื่อย้ายหรือแตกไฟล์โปรแกรมใหม่ และข้างโปรแกรมสำหรับเครื่องที่ติดตั้งไว้ก่อน 1.18
func (a *App) writeExt() {
	d := filepath.Join(a.dir, "PartyQueue-Chrome")
	putExt(a.extDir())
	putExt(d)
	a.mu.Lock()
	a.extPath = d
	a.mu.Unlock()
}

func putExt(d string) {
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
}

func plain(l []Song) []Song {
	out, seen := []Song{}, map[string]bool{}
	for _, s := range l {
		if !seen[s.VID] {
			seen[s.VID] = true
			s.Key, s.By, s.ByID, s.Why, s.At, s.From, s.Kar = "", "", "", "", 0, 0, 0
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
	top := []Play{}
	for _, p := range a.cfg.Plays {
		top = append(top, *p)
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Count != top[j].Count {
			return top[i].Count > top[j].Count
		}
		return top[i].Last.After(top[j].Last)
	})
	most := []Song{}
	for _, p := range top[:min(len(top), 24)] {
		most = append(most, p.Song)
	}
	return map[string]any{"sets": append([]Set{}, a.cfg.Sets...), "history": h, "top": most}, nil
}

func (a *App) setsDo(c *ctx) (any, error) {
	var in struct {
		Do, ID, Name, From, VID, URL string
		On                           bool
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	if in.Do == "import" {
		return a.importSet(cleanText(in.URL, 500))
	}
	var song Song
	if in.VID != "" && in.Do != "drop" && in.Do != "play" { // ถามรายละเอียดคลิปก่อนล็อก
		if !vidRe.MatchString(in.VID) {
			return nil, fail(400, "ลิงก์นี้ไม่ใช่คลิป YouTube")
		}
		s, err := a.yt.video(in.VID)
		if err != nil {
			return nil, err
		}
		song = plain([]Song{s})[0]
	}
	var pack []Song
	packName := ""
	if isReady(in.ID) {
		switch in.Do {
		case "rename", "add", "drop", "reset":
			return a.modReady(in.ID, in.Do, cleanText(in.Name, 40), in.VID, song)
		case "delete":
			return nil, fail(409, "หมวดนี้มากับโปรแกรม ลบทั้งหมวดไม่ได้ แต่เปลี่ยนชื่อ เพิ่ม และเอาเพลงออกได้")
		}
		packName, pack = a.yt.readySongs(in.ID)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	at := -1
	for i := range a.cfg.Sets {
		if a.cfg.Sets[i].ID == in.ID {
			at, pack = i, a.cfg.Sets[i].Songs
		}
	}
	if at < 0 && packName == "" && in.Do != "save" && in.Do != "new" && in.Do != "like" && in.Do != "one" {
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
		a.cfg.Sets = append([]Set{{ID: randHex(4), Name: name, Songs: l[max(0, len(l)-200):]}}, a.cfg.Sets...)
		n = len(l)
	case "copy": // เก็บหมวดพร้อมใช้ไว้เป็นเพลย์ลิสต์ของตัวเอง
		if packName == "" {
			return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
		}
		if len(a.cfg.Sets) >= 60 {
			return nil, fail(409, "บันทึกได้ไม่เกิน 60 ชุด")
		}
		a.cfg.Sets = append([]Set{{ID: randHex(4), Name: packName, Songs: plain(pack)}}, a.cfg.Sets...)
		n = len(pack)
	case "new":
		name := cleanText(in.Name, 40)
		if name == "" {
			return nil, fail(400, "ตั้งชื่อเพลย์ลิสต์ก่อนครับ")
		}
		if len(a.cfg.Sets) >= 60 {
			return nil, fail(409, "บันทึกได้ไม่เกิน 60 ชุด")
		}
		x := Set{ID: randHex(4), Name: name, Songs: []Song{}, Cat: in.On}
		if song.VID != "" {
			x.Songs = append(x.Songs, song)
		}
		a.cfg.Sets = append([]Set{x}, a.cfg.Sets...)
		n = len(x.Songs)
	case "like":
		if song.VID == "" {
			return nil, fail(400, "ยังไม่ได้เลือกเพลง")
		}
		if at = a.setAtLocked(likeID); at < 0 {
			a.cfg.Sets = append([]Set{{ID: likeID, Name: "เพลงที่ชอบ", Songs: []Song{}}}, a.cfg.Sets...)
			at = 0
		}
		l := without(a.cfg.Sets[at].Songs, song.VID)
		if len(l) == len(a.cfg.Sets[at].Songs) {
			l = append([]Song{song}, l...)
			n = 1
		}
		a.cfg.Sets[at].Songs = l[:min(len(l), 500)]
	case "add":
		if song.VID == "" {
			return nil, fail(400, "ยังไม่ได้เลือกเพลง")
		}
		if len(a.cfg.Sets[at].Songs) >= 500 {
			return nil, fail(409, "เพลย์ลิสต์นี้เต็มแล้ว")
		}
		a.cfg.Sets[at].Songs = append(without(a.cfg.Sets[at].Songs, song.VID), song)
		n = len(a.cfg.Sets[at].Songs)
	case "drop":
		a.cfg.Sets[at].Songs = without(a.cfg.Sets[at].Songs, in.VID)
		n = len(a.cfg.Sets[at].Songs)
	case "rename":
		name := cleanText(in.Name, 40)
		if name == "" {
			return nil, fail(400, "ตั้งชื่อเพลย์ลิสต์ก่อนครับ")
		}
		a.cfg.Sets[at].Name = name
	case "cat": // ให้เพลย์ลิสต์นี้ขึ้นเป็นหมวด หรือเอาออกจากหมวด
		if in.ID == likeID {
			return nil, fail(409, "เพลงที่ชอบเป็นของคุณคนเดียว สร้างหมวดใหม่แทนได้")
		}
		a.cfg.Sets[at].Cat = in.On
	case "one": // เล่นเพลงนี้เลย คิวเดิมยังรออยู่
		if song.VID == "" {
			return nil, fail(400, "ยังไม่ได้เลือกเพลง")
		}
		song.Key, song.By, song.ByID = randHex(6), c.name, c.id
		a.st.Queue = append([]Song{song}, a.st.Queue...)
		a.nextLocked()
		n = 1
	case "play": // เล่นทั้งเพลย์ลิสต์แทนคิวเดิม กดเลิกทำเพื่อเอาคิวเดิมกลับได้
		l := append([]Song{}, pack...)
		if len(l) == 0 {
			return nil, fail(409, "เพลย์ลิสต์นี้ยังไม่มีเพลง")
		}
		if in.On {
			rand.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
		}
		for i := range l {
			if l[i].VID == in.VID {
				l = append(append([]Song{}, l[i:]...), l[:i]...)
				break
			}
		}
		a.undoLocked("เล่นเพลย์ลิสต์")
		a.st.Queue = []Song{}
		if n = a.enqueueLocked(l, c); a.st.Now != nil && a.st.Now.VID != l[0].VID && n > 0 {
			a.nextLocked()
		}
	case "queue":
		a.undoLocked("ใส่ชุดเพลง")
		n = a.enqueueLocked(pack, c)
	case "delete":
		a.cfg.Sets = append(a.cfg.Sets[:at:at], a.cfg.Sets[at+1:]...)
	default:
		return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	if in.Do == "new" || in.Do == "cat" || in.Do == "delete" || at >= 0 && at < len(a.cfg.Sets) && a.cfg.Sets[at].Cat {
		a.st.CatsRev++
	}
	a.changedLocked()
	return map[string]int{"count": n}, nil
}

const likeID = "like"

// importSet สร้างเพลย์ลิสต์ในคลังจากลิงก์เพลย์ลิสต์ YouTube ลิงก์เดิมจะเติมเฉพาะเพลงใหม่ ไม่สร้างซ้ำ
func (a *App) importSet(raw string) (any, error) {
	id, err := playlistID(raw)
	if err != nil {
		return nil, err
	}
	_, title, songs, all, err := a.yt.fetchList("https://www.youtube.com/playlist?list="+url.QueryEscape(id), 10)
	if err != nil {
		return nil, err
	}
	l := plain(songs)
	if len(l) == 0 {
		return nil, fail(409, "เพลย์ลิสต์นี้ไม่มีคลิปที่เล่นในแอปได้")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	at := slices.IndexFunc(a.cfg.Sets, func(s Set) bool { return s.Src == id })
	n, old := len(l), at >= 0
	if old {
		x := a.cfg.Sets[at]
		x.Songs, n = slices.Clone(x.Songs), 0
		for _, s := range l {
			if len(x.Songs) < 500 && !slices.ContainsFunc(x.Songs, func(o Song) bool { return o.VID == s.VID }) {
				x.Songs, n = append(x.Songs, s), n+1
			}
		}
		a.cfg.Sets[at] = x
	} else {
		if len(a.cfg.Sets) >= 60 {
			return nil, fail(409, "บันทึกได้ไม่เกิน 60 ชุด")
		}
		if title = cleanText(title, 40); title == "" {
			title = "เพลย์ลิสต์จาก YouTube"
		}
		a.cfg.Sets, at = append([]Set{{ID: randHex(4), Name: title, Songs: l[:min(len(l), 500)], Src: id}}, a.cfg.Sets...), 0
	}
	if a.cfg.Sets[at].Cat {
		a.st.CatsRev++
	}
	a.changedLocked()
	return map[string]any{"count": n, "id": a.cfg.Sets[at].ID, "name": a.cfg.Sets[at].Name, "old": old, "lost": all - len(songs)}, nil
}

func (a *App) setAtLocked(id string) int {
	for i := range a.cfg.Sets {
		if a.cfg.Sets[i].ID == id {
			return i
		}
	}
	return -1
}

func without(l []Song, vid string) []Song {
	out := []Song{}
	for _, s := range l {
		if s.VID != vid {
			out = append(out, s)
		}
	}
	return out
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
