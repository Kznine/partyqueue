package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// เน็ตช้าหรือหลุด: เพลงสำรองเป็นไฟล์เสียงที่เจ้าของงานมีอยู่แล้ว เก็บในโฟลเดอร์ข้อมูลของโปรแกรม
// ไม่มีการเก็บเสียงจาก YouTube ลงเครื่อง

type Spare struct {
	ID   string `json:"id"` // ชื่อไฟล์บนดิสก์ สุ่มเอง
	Name string `json:"name"`
}

// NetNote จอทีวีบอกว่าตอนนี้ติดเรื่องเน็ตอย่างไร: slow กำลังโหลด, spare เล่นเพลงสำรอง, tune เพลงเที่ยงคืนสำรอง, ask เจ้าของงานขอเพลงสำรอง
type NetNote struct {
	Kind string `json:"kind"`
	Song string `json:"song,omitempty"`
}

const (
	spareMax  = 80 << 20
	spareMany = 300
)

var spareType = map[string]string{".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".aac": "audio/aac", ".ogg": "audio/ogg", ".opus": "audio/ogg", ".wav": "audio/wav", ".flac": "audio/flac"}

func (a *App) spareDir() string { return filepath.Join(a.dir, "spare") }

func (a *App) spareGet(*ctx) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return map[string]any{"songs": append([]Spare{}, a.cfg.Spares...), "nye": a.cfg.SpareNYE}, nil
}

// spareAdd รับไฟล์เสียงหนึ่งไฟล์จากหน้าควบคุม เนื้อไฟล์อยู่ในตัวคำขอ ชื่ออยู่ใน name
func (a *App) spareAdd(w http.ResponseWriter, r *http.Request) {
	bad := func(code int, msg string) (any, error) { return nil, fail(code, msg) }
	save := func(c *ctx) (any, error) {
		name := filepath.Base(strings.ReplaceAll(cleanText(r.URL.Query().Get("name"), 200), "\\", "/"))
		ext := strings.ToLower(filepath.Ext(name))
		if spareType[ext] == "" {
			return bad(400, "ใช้ได้เฉพาะไฟล์เสียง เช่น mp3 หรือ m4a")
		}
		a.mu.Lock()
		full := len(a.cfg.Spares) >= spareMany
		a.mu.Unlock()
		if full {
			return bad(409, "เพลงสำรองเต็มแล้ว ลบของเดิมก่อน")
		}
		if err := os.MkdirAll(a.spareDir(), 0o700); err != nil {
			return nil, err
		}
		id := randHex(8) + ext
		path := filepath.Join(a.spareDir(), id)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, spareMax))
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil || n == 0 {
			_ = os.Remove(path)
			return bad(400, "รับไฟล์นี้ไม่ได้ ไฟล์ต้องไม่ว่างและไม่เกิน 80 MB")
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		a.st.SpareRev++
		a.cfg.Spares = append(a.cfg.Spares, Spare{id, strings.TrimSuffix(name, filepath.Ext(name))})
		a.changedLocked()
		return nil, nil
	}
	// คำขอทั่วไปต้องเป็น JSON ส่วนไฟล์เสียงต้องเป็นชนิดนี้ เว็บอื่นจึงส่งแทนไม่ได้โดยไม่ผ่านการตรวจของเบราว์เซอร์
	if r.Header.Get("Content-Type") != "application/octet-stream" {
		http.Error(w, "content type", 415)
		return
	}
	r.Header.Set("Content-Type", "application/json")
	a.api(hostOnly, "POST", save)(w, r)
}

