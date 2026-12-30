package main

import (
	"context"
	"encoding/binary"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

// เที่ยงคืนปีใหม่: จอทีวีขึ้นเต็มจอเอง แล้วเปิดเพลงที่เลือกตรงเวลา
// เครื่องหลักเป็นคนสลับเพลงและจำสถานะ จอทีวีโหลดหน้าใหม่หรือโปรแกรมเปิดใหม่กลางทางก็ไปต่อได้

const (
	eveID   = "nye"
	eveArm  = 15 * time.Second // พักเพลงที่ร้องอยู่ แล้วโหลดเพลงเที่ยงคืนรอ
	eveLate = 3 * time.Minute  // เปิดโปรแกรมช้าไปไม่เกินนี้ ยังฉลองให้
	eveTry  = 30 * time.Second // ซ้อมเริ่มนับจากตรงนี้
	eveVID  = "YHfvQHFZ9-U"    // พรปีใหม่ เบิร์ด ธงไชย
)

type Eve struct {
	Off   bool   `json:"off"`
	At    int64  `json:"at"`   // เวลาที่จะถึงปีใหม่ 0 = ไม่ใช่เดือนธันวาคม
	Try   bool   `json:"try"`  // กำลังซ้อม
	Arm   bool   `json:"arm"`  // เพลงเที่ยงคืนโหลดรออยู่ ห้ามเล่นก่อนเวลา
	Live  bool   `json:"live"` // เพลงเที่ยงคืนกำลังเล่น
	Show  string `json:"show"` // เจ้าของงานเปิดหรือปิดหน้าเต็มจอเอง: on, off
	Song  *Song  `json:"song"`
	Done  int64  `json:"done"`  // ฉลองปีนี้ไปแล้ว ไม่เริ่มซ้ำ
	Clock int64  `json:"clock"` // นาฬิกาคอมช้ากว่าเวลาจริงกี่มิลลิวินาที
}

func newYear(now time.Time, done int64) int64 {
	if t := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()); now.Sub(t) < eveLate && t.UnixMilli() != done {
		return t.UnixMilli()
	}
	if now.Month() != time.December {
		return 0
	}
	return time.Date(now.Year()+1, 1, 1, 0, 0, 0, 0, now.Location()).UnixMilli()
}

func (a *App) eveNowLocked() time.Time {
	return time.Now().Add(time.Duration(a.st.Eve.Clock) * time.Millisecond)
}

func (a *App) watchEve() {
	for {
		a.mu.Lock()
		d := a.eveStepLocked(a.eveNowLocked())
		a.mu.Unlock()
		time.Sleep(d)
	}
}

func isEve(s *Song) bool { return s != nil && s.ByID == eveID }

// eveStepLocked เดินสถานะตามเวลา แล้วบอกว่าควรมาดูอีกทีเมื่อไร
func (a *App) eveStepLocked(now time.Time) time.Duration {
	e, ms := &a.st.Eve, now.UnixMilli()
	real := newYear(now, e.Done)
	if e.Off {
		real = 0
	}
	if e.Try && real != 0 && real-ms <= 60000 { // ของจริงมาก่อนการซ้อมเสมอ
		a.eveStopLocked()
		a.changedLocked()
	}
	if greet := e.At != 0 && ms >= e.At && ms < e.At+60000; !e.Try && !e.Arm && !e.Live && !greet && e.At != real {
		e.At, e.Show = real, ""
		a.changedLocked()
	}
	if e.At != 0 && !e.Arm && !e.Live && ms >= e.At-eveArm.Milliseconds() && e.Done != e.At {
		a.eveArmLocked()
		a.changedLocked()
	}
	if e.Arm && ms >= e.At {
		e.Arm, e.Live, a.st.Playing = false, true, true
		if !e.Try {
			e.Done = e.At
		}
		a.pos, a.posAt = 0, time.Time{}
		a.changedLocked()
	}
	if e.Live && (!isEve(a.st.Now) || ms > e.At+600000 && a.pos < 1) { // ไม่มีจอไหนเล่นเลย เอาเพลงเดิมคืน
		if isEve(a.st.Now) {
			a.nextLocked()
		}
		e.Live, e.Try = false, false
		a.changedLocked()
	}
	d := time.Second
	for _, t := range []int64{e.At - eveArm.Milliseconds(), e.At} {
		if left := time.Duration(t-ms) * time.Millisecond; left > 0 {
			d = min(d, left)
		}
	}
	return max(d, 5*time.Millisecond)
}

