package main

import (
	"math"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
)

// จับคู่เนื้อเพลงกับคลิป รุ่น 2: ดูชื่อเพลง ศิลปิน ความยาว ภาษา และเทียบเนื้อหลายชุดว่าตรงกันไหม

const lyricsVersion = 2

var aliasRe = regexp.MustCompile(`[\(\[【「]([^\)\]】」]+)[\)\]】」]`)

type songInfo struct {
	names  []string // ชื่อที่น่าจะเป็นชื่อเพลง
	artist []string // ชื่อศิลปินแบบที่ใช้ค้นได้
	keys   []string // ชื่อศิลปินแบบบีบแล้ว ใช้เทียบ
}

func addOnce(l []string, s string) []string {
	s = strings.Trim(strings.Join(strings.Fields(s), " "), " -–—|:,.\"'“”")
	if squash(s) == "" {
		return l
	}
	for _, x := range l {
		if squash(x) == squash(s) {
			return l
		}
	}
	return append(l, s)
}

func overlap(a, b string) bool {
	if len([]rune(a)) < 2 || len([]rune(b)) < 2 {
		return false
	}
	return strings.Contains(a, b) || strings.Contains(b, a)
}

func describe(s Song) songInfo {
	var in songInfo
	ch := strings.Trim(strings.Join(strings.Fields(chanRe.ReplaceAllString(s.Channel, " ")), " "), " -")
	chKey := squash(ch)
	parts := songNames(s.Title)
	owner := -1
	for i, p := range parts {
		if len(parts) > 1 && !s.Kara && overlap(squash(p), chKey) {
			owner = i
			break
		}
	}
	for i, p := range parts {
		if i == owner {
			in.artist = addOnce(in.artist, p)
		}
	}
	for i, p := range parts {
		if i != owner && i < 3 {
			in.names = addOnce(in.names, p)
			if owner < 0 && len(parts) > 1 { // ช่องค่ายเพลง: ยังไม่รู้ว่าฝั่งไหนคือศิลปิน จึงลองทั้งสองทาง
				in.artist = addOnce(in.artist, p)
			}
		}
	}
	if owner >= 0 || len(parts) == 1 {
		if !s.Kara {
			in.artist = addOnce(in.artist, ch)
		}
	}
	for _, m := range aliasRe.FindAllStringSubmatch(s.Title, -1) { // ชื่อภาษาอังกฤษในวงเล็บ
		if a := strings.TrimSpace(noiseRe.ReplaceAllString(m[1], " ")); a == strings.TrimSpace(m[1]) && len([]rune(squash(a))) >= 3 {
			in.names = addOnce(in.names, a)
		}
	}
	for _, a := range in.artist {
		in.keys = append(in.keys, squash(a))
	}
	if !s.Kara && chKey != "" {
		in.keys = append(in.keys, chKey)
	}
	return in
}

func thaiShare(s string) float64 {
	th, all := 0.0, 0.0
	for _, r := range s {
		if unicode.IsLetter(r) {
			all++
			if unicode.Is(unicode.Thai, r) {
				th++
			}
		}
	}
	if all == 0 {
		return 0
	}
	return th / all
}

// matchScore คืนคะแนนและบอกว่ามั่นใจพอจะใช้ไหม
func matchScore(f Found, s Song, in songInfo) (float64, bool) {
	plain := aliasRe.ReplaceAllString(f.Name, " ")
	keys := []string{squash(plain), squash(f.Name)}
	for _, m := range aliasRe.FindAllStringSubmatch(f.Name, -1) {
		keys = append(keys, squash(m[1]))
	}
	for _, p := range songNames(f.Name) {
		keys = append(keys, squash(p))
	}
	name, matched := 0.0, ""
	for _, n := range in.names {
		q := squash(n)
		for _, k := range keys {
			if k == "" || q == "" {
				continue
			}
			v := 0.0
			a, b := float64(len([]rune(q))), float64(len([]rune(k)))
			if q == k {
				v = 6
			} else if ratio := min(a, b) / max(a, b); overlap(q, k) && ratio >= .6 && min(a, b) >= 4 {
				v = 3 * ratio
			}
			if v > name {
				name, matched = v, q
			}
		}
	}
	if name == 0 {
		return -99, false
	}
	artist := false
	fa := squash(f.Artist)
	for _, k := range in.keys {
		// ชื่อเดียวกันใช้เป็นทั้งเพลงและศิลปินไม่ได้
		if k != matched && overlap(fa, k) {
			artist = true
		}
	}
	p := name
	if artist {
		p += 6
	}
	diff := math.Abs(float64(f.Dur - s.Dur))
	known := s.Dur > 0 && f.Dur > 0
	if known {
		switch {
		case diff <= 2:
			p += 6
		case diff <= 5:
			p += 4
		case diff <= 15:
			p += 1
		case diff <= 40:
			p--
		default:
			p -= 4
		}
	}
	if f.Synced {
		p += 3
		l := parseLRC(f.Raw)
		if n := len(l); n < 6 || l[n-1].T < 20 || known && l[n-1].T > float64(s.Dur)+8 {
			p -= 6 // เวลาในไฟล์ใช้กับคลิปนี้ไม่ได้
		}
	}
	if thaiShare(s.Title) > .3 && thaiShare(stampRe.ReplaceAllString(f.Raw, "")) < .15 {
		p -= 7 // เพลงไทยแต่เนื้อเป็นคาราโอเกะอังกฤษหรือคำแปล
	}
	return p, artist || (name == 6 && len([]rune(matched)) >= 4 && known && diff <= 5)
}

