package main

import (
	"crypto/rand"
	"math/big"
	"sort"
	"strings"
	"time"
)

// วงล้อปาร์ตี้: เครื่องหลักเป็นคนสุ่ม จอทีวีและหน้าควบคุมแค่หมุนไปหยุดตรงผลนั้น

type WheelItem struct {
	T   string `json:"t"`
	K   string `json:"k"` // drink, cash, game
	Off bool   `json:"off"`
}

type WheelCfg struct {
	Names []WheelItem // ชื่อที่พิมพ์เอง
	Skip  []string    // แขกที่พักไว้ ไม่เอาขึ้นวงล้อ
	Items []WheelItem
	Set   bool     // เจ้าของงานเคยแก้รายการแล้ว
	Once  bool     // ไม่ซ้ำคนเดิมจนครบ
	Out   []string // คนที่ออกไปแล้วในรอบนี้
}

// Wheel คือวงล้อที่อยู่บนจอตอนนี้
type Wheel struct {
	ID    string   `json:"id"`
	Kind  string   `json:"kind"` // who, what
	List  []string `json:"list"`
	Kinds []string `json:"kinds,omitempty"`
	Pick  int      `json:"pick"`
	Turn  float64  `json:"turn"` // หยุดตรงไหนของช่อง 0-1
	Dur   int      `json:"dur"`  // มิลลิวินาที
	Who   string   `json:"who,omitempty"`
	More  bool     `json:"more,omitempty"` // ต่อด้วยวงล้อรางวัล
	at    time.Time
}

const (
	wheelSpin = 7 * time.Second
	wheelRest = 3500 * time.Millisecond // เว้นให้ดูชื่อก่อนหมุนรางวัลต่อ
	wheelKeep = 40 * time.Second        // หมุนเสร็จแล้วค้างไว้เท่านี้ก่อนกลับหน้าปกติ
	wheelMax  = 60
)

// จังหวะรอ ชุดทดสอบย่อได้
var wheelPace = 1.0

func wheelWait(d time.Duration) time.Duration { return time.Duration(float64(d) * wheelPace) }

func wheelItems() []WheelItem {
	return []WheelItem{
		{T: "1 ช็อต", K: "drink"}, {T: "20 บาท", K: "cash"}, {T: "เต้น 15 วินาที", K: "game"}, {T: "5 บาท", K: "cash"},
		{T: "2 ช็อต", K: "drink"}, {T: "ร้องท่อนฮุคหนึ่งเพลง", K: "game"}, {T: "1 บาท", K: "cash"}, {T: "ชนแก้วกับทุกคน", K: "game"},
		{T: "100 บาท", K: "cash"}, {T: "ใบ้คำให้เพื่อนทาย", K: "game"}, {T: "10 บาท", K: "cash"}, {T: "รอดตัว", K: "game"},
		{T: "เลือกเพลงถัดไป", K: "game"}, {T: "อวยพรปีใหม่คนข้าง ๆ", K: "game"}, {T: "เป่ายิ้งฉุบกับคนซ้ายมือ", K: "game"}, {T: "ถ่ายรูปท่าตลกกับเพื่อน", K: "game"},
	}
}

func wheelKind(t string) string {
	switch l := strings.ToLower(t); {
	case strings.Contains(l, "ช็อต") || strings.Contains(l, "ช้อต") || strings.Contains(l, "shot") || strings.Contains(l, "ดื่ม"):
		return "drink"
	case strings.Contains(l, "บาท") || strings.Contains(l, "฿"):
		return "cash"
	}
	return "game"
}

func pickN(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err)
	}
	return int(v.Int64())
}

func hasText(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func dropText(l []string, s string) []string {
	out := []string{}
	for _, x := range l {
		if x != s {
			out = append(out, x)
		}
	}
	return out
}

type wheelName struct {
	T     string `json:"t"`
	Guest bool   `json:"guest"`
	Off   bool   `json:"off"`
	Out   bool   `json:"out"`
}

// wheelNamesLocked รวมแขกที่เข้าห้องวันนี้กับชื่อที่พิมพ์เอง ชื่อซ้ำนับครั้งเดียว
func (a *App) wheelNamesLocked() []wheelName {
	w, l, seen := &a.cfg.Wheel, []wheelName{}, map[string]bool{}
	g := []string{}
	for _, x := range a.cfg.Guests {
		if x.Name != "" && !x.Blocked && time.Since(x.Seen) < 14*time.Hour {
			g = append(g, x.Name)
		}
	}
	sort.Strings(g)
	for _, n := range g {
		if !seen[n] {
			seen[n] = true
			l = append(l, wheelName{n, true, hasText(w.Skip, n), hasText(w.Out, n)})
		}
	}
	for _, x := range w.Names {
		if !seen[x.T] {
			seen[x.T] = true
			l = append(l, wheelName{x.T, false, x.Off, hasText(w.Out, x.T)})
		}
	}
	return l
}

func (a *App) wheelViewLocked() any {
	w := &a.cfg.Wheel
	if !w.Set {
		w.Items = wheelItems()
	}
	return map[string]any{"names": a.wheelNamesLocked(), "items": w.Items, "once": w.Once, "out": len(w.Out)}
}

// wheelBlockedLocked เที่ยงคืนสำคัญกว่าเสมอ
func (a *App) wheelBlockedLocked() bool {
	e := &a.st.Eve
	if e.Try || e.Arm || e.Live {
		return true
	}
	now := a.eveNowLocked().UnixMilli()
	return !e.Off && e.At != 0 && now > e.At-120000 && now < e.At+60000
}

func (a *App) wheelSpinLocked(kind, who string, more bool) error {
	if a.wheelBlockedLocked() {
		return fail(409, "ใกล้นับถอยหลังแล้ว หมุนต่อได้หลังเที่ยงคืน")
	}
	c, w := &a.cfg.Wheel, &Wheel{ID: randHex(5), Kind: kind, Who: who, More: more, Dur: int(wheelSpin.Milliseconds()), at: time.Now()}
	if kind == "who" {
		all := []string{}
		for _, n := range a.wheelNamesLocked() {
			if !n.Off {
				all = append(all, n.T)
				if !c.Once || !n.Out {
					w.List = append(w.List, n.T)
				}
			}
		}
		if len(all) < 2 {
			return fail(400, "ใส่ชื่ออย่างน้อย 2 คนก่อน")
		}
		if len(w.List) == 0 { // ครบทุกคนแล้ว เริ่มรอบใหม่
			c.Out, w.List = nil, all
		}
	} else {
		a.wheelViewLocked()
		for _, x := range c.Items {
			if !x.Off {
				w.List, w.Kinds = append(w.List, x.T), append(w.Kinds, x.K)
			}
		}
		if len(w.List) < 2 {
			return fail(400, "เปิดรางวัลหรือเกมอย่างน้อย 2 อย่างก่อน")
		}
	}
	w.Pick, w.Turn = pickN(len(w.List)), .12+float64(pickN(1000))/1000*.76
	if kind == "who" && c.Once {
		c.Out = append(c.Out, w.List[w.Pick])
	}
	a.st.Wheel = w
	time.AfterFunc(wheelWait(wheelSpin+wheelRest), func() { a.wheelNext(w) })
	a.changedLocked()
	return nil
}

// wheelNext หมุนรางวัลต่อให้คนที่ได้ หรือค้างผลไว้แล้วกลับหน้าปกติเอง
func (a *App) wheelNext(w *Wheel) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st.Wheel == nil || a.st.Wheel.ID != w.ID {
		return
	}
	if w.More {
		if a.wheelSpinLocked("what", w.List[w.Pick], false) != nil {
			a.wheelCloseLocked()
		}
		return
	}
	time.AfterFunc(wheelWait(wheelKeep), func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.st.Wheel != nil && a.st.Wheel.ID == w.ID {
			a.wheelCloseLocked()
		}
	})
}

