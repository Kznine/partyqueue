package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func gmm(vid, title string) Song {
	return Song{VID: vid, Title: title, Channel: "GMM GRAMMY OFFICIAL", Dur: 220, Cat: "10", Views: 1000000, Genre: []string{"Pop_music"}}
}

func TestWhoSings(t *testing.T) {
	for _, c := range []struct{ title, ch, want string }{
		{"คู่กัด - เบิร์ด ธงไชย 【OFFICIAL MV】", "GMM GRAMMY OFFICIAL", "เบิร์ด ธงไชย"},
		{"มาทำไม - เบิร์ด ธงไชย, จินตหรา พูนลาภ 【OFFICIAL MV】", "GMM GRAMMY OFFICIAL", "เบิร์ด ธงไชย|จินตหรา พูนลาภ"},
		{"TATTOO COLOUR - ขาหมู [Official Music Video]", "SMALLROOM", "Tattoo Colour"},
		{"YEW - ประตูใจ [Official MV]", "SMALLROOM", "YEW"},
		{"บังอรเอาแต่นอน - อัสนี & วสันต์【OFFICIAL MV】", "GMM GRAMMY OFFICIAL", "อัสนี-วสันต์"},
		{"แพ้ทาง - LABANOON「Official MV」", "Genierock", "LABANOON"},
		{"ABBA - Dancing Queen (Official Music Video)", "AbbaVEVO", "ABBA"},
		{"Taylor Swift - Shake It Off", "Taylor Swift", "Taylor Swift"},
		{"คืนนี้ยังไม่กลับ - วงดาดฟ้า [Official MV]", "ดาดฟ้า Official", "วงดาดฟ้า"},
		{"แสงสุดท้าย", "bodyslam - Topic", "bodyslam"},
		{"เพลงอะไรสักอย่าง", "GMM GRAMMY OFFICIAL", ""},
	} {
		if got := strings.Join(whoSings(Song{Title: c.title, Channel: c.ch}), "|"); got != c.want {
			t.Errorf("%s (%s) = %q", c.title, c.ch, got)
		}
	}
	a, b := gmm("a", "คู่กัด - เบิร์ด ธงไชย 【OFFICIAL MV】"), gmm("b", "บูมเมอแรง - เบิร์ด ธงไชย【OFFICIAL MV】")
	if sameSong(a, b) || sameSong(b, a) {
		t.Error("ศิลปินเดียวกันคนละเพลง ไม่ใช่เพลงซ้ำ")
	}
	if !sameSong(a, Song{VID: "c", Title: "คาราโอเกะ คู่กัด (Koo-Gud) - เบิร์ด ธงไชย", Channel: "GMM Karaoke", Kara: true}) {
		t.Error("เพลงเดียวกันคนละคลิป")
	}
}

