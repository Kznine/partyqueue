package main

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// ค้นเพลงที่มีในเครื่อง ไม่ใช้โควตา ทนพิมพ์ผิด พิมพ์ติดกัน และลืมเปลี่ยนภาษา

type findDoc struct {
	title, who, ch, tags string
	names                []string
	grams                map[string]bool
}

type FindResult struct {
	Songs  []Song   `json:"songs"`
	People []Person `json:"people"`
	Fix    string   `json:"fix,omitempty"` // น่าจะตั้งใจพิมพ์คำนี้
}

type Person struct {
	Name string `json:"name"`
	N    int    `json:"n"`
}

func docOf(s Song, tags string) findDoc {
	d := findDoc{ch: fold(s.Channel), tags: fold(tags), names: whoSings(s)}
	parts := []string{}
	for _, p := range songNames(s.Title) {
		if !has(d.names, nameOf(p)) {
			parts = append(parts, fold(p))
		}
	}
	d.title = strings.Join(parts, " ")
	if d.title == "" {
		d.title = fold(cleanTitle(s.Title))
	}
	ks := []string{}
	for _, n := range d.names {
		ks = append(ks, allNames(n)...)
	}
	d.who = strings.Join(ks, " ")
	d.grams = grams(d.title + " " + d.who)
	return d
}

// allNames คืนทุกแบบที่คนเรียกศิลปินคนนี้
func allNames(n string) []string {
	out := []string{fold(n)}
	for _, l := range aliases {
		if l[0] == n {
			for _, x := range l[1:] {
				out = addOnce(out, fold(x))
			}
		}
	}
	return out
}

func grams(s string) map[string]bool {
	r, m := []rune(s), map[string]bool{}
	for i := 0; i+2 <= len(r); i++ {
		if r[i] != ' ' && r[i+1] != ' ' {
			m[string(r[i:i+2])] = true
		}
	}
	return m
}

// scoreDoc คืน 0 เมื่อไม่ตรง เกิน 50 คือตรงจริง ต่ำกว่านั้นคือใกล้เคียง
func scoreDoc(d findDoc, words []string, whole string, qg map[string]bool) float64 {
	t := strings.ReplaceAll(d.title, " ", "")
	switch {
	case t == whole:
		return 100
	case strings.HasPrefix(t, whole):
		return 92
	}
	for _, n := range strings.Fields(d.who) {
		if n == whole {
			return 88
		}
	}
	if len([]rune(whole)) >= 2 {
		if strings.Contains(t, whole) {
			return 80
		}
		if strings.Contains(d.who, whole) {
			return 74
		}
	}
	all, inTitle := true, false
	for _, w := range words {
		a := strings.Contains(d.title, w)
		inTitle = inTitle || a
		if !a && !strings.Contains(d.who, w) && !strings.Contains(d.ch, w) && !strings.Contains(d.tags, w) {
			all = false
			break
		}
	}
	if all {
		if inTitle {
			return 70
		}
		return 60
	}
	// พิมพ์ชื่อเพลงติดกับศิลปิน เช่น คู่กัดเบิร์ด
	for _, n := range strings.Fields(d.who) {
		if len([]rune(n)) >= 3 && strings.Contains(whole, n) {
			if rest := strings.Replace(whole, n, "", 1); len([]rune(rest)) >= 2 && strings.Contains(t, rest) {
				return 66
			}
		}
	}
	if len([]rune(t)) >= 3 && strings.Contains(whole, t) && len([]rune(whole)) >= 5 {
		if rest := strings.Replace(whole, t, "", 1); len([]rune(rest)) >= 3 && strings.Contains(d.who, rest) {
			return 66
		}
	}
	if len(qg) < 3 {
		return 0
	}
	hit := 0
	for g := range qg {
		if d.grams[g] {
			hit++
		}
	}
	if r := float64(hit) / float64(len(qg)); r >= .6 {
		return 20 + 28*r
	}
	return 0
}