func (a *App) wheelCloseLocked() {
	if a.st.Wheel != nil {
		a.st.Wheel = nil
		a.changedLocked()
	}
}

func (a *App) wheelGet(*ctx) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.wheelViewLocked(), nil
}

func (a *App) wheelSet(c *ctx) (any, error) {
	var in struct {
		Do   string
		Text string
		On   bool
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	w := &a.cfg.Wheel
	a.wheelViewLocked()
	find := func(l []WheelItem, t string) int {
		for i := range l {
			if l[i].T == t {
				return i
			}
		}
		return -1
	}
	lines := func(n int) []string {
		out := []string{}
		for _, s := range strings.FieldsFunc(in.Text, func(r rune) bool { return r == '\n' || r == ',' || r == '\t' }) {
			if s = cleanText(s, n); s != "" && !hasText(out, s) {
				out = append(out, s)
			}
		}
		return out
	}
	switch in.Do {
	case "spin":
		if x := a.st.Wheel; x != nil && time.Since(x.at) < wheelWait(wheelSpin) {
			return nil, fail(409, "วงล้อกำลังหมุนอยู่")
		}
		if err := a.wheelSpinLocked(map[bool]string{true: "what", false: "who"}[in.Text == "what"], "", in.Text == "both"); err != nil {
			return nil, err
		}
	case "close":
		a.wheelCloseLocked()
	case "addName":
		l := lines(24)
		if len(l) == 0 {
			return nil, fail(400, "พิมพ์ชื่อก่อน")
		}
		for _, s := range l {
			w.Skip = dropText(w.Skip, s)
			if i := find(w.Names, s); i >= 0 {
				w.Names[i].Off = false
			} else if len(w.Names) >= wheelMax {
				return nil, fail(400, "ใส่ชื่อได้ไม่เกิน 60 คน")
			} else {
				w.Names = append(w.Names, WheelItem{T: s})
			}
		}
	case "delName":
		if i := find(w.Names, in.Text); i >= 0 {
			w.Names = append(w.Names[:i:i], w.Names[i+1:]...)
		}
	case "name": // เปิดหรือพักชื่อ แขกในห้องกับชื่อที่พิมพ์เองใช้ปุ่มเดียวกัน
		if w.Skip = dropText(w.Skip, in.Text); !in.On {
			w.Skip = append(w.Skip, in.Text)
		}
		if i := find(w.Names, in.Text); i >= 0 {
			w.Names[i].Off = !in.On
		}
	case "once":
		w.Once, w.Out = in.On, nil
	case "again":
		w.Out = nil
	case "addItem":
		l := lines(40)
		if len(l) == 0 {
			return nil, fail(400, "พิมพ์รางวัลหรือเกมก่อน")
		}
		for _, s := range l {
			if i := find(w.Items, s); i >= 0 {
				w.Items[i].Off = false
			} else if len(w.Items) >= 40 {
				return nil, fail(400, "ใส่ได้ไม่เกิน 40 อย่าง")
			} else {
				w.Items = append(w.Items, WheelItem{T: s, K: wheelKind(s)})
			}
		}
		w.Set = true
	case "delItem":
		if i := find(w.Items, in.Text); i >= 0 {
			w.Items, w.Set = append(w.Items[:i:i], w.Items[i+1:]...), true
		}
	case "item":
		if i := find(w.Items, in.Text); i >= 0 {
			w.Items[i].Off, w.Set = !in.On, true
		}
	case "resetItems":
		w.Set = false
	default:
		return nil, fail(400, "ไม่รู้จักคำสั่งนี้")
	}
	a.changedLocked()
	return a.wheelViewLocked(), nil
}