// eveArmLocked พักเพลงที่ร้องค้างไว้หัวคิว จบเพลงเที่ยงคืนแล้วร้องต่อจากจุดเดิม
func (a *App) eveArmLocked() {
	if n := a.st.Now; n != nil && !isEve(n) {
		p, _ := a.posNowLocked()
		if n.Dur > 0 && p > float64(n.Dur)-25 { // ใกล้จบอยู่แล้ว
			a.nowDoneLocked()
		} else {
			s := *n
			s.From = 0
			if p > 8 {
				s.From = p - 3
			}
			if !a.st.VocalOn {
				s.Kar = a.st.Alt + 1
			}
			a.st.Queue = append([]Song{s}, a.st.Queue...)
		}
	}
	a.eveBad = map[string]bool{}
	a.st.Eve.Arm, a.st.Wheel = true, nil
	s, _ := a.eveSongLocked()
	a.startLocked(s)
}

// eveSongLocked เลือกเพลงที่ตั้งไว้ ถ้าคลิปนั้นเสียใช้เพลงถัดไปในหมวดปีใหม่
func (a *App) eveSongLocked() (Song, bool) {
	l := []Song{}
	if s := a.st.Eve.Song; s != nil {
		l = append(l, *s)
	}
	for _, r := range ready {
		if r.ID == "r-nye" {
			for _, s := range r.Songs {
				if s.VID == eveVID {
					l = append(l, s)
				}
			}
			l = append(l, r.Songs...)
		}
	}
	for _, s := range l {
		if !a.eveBad[s.VID] {
			s.Key, s.By, s.ByID, s.From, s.Kar = randHex(6), "เพลงเที่ยงคืน", eveID, 0, 0
			return s, true
		}
	}
	return Song{}, false
}

// eveBrokeLocked คลิปเที่ยงคืนเล่นไม่ได้ เปลี่ยนเพลงทันที
func (a *App) eveBrokeLocked(code int) {
	vid := a.st.Now.VID
	a.eveBad[vid] = true
	if code == 100 || code == 101 || code == 150 {
		a.yt.markBad(vid)
	}
	if s, ok := a.eveSongLocked(); ok && len(a.eveBad) <= 4 {
		a.toastLocked("คลิปเพลงเที่ยงคืนเล่นไม่ได้ เปลี่ยนเป็น %s", s.Title)
		a.startLocked(s)
	} else if !a.st.Eve.Arm {
		at := a.st.Eve.At
		a.toastLocked("เปิดเพลงเที่ยงคืนไม่ได้ ตรวจอินเทอร์เน็ต")
		a.nextLocked()
		if a.st.Eve.Done == at {
			a.st.Eve.At = at // หน้าจอยังอวยพรต่อจนครบนาที
		}
	}
	a.changedLocked()
}

// eveStopLocked หยุดซ้อม หรือจบการฉลองก่อนเพลงจบ แล้วกลับไปเพลงเดิม
func (a *App) eveStopLocked() {
	e := &a.st.Eve
	at, was := e.At, e.Try
	if isEve(a.st.Now) {
		e.Arm = false
		a.nextLocked()
	}
	e.At, e.Arm, e.Live, e.Try, e.Show = 0, false, false, false, ""
	if !was {
		e.Done = at
	}
}

