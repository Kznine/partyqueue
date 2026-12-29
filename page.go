package main

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ผลค้นหาแบบเลื่อนโหลดต่อ
// หน้า 1 จาก YouTube (โควตาค้นหา 1 ครั้ง) หน้า 2 จากช่องศิลปินและในเครื่อง (ไม่ใช้โควตาค้นหา) หน้า 3 ขึ้นไปจาก YouTube หน้าละ 1 ครั้ง

const (
	keepAsks = 30 // เลื่อนดูต่อได้จนเหลือเท่านี้ ที่เหลือเก็บไว้ค้นคำใหม่
	maxPages = 8
)

var stageRe = regexp.MustCompile(`(?i)แสดงสด|บันทึกสด|ร้องสด|คอนเสิร์ต|concert|\blive\b|\bcover\b|คัฟเวอร์`)

// isSong บอกว่าเป็นคลิปเพลง ช่องคาราโอเกะและรายการร้องเพลงมักลงหมวดอื่น จึงดูหัวข้อเพลงของ YouTube ด้วย
func isSong(s Song) bool {
	if s.Cat == "" || s.Cat == "10" || s.Kara {
		return true
	}
	for _, g := range s.Genre {
		if strings.Contains(strings.ToLower(g), "music") || g == "Jazz" || g == "Reggae" || g == "Rhythm_and_blues" {
			return true
		}
	}
	return false
}

func songsOnly(l []Song, q string) []Song {
	out := []Song{}
	for _, s := range l {
		if isSong(s) && (s.Kara || !fillerRe.MatchString(s.Title) || fillerRe.MatchString(q)) {
			out = append(out, s)
		}
	}
	return out
}

func askParams(q, page string) url.Values {
	ask := q
	if !askMixRe.MatchString(q) {
		ask += noMix // ให้ YouTube ตัดคลิปรวมออกตั้งแต่ต้น จะได้เพลงเดี่ยวเต็ม 50 ผล
	}
	v := url.Values{"part": {"id"}, "type": {"video"}, "q": {ask}, "maxResults": {"50"}, "videoEmbeddable": {"true"}, "videoSyndicated": {"true"}, "regionCode": {"TH"}, "relevanceLanguage": {"th"}}
	if !karaRe.MatchString(q) && !stageRe.MatchString(q) { // สองแบบนี้มักลงหมวดอื่น กรองเองด้วย isSong แทน
		v.Set("videoCategoryId", "10")
	}
	if page != "" {
		v.Set("pageToken", page)
	}
	return v
}

// ask เรียกค้นหนึ่งหน้า ผู้เรียกหักโควตาแล้ว
func (y *YT) ask(q, page, key string) ([]Song, string, error) {
	var r struct {
		NextPageToken string
		Items         []struct{ ID struct{ VideoID string } }
	}
	if err := y.get("/search", askParams(q, page), key, &r); err != nil {
		return nil, "", err
	}
	ids := []string{}
	for _, i := range r.Items {
		if vidRe.MatchString(i.ID.VideoID) {
			ids = append(ids, i.ID.VideoID)
		}
	}
	l, err := y.details(ids, key)
	return l, r.NextPageToken, err
}

// SearchPage คือผลหนึ่งหน้าที่ส่งให้หน้าจอ
type SearchPage struct {
	Songs  []Song `json:"songs"`
	Mix    []Song `json:"mix"`
	Cached bool   `json:"cached"`
	Next   int    `json:"next"`           // หน้าถัดไป 0 = หมดแล้ว
	Free   bool   `json:"free"`           // หน้าถัดไปไม่ใช้โควตาค้นหา
	Head   string `json:"head,omitempty"` // หัวข้อคั่น
	Note   string `json:"note,omitempty"`
}

func split(l []Song, q string) (one, mix []Song) {
	l = songsOnly(l, q)
	if askMixRe.MatchString(q) { // ตั้งใจหาคลิปรวม ก็ให้เห็น
		return l, []Song{}
	}
	one, mix = singles(l)
	return tidy(one, q), mix
}

func (y *YT) firstPage(q, who string) (SearchPage, error) {
	l, hit, err := y.search(q, who)
	if err != nil {
		return SearchPage{}, err
	}
	one, mix := split(l, q)
	if len(one)+len(mix) == 0 { // ไม่เจอจริง บอกตรง ๆ ดีกว่าให้เลื่อนหาต่อ
		return SearchPage{Songs: one, Mix: mix, Cached: hit}, nil
	}
	return SearchPage{Songs: one, Mix: mix, Cached: hit, Next: 2, Free: true}, nil
}