func rowsOf(f Found) map[string]bool {
	out := map[string]bool{}
	_, l := parseText(f.Raw)
	for _, x := range l {
		if k := squash(x.Text); len([]rune(k)) > 3 {
			out[k] = true
		}
	}
	return out
}

// rankLyrics เรียงจากดีสุด ค่าที่สองคือจำนวนชุดที่มั่นใจพอใช้ได้เอง
func rankLyrics(all []Found, s Song) ([]Found, int) {
	in := describe(s)
	type item struct {
		f    Found
		p    float64
		ok   bool
		rows map[string]bool
	}
	l := make([]item, len(all))
	for i, f := range all {
		p, ok := matchScore(f, s, in)
		l[i] = item{f, p, ok, rowsOf(f)}
	}
	bonus := make([]float64, len(l))
	for i := range l { // เนื้อที่หลายคนส่งมาตรงกันน่าเชื่อกว่า
		for j := range l {
			if i == j || !l[i].ok || !l[j].ok || len(l[i].rows) == 0 || len(l[j].rows) == 0 {
				continue
			}
			same := 0
			for k := range l[i].rows {
				if l[j].rows[k] {
					same++
				}
			}
			if float64(same)/float64(min(len(l[i].rows), len(l[j].rows))) > .5 {
				bonus[i] = min(3, bonus[i]+1)
			}
		}
	}
	for i := range l {
		l[i].p += bonus[i]
	}
	sort.SliceStable(l, func(i, j int) bool {
		if l[i].ok != l[j].ok {
			return l[i].ok
		}
		return l[i].p > l[j].p
	})
	out, sure := []Found{}, 0
	for _, x := range l {
		out = append(out, x.f)
		if x.ok && x.p >= 7 {
			sure++
		}
	}
	return out, sure
}

func (y *YT) findLyrics(s Song) (*Lyrics, error) {
	in := describe(s)
	qs := []url.Values{}
	for _, n := range in.names[:min(3, len(in.names))] {
		for _, a := range in.artist[:min(2, len(in.artist))] {
			if squash(a) != squash(n) {
				qs = append(qs, url.Values{"track_name": {n}, "artist_name": {a}})
			}
		}
		qs = append(qs, url.Values{"track_name": {n}})
	}
	qs = append(qs, url.Values{"q": {strings.Join(songNames(s.Title)[:min(2, len(songNames(s.Title)))], " ")}})
	qs = qs[:min(8, len(qs))]
	got, errs := make([][]Found, len(qs)), make([]error, len(qs))
	var wg sync.WaitGroup
	gate := make(chan struct{}, 3)
	for i, q := range qs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			if got[i], errs[i] = y.lrcGet(q); errs[i] != nil {
				got[i], errs[i] = y.lrcGet(q)
			}
		}()
	}
	wg.Wait()
	all, seen, good := []Found{}, map[int]bool{}, 0
	var last error
	for i := range qs {
		if errs[i] != nil {
			last = errs[i]
			continue
		}
		good++
		for _, f := range got[i] {
			if !seen[f.ID] {
				seen[f.ID] = true
				all = append(all, f)
			}
		}
	}
	if good == 0 {
		return nil, last
	}
	all, sure := rankLyrics(all, s)
	l := &Lyrics{Status: "none", Lines: []Line{}, V: lyricsVersion, Others: all[:min(10, len(all))]}
	if sure > 0 {
		l.Status, l.Lines = parseText(all[0].Raw)
		l.Name, l.Artist, l.Pick, l.Dur = all[0].Name, all[0].Artist, all[0].ID, all[0].Dur
	}
	return l, nil
}
