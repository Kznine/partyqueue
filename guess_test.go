package main

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestGuessTimes(t *testing.T) {
	st, l := parseText("[Verse 1]\nท่อนแรกของเพลง\nท่อนที่สองยาวกว่าท่อนแรกมาก ๆ\n\nท่อนฮุก\nฮุกแรกมาแล้ว\nฮุกสอง\n(oh oh oh)")
	if st != "plain" || len(l) != 7 || !l[3].Gap || l[4].Gap {
		t.Fatal(st, l)
	}
	g := guessTimes(l, 200, nil)
	if len(g) != 5 || g[0].K != 1 || g[2].K != 4 || g[0].T != 10 {
		t.Fatal(g)
	}
	up := func(g []GuessLine) {
		t.Helper()
		for i, x := range g {
			if math.IsNaN(x.T) || x.T < 0 || i > 0 && x.T <= g[i-1].T {
				t.Error("เวลาต้องเรียงกัน", g)
			}
		}
	}
	up(g)
	g = guessTimes(l, 200, map[int]float64{1: 40, 5: 120})
	if g[0].T != 40 || g[3].T != 120 {
		t.Error("ท่อนที่แตะต้องตรง", g)
	}
	up(g)
	up(guessTimes(l, 200, map[int]float64{6: 3}))
	up(guessTimes(l, 200, map[int]float64{6: 199}))
	up(guessTimes(l, 0, nil))
	if guessTimes([]Line{{Text: "[intro]"}}, 100, nil) == nil {
		t.Error("ต้องไม่เป็น null")
	}
	m := addTap(map[int]float64{2: 30, 5: 60, 9: 100}, 6, 50) // แตะใหม่ขัดกับท่อน 5 ที่ 60 วินาที
	if _, ok := m[5]; ok || len(m) != 3 {
		t.Error(m)
	}
}

// วัดกับเพลงจริงที่มีเวลาร้องกำกับ: KQ_SONGS=ไฟล์ที่เตรียมจาก JamendoLyrics (ไม่เก็บไว้ในที่เก็บโค้ด)
func TestGuessReal(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("KQ_SONGS"))
	if err != nil {
		t.Skip()
	}
	var songs []struct {
		D      float64
		St, En []float64
		Lines  []Line
	}
	if err := json.Unmarshal(b, &songs); err != nil {
		t.Fatal(err)
	}
	at := func(l []float64, p float64) int {
		k := -1
		for k+1 < len(l) && l[k+1] <= p {
			k++
		}
		return k
	}
	for _, mode := range []int{99, 3, 2} { // คนแตะเมื่อเนื้อห่างเกินกี่ท่อนนานหกวินาที
		sum, taps := [3]float64{}, 0
		for _, s := range songs {
			tp := map[int]float64{}
			get := func() (o []float64) {
				for _, g := range guessTimes(s.Lines, s.D, tp) {
					o = append(o, g.T)
				}
				return
			}
			ts, n, bad, c := get(), 0.0, 0, [3]float64{}
			for p := s.St[0]; p < s.En[len(s.En)-1]; p += .25 {
				a := at(s.St, p)
				d := int(math.Abs(float64(a - at(ts, p))))
				n++
				for k := range 3 {
					if d <= k {
						c[k]++
					}
				}
				if bad++; d < mode {
					bad = 0
				}
				if bad >= 24 {
					tp, bad = addTap(tp, a, s.St[a]+.4), 0
					ts = get()
					taps++
				}
			}
			for k := range 3 {
				sum[k] += c[k] / n / float64(len(songs))
			}
		}
		t.Logf("แตะเมื่อห่าง %d ท่อน: ตรงท่อน %.2f ห่างไม่เกินหนึ่ง %.2f ห่างไม่เกินสอง %.2f แตะเฉลี่ย %.1f ครั้ง", mode, sum[0], sum[1], sum[2], float64(taps)/float64(len(songs)))
		if mode == 99 && sum[2] < .6 || mode == 3 && sum[2] < .82 {
			t.Error("แม่นน้อยลง")
		}
	}
}