func (y *YT) morePage(q string, n int, host bool) (SearchPage, error) {
	out := SearchPage{Songs: []Song{}, Mix: []Song{}}
	y.mu.Lock()
	k, c, ok := y.findAskLocked(q)
	first := []Song{}
	if ok {
		first = y.usable(c.page(1))
	}
	y.mu.Unlock()
	if !ok || n < 2 {
		return out, fail(410, "ผลค้นหานี้หมดอายุแล้ว ค้นใหม่อีกครั้ง")
	}
	if n == 2 {
		out.Songs, out.Head = y.related(q, first)
		if c.more() {
			out.Next = 3
		}
		return out, nil
	}
	if n-1 > maxPages {
		return out, nil
	}
	lock := y.lockFor(k)
	defer lock.Unlock()
	y.mu.Lock()
	c = y.cache[k]
	y.mu.Unlock()
	for len(c.Ends) < n-1 { // Ends ว่างคือผลที่เก็บไว้จากรุ่นก่อน ต้องถามหน้าแรกใหม่เพื่อรู้หน้าถัดไป
		if !c.more() {
			return out, nil
		}
		key := y.key()
		if key == "" {
			return out, fail(409, "ใส่ YouTube API key ก่อนครับ")
		}
		if !y.a.spare() && !host {
			out.Note = "วันนี้ค้น YouTube ใกล้ครบแล้ว เก็บที่เหลือไว้ค้นเพลงใหม่"
			return out, nil
		}
		if err := y.a.spend(); err != nil {
			out.Note = err.Error()
			return out, nil
		}
		l, next, err := y.ask(q, c.Next, key)
		if err != nil {
			return out, err
		}
		if len(c.Ends) == 0 {
			c = cached{At: time.Now()}
		}
		had := map[string]bool{}
		for _, s := range c.Songs {
			had[s.VID] = true
		}
		all := slices.Clone(c.Songs)
		for _, s := range l {
			if !had[s.VID] {
				had[s.VID] = true
				all = append(all, s)
			}
		}
		c.Songs, c.Next, c.Ends = all, next, append(slices.Clone(c.Ends), len(all))
		y.mu.Lock()
		y.cache[k] = c
		y.remember(l)
		y.saveLocked()
		y.mu.Unlock()
	}
	y.mu.Lock()
	l := y.usable(c.page(n - 1))
	y.mu.Unlock()
	out.Songs, out.Mix = split(l, q)
	if n-1 < maxPages && (len(c.Ends) > n-1 || c.Next != "") {
		out.Next, out.Free = n+1, len(c.Ends) > n-1
	}
	return out, nil
}

func (c cached) more() bool { return len(c.Ends) == 0 || c.Next != "" }

func (c cached) page(n int) []Song {
	if len(c.Ends) == 0 {
		if n == 1 {
			return c.Songs
		}
		return nil
	}
	if n > len(c.Ends) {
		return nil
	}
	from := 0
	if n > 1 {
		from = c.Ends[n-2]
	}
	return c.Songs[from:c.Ends[n-1]]
}

// related คือเพลงอื่นของศิลปินที่ค้นเจอ และเพลงใกล้เคียงในเครื่อง
func (y *YT) related(q string, first []Song) ([]Song, string) {
	out, head := []Song{}, "ใกล้เคียง"
	if askMixRe.MatchString(q) {
		return out, ""
	}
	seen := map[string]bool{}
	for _, s := range first {
		seen[s.VID] = true
	}
	put := func(l []Song) {
		for _, s := range l {
			if !seen[s.VID] && !isMix(s) {
				seen[s.VID] = true
				out = append(out, s)
			}
		}
	}
	top, _ := split(first, q)
	top = top[:min(12, len(top))]
	votes, best := map[string]int{}, Song{}
	for i, s := range top {
		if !ownChannel(s) || !chIDRe.MatchString(s.ChID) {
			continue
		}
		if votes[s.ChID]++; i == 0 {
			votes[s.ChID] += 2
		}
		if v := votes[s.ChID]; v >= 3 && v > votes[best.ChID] || v >= 3 && best.ChID == "" {
			best = s
		}
	}
	name := best.Channel
	if best.ChID != "" {
		if w := whoSings(best); len(w) > 0 {
			name = w[0]
		}
		if l, err := y.artistSongs(best.ChID); err == nil {
			put(l)
		}
	} else if len(top) > 0 {
		if w := whoSings(top[0]); len(w) > 0 {
			name = w[0]
		}
	}
	if name != "" {
		head = "เพลงอื่นของ " + name
		put(songsOnly(y.find(name, nil, 100).Songs, ""))
	}
	put(songsOnly(y.find(q, nil, 60).Songs, q))
	if karaRe.MatchString(q) {
		out = slices.DeleteFunc(out, func(s Song) bool { return !s.Kara })
	}
	return out, head
}

func (a *App) spare() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.usedLocked() < searchLimit-keepAsks
}
