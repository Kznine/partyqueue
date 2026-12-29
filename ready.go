package main

import (
	_ "embed"
	"encoding/json"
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

func (y *YT) readyList() []Ready {
	y.readyFill()
	y.mu.Lock()
	defer y.mu.Unlock()
	out := make([]Ready, len(ready))
	copy(out, ready)
	for i := range out {
		out[i].Songs = y.readyLocked(out[i])
	}
	if m := time.Now().Month(); m != time.December && m != time.January { // พ้นช่วงปีใหม่แล้วย้ายหมวดปีใหม่ไปท้าย
		out = append(out[1:len(out):len(out)], out[0])
	}
	return out
}

// readySongs ใช้ตอนใส่คิว จึงคืนรายละเอียดเต็มของคลิปถ้ามีแล้ว
func (y *YT) readySongs(id string) (string, []Song) {
	y.readyFill()
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, r := range ready {
		if r.ID != id {
			continue
		}
		l := y.readyLocked(r)
		for i, s := range l {
			if c, ok := y.songs[s.VID]; ok {
				l[i] = c.Songs[0]
				l[i].Kara = l[i].Kara || s.Kara
			}
		}
		return r.Name, l
	}
	return "", nil
}
