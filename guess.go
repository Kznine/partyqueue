package main

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// เนื้อที่ไม่มีเวลากำกับ: กะเวลาเริ่มของทุกท่อนจากความยาวเพลง ความยาวท่อน และบรรทัดว่างระหว่างท่อน
// แตะท่อนที่กำลังร้องหนึ่งครั้ง เนื้อเลื่อนให้ตรงและจำจุดนั้นไว้กับเพลง
// ค่าคงที่วัดกับ JamendoLyrics 79 เพลงที่มีเวลาร้องจริง (ดู HANDOFF.md)

var labelLine = regexp.MustCompile(`(?i)^\s*(\[.*\]|\(?\s*(intro|verse|pre-?chorus|chorus|hook|bridge|solo|outro|instrumental|interlude|ดนตรี|โซโล่?|ท่อนฮุก|ท่อนแยก|อินโทร|เอาท์โทร)\s*[\d:.*]*\s*\)?)\s*$`)

type GuessLine struct {
	T    float64 `json:"t"`
	Text string  `json:"text"`
	K    int     `json:"k"` // ลำดับในเนื้อที่เก็บไว้
}

// guessTimes คืนเฉพาะบรรทัดที่ร้อง taps คือ ลำดับท่อน -> วินาทีที่เริ่มร้อง
func guessTimes(lines []Line, dur float64, taps map[int]float64) []GuessLine {
	if dur < 20 {
		dur = 240
	}
	out, pos, at, gap := []GuessLine{}, []float64{}, 0.0, false
	for k, l := range lines {
		gap = gap || l.Gap
		if strings.TrimSpace(l.Text) == "" || labelLine.MatchString(l.Text) {
			gap = true
			continue
		}
		if gap && len(out) > 0 {
			at += 8
		}
		gap = false
		out, pos = append(out, GuessLine{Text: l.Text, K: k}), append(pos, at)
		n := 0
		for _, r := range l.Text {
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				n++
			}
		}
		at += 15 + float64(max(1, n))
	}
	if len(out) == 0 {
		return out
	}
	x, y, last := []float64{}, []float64{}, 0
	for i, l := range out {
		if t, ok := taps[l.K]; ok {
			x, y, last = append(x, pos[i]), append(y, t), i
		}
	}
	if len(x) == 0 {
		x, y = []float64{0}, []float64{min(25, dur*.05)}
	}
	end := max(y[len(y)-1]+float64(len(out)-last)*1.2, dur-min(20, dur*.03))
	x, y = append(x, at), append(y, end)
	speed := (end - y[0]) / (at - x[0])
	j := 0
	for i := range out {
		if pos[i] < x[0] {
			// ก่อนจุดแรกที่แตะ ต้องไม่ซ้อนกันที่วินาทีศูนย์
			out[i].T = max(y[0]-(x[0]-pos[i])*speed, y[0]*pos[i]/x[0])
			continue
		}
		for j < len(x)-2 && pos[i] >= x[j+1] {
			j++
		}
		out[i].T = y[j] + (y[j+1]-y[j])*(pos[i]-x[j])/(x[j+1]-x[j])
	}
	for i := range out {
		out[i].T = math.Round(out[i].T*100) / 100
	}
	return out
}

// addTap เก็บจุดใหม่ และทิ้งจุดเก่าที่ขัดกัน เพราะคนที่แตะล่าสุดได้ยินเพลงอยู่
func addTap(taps map[int]float64, k int, t float64) map[int]float64 {
	out := map[int]float64{k: t}
	for i, x := range taps {
		if i < k && x < t-.4*float64(k-i) || i > k && x > t+.4*float64(i-k) {
			out[i] = x
		}
	}
	return out
}

func (y *YT) tapLyrics(c *ctx) (any, error) {
	var in struct {
		Key  string
		K    int
		Pos  float64
		Undo bool
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	a := y.a
	a.mu.Lock()
	n := a.st.Now
	if n == nil || n.Key != in.Key {
		a.mu.Unlock()
		return nil, fail(409, "เพลงเปลี่ยนไปแล้ว")
	}
	s, off := *n, a.cfg.Offsets[a.playingVIDLocked()]
	a.mu.Unlock()
	if !c.host && s.ByID != c.id {
		return nil, fail(403, "ปรับเนื้อได้เฉพาะเพลงของคุณเอง")
	}
	y.tapMu.Lock()
	defer y.tapMu.Unlock()
	l, ok := y.loadLyrics(s.VID)
	if !ok || l.Status != "plain" {
		return nil, fail(409, "เนื้อเพลงนี้มีเวลาอยู่แล้ว")
	}
	if in.Undo {
		l.Taps = nil
	} else {
		if in.K < 0 || in.K >= len(l.Lines) || math.IsNaN(in.Pos) || in.Pos < 0 || s.Dur > 0 && in.Pos > float64(s.Dur)+5 || labelLine.MatchString(l.Lines[in.K].Text) {
			return nil, fail(400, "ข้อมูลไม่ถูกต้อง")
		}
		l.Lines, l.Taps = slices.Clone(l.Lines), addTap(l.Taps, in.K, max(0, in.Pos-off-.4)) // มือช้ากว่าหูราวครึ่งวินาที
	}
	if err := y.storeLyrics(s.VID, l); err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.st.LyricsRev++
	a.changedLocked()
	a.mu.Unlock()
	return y.lyricsView(), nil
}
