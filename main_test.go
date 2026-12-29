package main

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]string{
		"https://youtu.be/dQw4w9WgXcQ?si=a": "dQw4w9WgXcQ", "https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=RD": "dQw4w9WgXcQ",
		"m.youtube.com/shorts/dQw4w9WgXcQ": "dQw4w9WgXcQ", "https://music.youtube.com/watch?v=dQw4w9WgXcQ": "dQw4w9WgXcQ",
		"https://evil.com/watch?v=dQw4w9WgXcQ&x=youtu": "", "เพลง youtube": "",
	} {
		if got := videoID(in); got != want {
			t.Errorf("%q = %q", in, got)
		}
	}
	if parseDur("PT1H2M3S") != 3723 || parseDur("P0D") != 0 {
		t.Error("dur")
	}
	l := parseLRC("[00:12.50][01:02.00]ร้อง <00:12.60>เพลง\n[ti:x]\n[00:05.00]แรก")
	if len(l) != 3 || l[0].Text != "แรก" || l[2].T != 62 || l[1].Text != "ร้อง เพลง" {
		t.Errorf("%v", l)
	}
}

func TestLyricsMatch(t *testing.T) {
	th := "[00:10.00]คืนนี้เพลงยังไม่จบ\n[00:15.00]ไฟทุกดวงยังรอเธออยู่\n[00:20.00]ขยับเข้ามาใกล้\n[00:25.00]ร้องให้ดังกว่านี้\n[00:30.00]พรุ่งนี้ค่อยว่ากัน\n[00:35.00]ยกแก้วแล้วยิ้ม\n[00:40.00]ลมพัดเบาเบา"
	ro := "[00:10.00]kheun ni\n[00:15.00]fai thuk\n[00:20.00]khayap\n[00:25.00]rong hai\n[00:30.00]phrung ni\n[00:35.00]yok kaeo\n[00:40.00]lom phat"
	f := func(id int, n, a string, d int, raw string) Found {
		return Found{ID: id, Name: n, Artist: a, Dur: d, Synced: true, Raw: raw}
	}
	for _, c := range []struct {
		why  string
		s    Song
		in   []Found
		want int
	}{
		{"ชื่อซ้ำคนละวง เลือกวงที่ถูก", Song{Title: "BLACKSAMPLE - ไม่ได้ตั้งใจ (Without Reason) (Official Video)", Channel: "BLACKSAMPLE", Dur: 237}, []Found{f(1, "ไม่ได้ตั้งใจ", "วงอื่น", 200, th), f(2, "ไม่ได้ตั้งใจ (Without Reason)", "BLACKSAMPLE", 236, th)}, 2},
		{"ชื่ออังกฤษในวงเล็บ", Song{Title: "BLACKSAMPLE - ไม่ได้ตั้งใจ (Without Reason) (Official Video)", Channel: "BLACKSAMPLE", Dur: 237}, []Found{f(3, "Without Reason", "BLACKSAMPLE", 237, th)}, 3},
		{"เนื้อคาราโอเกะอังกฤษแพ้เนื้อไทย", Song{Title: "ทะเลข้างบ้าน - น้ำฝน ริมเล", Channel: "น้ำฝน ริมเล", Dur: 245}, []Found{f(4, "ทะเลข้างบ้าน", "น้ำฝน ริมเล", 245, ro), f(5, "ทะเลข้างบ้าน", "น้ำฝน ริมเล", 243, th)}, 5},
		{"เลือกความยาวที่ตรงกับคลิป", Song{Title: "ทะเลข้างบ้าน - น้ำฝน ริมเล", Channel: "ค่ายเพลงใหญ่", Dur: 245}, []Found{f(6, "ทะเลข้างบ้าน", "น้ำฝน ริมเล", 280, th), f(7, "ทะเลข้างบ้าน", "น้ำฝน ริมเล", 246, th)}, 7},
		{"คนละเพลงต้องไม่ใช้", Song{Title: "ทะเลข้างบ้าน - น้ำฝน ริมเล", Channel: "น้ำฝน ริมเล", Dur: 245}, []Found{f(8, "ทะเล", "คนอื่น", 245, th), f(9, "ทะเลข้างบ้าน", "คนอื่น", 180, th), f(10, "เพลงอื่น", "น้ำฝน ริมเล", 245, th)}, 0},
		{"สระแอพิมพ์สองแบบ", Song{Title: "เเสงสุดซอย - วงตัวอย่าง", Channel: "วงตัวอย่าง", Dur: 200}, []Found{f(11, "แสงสุดซอย", "วงตัวอย่าง", 200, th)}, 11},
		{"คลิปคาราโอเกะ", Song{Title: "ทะเลข้างบ้าน - น้ำฝน ริมเล คาราโอเกะ", Channel: "ร้องตาม", Dur: 246, Kara: true}, []Found{f(12, "ทะเลข้างบ้าน", "น้ำฝน ริมเล", 245, th)}, 12},
	} {
		l, sure := rankLyrics(c.in, c.s)
		got := 0
		if sure > 0 {
			got = l[0].ID
		}
		if got != c.want {
			t.Errorf("%s: ได้ %d ต้องเป็น %d", c.why, got, c.want)
		}
	}
}

func TestSingles(t *testing.T) {
	for _, c := range []struct {
		title string
		dur   int
		mix   bool
	}{
		{"รวมเพลงเพราะ ฟังสบาย", 300, true}, {"เพลงฮิต 20 เพลง ต่อเนื่อง", 4200, true}, {"Artist - Full Album", 2400, true}, {"เพลงเศร้า 1 ชั่วโมง", 3600, true},
		{"เพลงไทย Playlist 2026", 500, true}, {"รวม 10 เพลงดัง", 1500, true}, {"MEDLEY สามช่า", 560, true},
		{"คืนนี้ยังไม่กลับ - วงดาดฟ้า [Official MV]", 222, false}, {"รวมใจ - วงตัวอย่าง", 240, false}, {"เพลงสุดท้าย - ใครสักคน", 260, false}, {"Remix สนุก - DJ ตัวอย่าง", 210, false}, {"เพลงยาว - วงร็อก (Live)", 540, false},
	} {
		if got := isMix(Song{Title: c.title, Dur: c.dur}); got != c.mix {
			t.Errorf("%s (%d) = %v", c.title, c.dur, got)
		}
	}
	l := tidy([]Song{{Title: "ไฟกระพริบ REACTION", Channel: "คนรีวิว", Cat: "24"}, {Title: "ไฟกระพริบ cover", Channel: "ใครไม่รู้", Cat: "10"}, {Title: "ไฟกระพริบ - โซดาซ่า", Channel: "โซดาซ่า Official", Cat: "10"}}, "ไฟกระพริบ")
	if l[0].Channel != "โซดาซ่า Official" || l[2].Cat != "24" {
		t.Errorf("%v", l)
	}
}

// บันทึกไฟล์ระหว่างที่เพลงกำลังถูกแก้ค่า รันด้วย -race จึงเห็นผล
func TestSaveWhilePlaying(t *testing.T) {
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.st.Now = &Song{VID: "demoSong000", Title: "x"}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 300 {
			a.mu.Lock()
			a.st.Now.Dur = i
			a.mu.Unlock()
		}
	}()
	for range 30 {
		a.save()
	}
	<-done
}
