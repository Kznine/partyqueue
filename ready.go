package main

import (
	_ "embed"
	"encoding/json"
	"hash/crc32"
	"slices"
	"strings"
	"time"
)

// เพลย์ลิสต์พร้อมใช้ แยกหมวด มากับโปรแกรม เปิดดูและค้นได้โดยไม่ใช้โควตาค้นหา

//go:embed ready.json
var readyJSON []byte

type Ready struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Tags  string `json:"tags"` // คำอื่นที่คนอาจพิมพ์หาหมวดนี้
	BG    string `json:"bg"`
	FG    string `json:"fg"`
	Q     string `json:"q"` // คำค้นเมื่ออยากได้เพลงเพิ่มจาก YouTube
	Songs []Song `json:"songs"`
	Mod   bool   `json:"mod,omitempty"` // เจ้าของงานแก้ไว้
}

var ready = func() []Ready {
	l := []Ready{}
	if err := json.Unmarshal(readyJSON, &l); err != nil {
		panic(err)
	}
	for i := range l {
		for j := range l[i].Songs {
			l[i].Songs[j].Kara = l[i].ID == "r-kara"
		}
	}
	return l
}()

var readyIDs = func() map[string]bool {
	m := map[string]bool{}
	for _, r := range ready {
		for _, s := range r.Songs {
			m[s.VID] = true
		}
	}
	return m
}()

func isReady(id string) bool { return strings.HasPrefix(id, "r-") }