func (a *App) eveControl(do, text string, on bool) error {
	var song *Song
	if do == "eveSong" && text != "" {
		id := videoID(text)
		if vidRe.MatchString(text) { // เลือกจากรายการ
			id = text
		}
		if id == "" {
			return fail(400, "ลิงก์นี้ไม่ใช่คลิป YouTube")
		}
		for _, r := range ready { // ใช้ชื่อสั้นที่เตรียมไว้
			for i := range r.Songs {
				if r.Songs[i].VID == id && song == nil {
					s := r.Songs[i]
					song = &s
				}
			}
		}
		if song == nil {
			s, err := a.yt.video(id)
			if err != nil {
				return err
			}
			song = &plain([]Song{s})[0]
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	e := &a.st.Eve
	switch do {
	case "eveOn":
		if e.Off = !on; e.Off && (e.Arm || e.Live || e.Try) {
			a.eveStopLocked()
		}
	case "eveShow":
		e.Show = map[bool]string{true: "on", false: "off"}[on]
	case "eveSong":
		e.Song = song
	case "eveStop":
		a.eveStopLocked()
	case "eveTry":
		now := a.eveNowLocked()
		if t := newYear(now, e.Done); t != 0 && t-now.UnixMilli() < 180000 {
			return fail(409, "ใกล้เที่ยงคืนแล้ว ซ้อมไม่ทัน รอของจริงได้เลย")
		}
		if e.Try || e.Arm || e.Live {
			return fail(409, "กำลังนับถอยหลังอยู่")
		}
		e.Try, e.At, e.Show, a.st.Wheel = true, now.Add(eveTry).UnixMilli(), "", nil
	default:
		return fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	a.changedLocked()
	return nil
}

// ---------- เวลาจริงจากอินเทอร์เน็ต เผื่อนาฬิกาคอมเดินไม่ตรง

func sntp(host string) (time.Duration, error) {
	c, err := net.DialTimeout("udp", net.JoinHostPort(host, "123"), 3*time.Second)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	b := make([]byte, 48)
	b[0] = 0x23
	t0 := time.Now()
	if _, err = c.Write(b); err != nil {
		return 0, err
	}
	n, err := c.Read(b)
	t3 := time.Now()
	if err != nil {
		return 0, err
	}
	if n < 48 || b[1] == 0 || b[1] > 15 {
		return 0, fail(502, "คำตอบเวลาไม่ถูกต้อง")
	}
	at := func(i int) time.Time {
		s, f := binary.BigEndian.Uint32(b[i:]), binary.BigEndian.Uint32(b[i+4:])
		return time.Unix(int64(s)-2208988800, int64(f)*1e9>>32)
	}
	return (at(32).Sub(t0.Round(0)) + at(40).Sub(t3.Round(0))) / 2, nil
}

// netClock คืนค่าที่นาฬิกาคอมช้ากว่าเวลาจริง
func netClock() (time.Duration, bool) {
	for _, h := range []string{"time.google.com", "time.cloudflare.com", "pool.ntp.org"} {
		if d, err := sntp(h); err == nil {
			return d, true
		}
	}
	// เครือข่ายกันพอร์ตเวลา ใช้หัวข้อวันที่ของเว็บแทน ละเอียดแค่วินาที จึงเชื่อเมื่อผิดมากพอ
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	defer stop()
	r, _ := http.NewRequestWithContext(ctx, "HEAD", "https://api.github.com/", nil)
	t0 := time.Now()
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, false
	}
	defer res.Body.Close()
	t, err := http.ParseTime(res.Header.Get("Date"))
	if err != nil {
		return 0, false
	}
	d := t.Add(500 * time.Millisecond).Sub(t0.Add(time.Since(t0) / 2).Round(0))
	if d.Abs() < 2*time.Second {
		d = 0
	}
	return d, true
}

func (a *App) watchClock() {
	set := func(ms int64) {
		a.mu.Lock()
		if d := ms - a.st.Eve.Clock; d > 60 || d < -60 {
			a.st.Eve.Clock = ms
			a.changedLocked()
		}
		a.mu.Unlock()
	}
	if v, err := strconv.ParseInt(os.Getenv("KQ_CLOCK"), 10, 64); err == nil { // ชุดทดสอบจำลองข้ามเที่ยงคืน
		set(v)
		return
	}
	for {
		d, ok := netClock()
		if ok {
			set(d.Milliseconds())
			if d.Abs() > 2*time.Second {
				log.Println("นาฬิกาคอมไม่ตรง แก้ให้แล้วในโปรแกรม:", d.Round(time.Millisecond))
			}
			time.Sleep(20 * time.Minute)
		} else {
			time.Sleep(2 * time.Minute)
		}
	}
}