func TestFind(t *testing.T) {
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	y := a.yt
	y.songs["xxxxxxxxxxx"] = cached{At: time.Now(), Songs: []Song{{VID: "xxxxxxxxxxx", Title: "หมุนไปกับฉัน - โซดาซ่า", Channel: "โซดาซ่า Official", Dur: 198}}}
	for _, c := range []struct{ q, title, fix, who string }{
		{"คู่กัด", "คู่กัด", "", ""}, {"คูกัด", "คู่กัด", "", ""}, {"คู่กัดเบิร์ด", "คู่กัด", "", ""}, {"เบิร์ด คู่กัด", "คู่กัด", "", ""},
		{"โลโซ", "", "", "LOSO"}, {"loso", "", "", "LOSO"}, {"บอดี้สแลม", "แสงสุดท้าย", "", "bodyslam"}, {"โลโซ ซมซาน", "ซมซาน", "", ""},
		{"สนหน", "", "loso", "LOSO"}, {"8^jdyf", "คู่กัด", "คู่กัด", ""}, {"dancing qeen", "Dancing Queen", "", ""}, {"danceing queen", "Dancing Queen", "", ""},
		{"ขอใจเธอแลกเบอโทร", "ขอใจเธอแลกเบอร์โทร", "", ""}, {"ปีใหม่", "", "", ""}, {"แพ้ทาง", "แพ้ทาง", "", ""}, {"เชือกวิเสด", "เชือกวิเศษ", "", ""},
		{"หมุนไปกับฉัน", "หมุนไปกับฉัน - โซดาซ่า", "", ""}, {"คาราโอเกะ คู่กัด", "คู่กัด", "", ""},
	} {
		r := y.find(c.q, nil, 24)
		if len(r.Songs) == 0 {
			t.Errorf("%s: ไม่เจอ", c.q)
			continue
		}
		if c.title != "" && r.Songs[0].Title != c.title || r.Fix != c.fix || c.who != "" && (len(r.People) == 0 || r.People[0].Name != c.who) {
			t.Errorf("%s: ได้ %q แก้เป็น %q ศิลปิน %v", c.q, r.Songs[0].Title, r.Fix, r.People)
		}
	}
	if r := y.find("คาราโอเกะ คู่กัด", nil, 9); !r.Songs[0].Kara {
		t.Error("ขอคาราโอเกะต้องได้คาราโอเกะ")
	}
	for _, q := range []string{"zzqxw", "กขคฆงจฉ", "..", ""} {
		if r := y.find(q, nil, 9); len(r.Songs) != 0 {
			t.Errorf("%q ไม่ควรเจอ: %v", q, r.Songs[0].Title)
		}
	}
	for i := range 4000 { // เครื่องที่ใช้มานาน ต้องยังทันพิมพ์
		id := "v" + strings.Repeat("0", 6) + string(rune('A'+i%26)) + string(rune('a'+i/26%26)) + string(rune('a'+i/676%26)) + "x"
		y.songs[id] = cached{At: time.Now(), Songs: []Song{gmm(id, "เพลงทดสอบ "+id+" - วงทดสอบ "+id[8:])}}
	}
	y.find("คู่กัด", nil, 24)
	at := time.Now()
	y.find("คู่กัดเบิด", nil, 24)
	if d := time.Since(at); d > 300*time.Millisecond {
		t.Error("ช้าไป", d)
	} else {
		t.Log("4,000 เพลง ใช้เวลา", d)
	}
}

func TestSameAsk(t *testing.T) {
	a, _ := newApp(t.TempDir())
	a.yt.cache[norm("เบิร์ด ธงไชย official mv")] = cached{At: time.Now(), Songs: []Song{}}
	for q, want := range map[string]bool{"เบิร์ด ธงไชย": true, "ธงไชย เบิร์ด MV": true, "เบิรด ธงไชย": true, "เบิร์ด ธงไชย คาราโอเกะ": false, "เบิร์ด": false, "เพลง": false} {
		if _, ok := a.yt.cachedAskLocked(q); ok != want {
			t.Error(q, ok)
		}
	}
}

func TestRecommend(t *testing.T) {
	a, _ := newApp(t.TempDir())
	y := a.yt
	for _, s := range []Song{gmm("g1", "คู่กัด - เบิร์ด ธงไชย 【OFFICIAL MV】"), gmm("g2", "ต่อเวลา - เบิร์ด ธงไชย【OFFICIAL MV】"), gmm("g3", "เพลงใครไม่รู้ - นักร้องใหม่ 【OFFICIAL MV】"),
		gmm("g4", "ฝากไว้ - เบิร์ด ธงไชย【OFFICIAL MV】"), gmm("g5", "เงียบ ๆ คนเดียว - เบิร์ด ธงไชย【OFFICIAL MV】")} {
		y.songs[s.VID] = cached{At: time.Now(), Songs: []Song{s}}
	}
	now := y.songs["g1"].Songs[0]
	a.st.Now = &now
	r := y.home("").(map[string]any)["picks"].([]Pick)
	if len(r) < 4 || !strings.Contains(r[0].Why, "เบิร์ด") {
		t.Fatalf("%v", r)
	}
	n := 0
	for _, p := range r {
		if p.VID == "g1" || p.VID == "g3" && p.Why == "ศิลปินเดียวกัน" {
			t.Error("ไม่ควรแนะนำ", p.Title, p.Why)
		}
		if whoKeys(p.Song)[fold("เบิร์ด ธงไชย")] {
			n++
		}
	}
	if n == 0 || n > 2 {
		t.Error("ศิลปินเดียวไม่เกินสองเพลงต่อแถว", n)
	}
	// ข้ามบ่อยแล้วต้องตกอันดับ
	at := func(id string) int {
		for i, p := range y.rank(autoSeed{by: "mix", now: now, seeds: []Song{now}, recent: []Song{now}}) {
			if p.song.VID == id {
				return i
			}
		}
		return 99
	}
	was := at("g2")
	a.cfg.Plays["g2"] = &Play{Song: y.songs["g2"].Songs[0], Skips: 3}
	if got := at("g2"); was > 3 || got <= was || got < 3 {
		t.Error("ข้ามแล้วยังนำอยู่", was, got)
	}
	// แถวของแต่ละคน
	for i, s := range a.yt.byArtist("LABANOON")[:2] {
		s.Key, s.ByID = string(rune('a'+i)), "คนนี้"
		a.st.Queue = append(a.st.Queue, s)
	}
	you := y.home("คนนี้").(map[string]any)["you"].([]Pick)
	if len(you) < 3 {
		t.Errorf("สำหรับคุณ %v", you)
	}
	if x := y.home("คนอื่น").(map[string]any)["you"].([]Pick); len(x) != 0 {
		t.Error("คนที่ยังไม่เพิ่มเพลงไม่ต้องมีแถวนี้")
	}
}