func (a *App) spareSet(c *ctx) (any, error) {
	var in struct{ Do, ID string }
	if err := c.body(&in); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	i := -1
	for k, s := range a.cfg.Spares {
		if s.ID == in.ID {
			i = k
		}
	}
	if i < 0 {
		return nil, fail(404, "ไม่พบไฟล์นี้")
	}
	switch in.Do {
	case "remove":
		_ = os.Remove(filepath.Join(a.spareDir(), in.ID))
		a.cfg.Spares = append(append([]Spare{}, a.cfg.Spares[:i]...), a.cfg.Spares[i+1:]...)
		if a.cfg.SpareNYE == in.ID {
			a.cfg.SpareNYE = ""
		}
	case "nye": // กดซ้ำ = ยกเลิก
		if a.cfg.SpareNYE == in.ID {
			a.cfg.SpareNYE = ""
		} else {
			a.cfg.SpareNYE = in.ID
		}
	default:
		return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	a.st.SpareRev++
	a.changedLocked()
	return nil, nil
}

func (a *App) spareFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a.mu.Lock()
	ok := false
	for _, s := range a.cfg.Spares {
		ok = ok || s.ID == id
	}
	ok = ok && a.isHost(r)
	a.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", spareType[filepath.Ext(id)])
	http.ServeFile(w, r, filepath.Join(a.spareDir(), id))
}

// netTest ลองดึงภาพปกเล็ก ๆ จาก YouTube ให้รู้ว่าเน็ตหลุดหรือแค่ช้า
func (a *App) netTest(c *ctx) (any, error) {
	a.mu.Lock()
	vid := a.playingVIDLocked()
	a.mu.Unlock()
	if vid == "" {
		vid = eveVID
	}
	hc := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true}}
	req, err := http.NewRequestWithContext(c.r.Context(), "GET", a.yt.img+"/"+vid+"/default.jpg", nil)
	if err != nil {
		return nil, err
	}
	t := time.Now()
	res, err := hc.Do(req)
	if err != nil {
		return map[string]any{"ok": false}, nil
	}
	_ = res.Body.Close()
	return map[string]any{"ok": res.StatusCode < 500, "ms": time.Since(t).Milliseconds()}, nil
}

// netNoteLocked จอทีวีรายงานเรื่องเน็ต ค้างสองครั้งในสิบนาทีจึงลดความละเอียดให้เอง เว้นแต่เจ้าของงานปิดไว้
func (a *App) netNoteLocked(kind, song string) {
	was := ""
	if a.st.Net != nil {
		was = a.st.Net.Kind
	}
	switch kind {
	case "":
		a.st.Net = nil
		return
	case "slow", "spare", "tune":
	default:
		return
	}
	a.st.Net = &NetNote{kind, cleanText(song, 160)}
	if kind == "slow" && was == "" {
		now := time.Now()
		old := a.slowAt
		a.slowAt = now
		if a.st.Saver == "" && !a.st.Slow && !old.IsZero() && now.Sub(old) < 10*time.Minute {
			a.st.Slow = true
			a.toastLocked("เน็ตช้า ลดความละเอียดวิดีโอบนทีวีให้แล้ว")
		}
	}
	if was != "spare" && kind == "spare" {
		a.toastLocked("เน็ตช้า เล่นเพลงสำรองในเครื่องให้ก่อน เพลงในคิวยังอยู่ครบ")
	}
}

// lateLocked คลิปนี้โหลดไม่ขึ้นทั้งที่เน็ตยังใช้ได้ สลับกับเพลงถัดไปหนึ่งครั้ง เพลงไม่หาย
func (a *App) lateLocked() {
	n := *a.st.Now
	if n.Late || len(a.st.Queue) == 0 && (a.st.Up == nil || a.st.AutoOff) {
		if n.Late && (len(a.st.Queue) > 0 || a.st.Up != nil && !a.st.AutoOff) {
			a.toastLocked("ข้าม %s เพราะโหลดไม่ขึ้นสองรอบแล้ว", n.Title)
			a.nextLocked()
		}
		return // ไม่มีเพลงอื่นให้สลับ ลองเพลงเดิมต่อไป
	}
	if p, ok := a.posNowLocked(); ok && p > 8 {
		n.From = p - 3
	}
	if !a.st.VocalOn {
		n.Kar = a.st.Alt + 1
	}
	n.Late = true
	var next Song
	if len(a.st.Queue) > 0 {
		next = a.st.Queue[0]
		a.st.Queue = append([]Song{n}, a.st.Queue[1:]...)
	} else {
		next = *a.st.Up
		a.st.Up = nil
		a.st.Queue = []Song{n}
	}
	a.toastLocked("%s โหลดไม่ขึ้น ขอเล่นเพลงถัดไปก่อน แล้วจะกลับมาเพลงนี้", n.Title)
	a.startLocked(next)
}