// readyFill เติมความยาวเพลงและตัดคลิปที่ถูกลบหรือเล่นในไทยไม่ได้ ใช้โควตาแค่ 3 หน่วยต่อเดือน
func (y *YT) readyFill() {
	key := y.key()
	if key == "" {
		return
	}
	y.mu.Lock()
	ids := []string{}
	if time.Since(y.readyAt) > 30*time.Minute {
		for _, r := range ready {
			for _, s := range r.Songs {
				if c, ok := y.songs[s.VID]; !y.bad[s.VID] && (!ok || time.Since(c.At) >= keepFor) {
					ids = append(ids, s.VID)
				}
			}
		}
		y.readyAt = time.Now()
	}
	y.mu.Unlock()
	if len(ids) == 0 {
		return
	}
	l, err := y.details(ids, key)
	if err != nil {
		return
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	got := map[string]bool{}
	for _, s := range l {
		got[s.VID] = true
	}
	if len(ids) < 20 || len(l) > len(ids)/2 { // หายไปเกินครึ่งแปลว่าคำตอบผิดปกติ ไม่ใช่คลิปถูกลบ
		for _, id := range ids {
			if !got[id] {
				y.bad[id] = true
			}
		}
	}
	y.remember(l)
	y.saveLocked()
}

// readyLocked คืนเพลงในหมวดด้วยชื่อสั้นอ่านง่าย พร้อมความยาวที่รู้แล้ว
func (y *YT) readyLocked(r Ready) []Song {
	out := []Song{}
	for _, s := range r.Songs {
		if y.bad[s.VID] {
			continue
		}
		if c, ok := y.songs[s.VID]; ok {
			s.Dur, s.Views, s.Ratio = c.Songs[0].Dur, c.Songs[0].Views, c.Songs[0].Ratio
		}
		out = append(out, s)
	}
	return out
}

// modded รวมหมวดพร้อมใช้กับที่เจ้าของงานแก้ไว้ เพลงที่เพิ่มเองอยู่ท้ายหมวด
func modded(r Ready, mods []Set) Ready {
	for _, m := range mods {
		if m.ID != r.ID {
			continue
		}
		r.Mod = true
		if m.Name != "" {
			r.Name = m.Name
		}
		l := []Song{}
		for _, s := range r.Songs {
			if !slices.Contains(m.Drop, s.VID) {
				l = append(l, s)
			}
		}
		for _, s := range m.Songs {
			l = append(without(l, s.VID), s)
		}
		r.Songs = l
	}
	return r
}

// modReady แก้หมวดพร้อมใช้ โดยเก็บเฉพาะส่วนต่างจากที่มากับโปรแกรม
func (a *App) modReady(id, do, name, vid string, song Song) (any, error) {
	i := slices.IndexFunc(ready, func(r Ready) bool { return r.ID == id })
	if i < 0 {
		return nil, fail(404, "ไม่พบหมวดนี้")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	at := slices.IndexFunc(a.cfg.Mods, func(m Set) bool { return m.ID == id })
	if do == "reset" {
		if at >= 0 {
			a.cfg.Mods = slices.Delete(slices.Clone(a.cfg.Mods), at, at+1)
		}
	} else {
		m := Set{ID: id}
		if at >= 0 {
			m = a.cfg.Mods[at]
		}
		switch do {
		case "rename":
			if name == "" {
				return nil, fail(400, "ตั้งชื่อหมวดก่อนครับ")
			}
			m.Name = name
		case "add":
			if song.VID == "" {
				return nil, fail(400, "ยังไม่ได้เลือกเพลง")
			}
			if len(m.Songs) >= 300 {
				return nil, fail(409, "หมวดนี้เต็มแล้ว")
			}
			m.Drop = slices.DeleteFunc(slices.Clone(m.Drop), func(v string) bool { return v == song.VID })
			m.Songs = without(m.Songs, song.VID)
			if !slices.ContainsFunc(ready[i].Songs, func(s Song) bool { return s.VID == song.VID }) {
				m.Songs = append(m.Songs, song)
			}
		case "drop":
			m.Songs = without(m.Songs, vid)
			if slices.ContainsFunc(ready[i].Songs, func(s Song) bool { return s.VID == vid }) && !slices.Contains(m.Drop, vid) {
				m.Drop = append(slices.Clone(m.Drop), vid)
			}
		}
		if at >= 0 {
			a.cfg.Mods = slices.Clone(a.cfg.Mods)
			a.cfg.Mods[at] = m
		} else {
			a.cfg.Mods = append(slices.Clone(a.cfg.Mods), m)
		}
	}
	a.st.CatsRev++
	a.changedLocked()
	return map[string]int{"count": 1}, nil
}

// catInks สีของหมวดที่สร้างเอง
var catInks = [][2]string{{"#0FA3A3,#2B59D9", "#fff"}, {"#FFB457,#FF6F91", "#2A1245"}, {"#C2185B,#5B35E8", "#fff"}, {"#A8E063,#3CC4A0", "#2A1245"}}

func (y *YT) readyList() []Ready {
	y.readyFill()
	y.a.mu.Lock()
	mods, sets := y.a.cfg.Mods, slices.Clone(y.a.cfg.Sets)
	y.a.mu.Unlock()
	y.mu.Lock()
	defer y.mu.Unlock()
	out := make([]Ready, len(ready))
	copy(out, ready)
	for i := range out {
		out[i].Songs = y.readyLocked(out[i])
		out[i] = modded(out[i], mods)
	}
	if m := time.Now().Month(); m != time.December && m != time.January { // พ้นช่วงปีใหม่แล้วย้ายหมวดปีใหม่ไปท้าย
		out = append(out[1:len(out):len(out)], out[0])
	}
	for _, s := range sets {
		if s.Cat {
			k := catInks[int(crc32.ChecksumIEEE([]byte(s.ID)))%len(catInks)]
			out = append(out, Ready{ID: s.ID, Name: s.Name, BG: k[0], FG: k[1], Q: s.Name, Songs: slices.Clone(s.Songs)})
		}
	}
	return out
}

// readySongs ใช้ตอนใส่คิว จึงคืนรายละเอียดเต็มของคลิปถ้ามีแล้ว
func (y *YT) readySongs(id string) (string, []Song) {
	y.readyFill()
	y.a.mu.Lock()
	mods := y.a.cfg.Mods
	y.a.mu.Unlock()
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, r := range ready {
		if r.ID != id {
			continue
		}
		r.Songs = y.readyLocked(r)
		r = modded(r, mods)
		for i, s := range r.Songs {
			if c, ok := y.songs[s.VID]; ok {
				r.Songs[i] = c.Songs[0]
				r.Songs[i].Kara = r.Songs[i].Kara || s.Kara
			}
		}
		return r.Name, r.Songs
	}
	return "", nil
}