func (y *YT) byArtist(n string) []Song {
	l := []Song{}
	for _, r := range ready {
		for _, s := range r.Songs {
			if s.Channel == n && !s.Kara {
				l = append(l, s)
			}
		}
	}
	return l
}

func TestSkips(t *testing.T) {
	a, _ := newApp(t.TempDir())
	play := func(at float64, skip bool) *Play {
		s := gmm("g9", "ต่อเวลา - เบิร์ด ธงไชย")
		a.st.Now, a.pos, a.posAt, a.skipping = &s, at, time.Now().Add(-time.Minute), skip
		a.nextLocked()
		a.skipping = false
		return a.cfg.Plays["g9"]
	}
	if p := play(20, true); p.Skips != 1 || p.Count != 0 {
		t.Error("ข้ามตั้งแต่ต้น", *p)
	}
	if p := play(200, true); p.Skips != 1 || p.Count != 1 {
		t.Error("ข้ามท้ายเพลงนับว่าฟัง", *p)
	}
	if p := play(20, false); p.Skips != 1 || p.Count != 2 {
		t.Error("จบเองไม่ใช่ข้าม", *p)
	}
}

func TestOpening(t *testing.T) {
	a, _ := newApp(t.TempDir())
	if l := a.yt.opening(time.Date(2026, 12, 29, 20, 0, 0, 0, time.Local), nil); len(l) != 12 || l[0].Why != "เพลงปีใหม่" {
		t.Error("เปิดงานช่วงปีใหม่", len(l))
	}
	if l := a.yt.opening(time.Date(2026, 6, 1, 20, 0, 0, 0, time.Local), nil); len(l) != 12 || l[0].Why == "เพลงปีใหม่" {
		t.Error("เปิดงานวันธรรมดา", len(l))
	}
	if l := a.yt.home("host").(map[string]any)["picks"].([]Pick); len(l) != 12 {
		t.Error("ยังไม่มีเพลงก็ต้องมีคำแนะนำ")
	}
}

func BenchmarkHome(b *testing.B) {
	a, _ := newApp(b.TempDir())
	y := a.yt
	for i := range 4000 {
		id := "v" + strings.Repeat("0", 6) + string(rune('A'+i%26)) + string(rune('a'+i/26%26)) + string(rune('a'+i/676%26)) + "x"
		y.songs[id] = cached{At: time.Now(), Songs: []Song{gmm(id, "เพลงทดสอบ "+id+" - วงทดสอบ "+id[8:])}}
	}
	n := gmm("g1", "คู่กัด - เบิร์ด ธงไชย")
	a.st.Now = &n
	b.ResetTimer()
	for range b.N {
		y.home("host")
	}
}

func TestJennie(t *testing.T) {
	a, _ := newApp(t.TempDir())
	y := a.yt
	for _, q := range []string{"เจนนี่", "jennie", "เจนนี"} {
		n := 0
		for _, s := range y.find(q, nil, 24).Songs {
			if slices.Contains(whoSings(s), "JENNIE") {
				n++
			}
		}
		if n < 7 {
			t.Errorf("ค้น %s ได้เพลงของ JENNIE %d เพลง", q, n)
		}
	}
}