// find ค้นในเครื่อง extra คือเพลย์ลิสต์และเพลงที่เคยเล่น ใช้เฉพาะเจ้าของงาน
func (y *YT) find(q string, extra []Song, limit int) FindResult {
	out := FindResult{Songs: []Song{}, People: []Person{}}
	if fold(q) == "" {
		return out
	}
	type item struct {
		s Song
		d findDoc
	}
	y.a.mu.Lock()
	plays := map[string]int{}
	for id, p := range y.a.cfg.Plays {
		plays[id] = p.Count
	}
	y.a.mu.Unlock()
	pool, seen := []item{}, map[string]bool{}
	y.mu.Lock()
	put := func(s Song, tags string) {
		if seen[s.VID] || y.bad[s.VID] || s.Dur > 0 && s.Dur < 60 || isMix(s) && !askMixRe.MatchString(q) {
			return
		}
		seen[s.VID] = true
		k := s.VID + s.Title + tags
		d, ok := y.docs[k]
		if !ok {
			d = docOf(s, tags)
			if y.docs == nil || len(y.docs) > 20000 {
				y.docs = map[string]findDoc{}
			}
			y.docs[k] = d
		}
		pool = append(pool, item{s, d})
	}
	for _, r := range ready {
		for _, s := range y.readyLocked(r) {
			put(s, r.Name+" "+r.Tags)
		}
	}
	for _, src := range y.lib {
		for _, s := range src.Songs {
			put(s, "")
		}
	}
	for _, s := range extra {
		put(s, "")
	}
	for _, c := range y.songs {
		put(c.Songs[0], "")
	}
	y.mu.Unlock()

	type hit struct {
		s Song
		p float64
	}
	try := func(q string) (l []hit, exact int) {
		words := []string{}
		for _, w := range strings.Fields(q) {
			if w = fold(w); w != "" {
				words = append(words, w)
			}
		}
		whole := fold(q)
		if whole == "" {
			return
		}
		qg := grams(whole)
		for _, x := range pool {
			p := scoreDoc(x.d, words, whole, qg)
			if p == 0 {
				continue
			}
			if p > 50 {
				exact++
			}
			if x.s.Kara && !karaRe.MatchString(q) {
				p -= 6
			}
			if coverRe.MatchString(x.s.Title) && !coverRe.MatchString(q) {
				p -= 5
			}
			p += min(3, float64(plays[x.s.VID])) + min(4, math.Log10(float64(x.s.Views)+1)/2.5)
			if readyWho[x.s.VID] != nil {
				p += 2
			}
			l = append(l, hit{x.s, p})
		}
		return
	}
	l, exact := try(q)
	who := func(q string) []Person {
		k, n := fold(q), map[string]int{}
		if len([]rune(k)) < 2 {
			return nil
		}
		for _, x := range pool {
			for _, a := range x.d.names {
				n[a]++
			}
		}
		r := []Person{}
		for a, c := range n {
			for _, x := range allNames(a) {
				if strings.HasPrefix(x, k) || len([]rune(k)) >= 3 && strings.Contains(x, k) || len([]rune(x)) >= 4 && strings.Contains(k, x) {
					if c >= 2 {
						r = append(r, Person{a, c})
					}
					break
				}
			}
		}
		sort.Slice(r, func(i, j int) bool {
			if r[i].N != r[j].N {
				return r[i].N > r[j].N
			}
			return r[i].Name < r[j].Name
		})
		return r[:min(3, len(r))]
	}
	if p := who(q); p != nil {
		out.People = p
	}
	if exact == 0 && len([]rune(q)) >= 3 {
		if alt, odd := otherKeys(q); alt != q {
			al, ae := try(alt)
			if ae > 0 || odd {
				out.Fix = alt
				if ae > 0 {
					l, exact = al, ae
					if p := who(alt); p != nil {
						out.People = p
					}
				}
			}
		}
	}
	sort.Slice(l, func(i, j int) bool {
		if l[i].p != l[j].p {
			return l[i].p > l[j].p
		}
		return l[i].s.VID < l[j].s.VID
	})
	for _, x := range l {
		if len(out.Songs) >= limit || exact >= 3 && x.p < 45 {
			break
		}
		out.Songs = append(out.Songs, x.s)
	}
	return out
}

var (
	coverRe = regexp.MustCompile(`(?i)\bcover|คัฟเวอร์|ร้องสด|\blive\b|แสดงสด|คอนเสิร์ต|concert|reaction`)
	// คำที่ใส่หรือไม่ใส่ก็หมายถึงการค้นเดิม
	plainRe = regexp.MustCompile(`(?i)official|music video|\bvideo\b|\bmv\b|\baudio\b|youtube|ยูทูป|เพลง`)
)

// sameAsk ทำให้คำค้นที่ต่างกันแค่วรรค ลำดับ หรือคำว่า official mv ใช้ผลเดิมร่วมกัน ไม่เสียโควตาซ้ำ
func sameAsk(q string) string {
	w := []string{}
	for _, x := range strings.Fields(plainRe.ReplaceAllString(strings.ToLower(q), " ")) {
		if x = fold(x); x != "" {
			w = append(w, x)
		}
	}
	sort.Strings(w)
	return strings.Join(w, " ")
}

// cachedAskLocked หาผลค้นเดิมที่ยังใหม่พอ
func (y *YT) cachedAskLocked(q string) (cached, bool) {
	_, c, ok := y.findAskLocked(q)
	return c, ok
}

func (y *YT) findAskLocked(q string) (string, cached, bool) {
	if c, ok := y.cache[norm(q)]; ok && time.Since(c.At) < 7*24*time.Hour {
		return norm(q), c, true
	}
	want := sameAsk(q)
	if want == "" {
		return "", cached{}, false
	}
	for k, c := range y.cache {
		if !strings.HasPrefix(k, "ch:") && time.Since(c.At) < 7*24*time.Hour && sameAsk(k) == want {
			return k, c, true
		}
	}
	return "", cached{}, false
}

// ownSongsLocked คือเพลย์ลิสต์ เพลงที่ชอบ และเพลงที่เคยเล่นของเจ้าของงาน
func (a *App) ownSongsLocked() []Song {
	l := []Song{}
	for _, s := range slices.Concat(a.cfg.Sets, a.cfg.Mods) {
		l = append(l, s.Songs...)
	}
	for _, p := range a.cfg.Plays {
		l = append(l, p.Song)
	}
	return append(l, a.history...)
}
