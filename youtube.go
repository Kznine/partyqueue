package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	searchLimit = 100                 // โควตาค้นหาเริ่มต้นของ YouTube ต่อวัน
	keepFor     = 25 * 24 * time.Hour // YouTube ให้เก็บข้อมูลได้ไม่เกิน 30 วัน
)

var (
	vidRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	karaRe = regexp.MustCompile(`(?i)คาราโอเกะ|karaoke|instrumental|backing track|ตัดเสียงร้อง`)
	durRe  = regexp.MustCompile(`^P(?:(\d+)D)?T?(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$`)
)

type cached struct {
	At    time.Time
	Songs []Song
	Next  string `json:",omitempty"` // รหัสหน้าถัดไปของ YouTube
	Ends  []int  `json:",omitempty"` // จำนวนเพลงสะสมเมื่อจบแต่ละหน้า
}

type Source struct {
	ID    string    `json:"id"`
	URL   string    `json:"url"`
	Title string    `json:"title"`
	At    time.Time `json:"at"`
	Songs []Song    `json:"songs"`
}

type pic struct {
	typ  string
	data []byte
}

type YT struct {
	a       *App
	mu      sync.Mutex
	hc      *http.Client
	api     string
	oembed  string
	readyAt time.Time
	docs    map[string]findDoc
	shown   map[string]int
	prep    lyrPrep
	img     string
	lrc     string
	cache   map[string]cached // คำค้น -> ผล
	songs   map[string]cached // รายคลิป
	lib     map[string]*Source
	pop     cached
	bad     map[string]bool
	covers  map[string]pic
	flight  map[string]*sync.Mutex
	lyrBusy map[string]bool
	tapMu   sync.Mutex
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

type ytFile struct {
	V     int
	Cache map[string]cached
	Songs map[string]cached
	Lib   map[string]*Source
	Pop   cached
}

func newYT(a *App) *YT {
	y := &YT{a: a, hc: &http.Client{Timeout: 12 * time.Second},
		api: env("KQ_API", "https://www.googleapis.com/youtube/v3"), oembed: env("KQ_OEMBED", "https://www.youtube.com/oembed"),
		img: env("KQ_IMG", "https://i.ytimg.com/vi"), lrc: env("KQ_LRC", "https://lrclib.net/api"),
		cache: map[string]cached{}, songs: map[string]cached{}, lib: map[string]*Source{}, bad: map[string]bool{},
		covers: map[string]pic{}, flight: map[string]*sync.Mutex{}, lyrBusy: map[string]bool{}, shown: map[string]int{}}
	var f ytFile
	if readJSON(filepath.Join(a.dir, "youtube.json"), &f) == nil {
		for k, v := range f.Cache {
			if f.V >= 2 && time.Since(v.At) < keepFor {
				y.cache[k] = v
			}
		}
		for k, v := range f.Songs {
			if time.Since(v.At) < keepFor {
				y.songs[k] = v
			}
		}
		if f.Lib != nil {
			y.lib = f.Lib
		}
		if time.Since(f.Pop.At) < keepFor {
			y.pop = f.Pop
		}
	}
	return y
}

func (y *YT) saveLocked() {
	if err := writeJSON(filepath.Join(y.a.dir, "youtube.json"), ytFile{2, y.cache, y.songs, y.lib, y.pop}); err != nil {
		log.Println("บันทึกคลังเพลงไม่สำเร็จ:", err)
	}
}

// ---------- โควตา (นับวันตามเวลาแปซิฟิกแบบ YouTube)

func quotaDay() string {
	return time.Now().UTC().Add(-8 * time.Hour).Format("2006-01-02")
}

func (a *App) usedLocked() int {
	if a.cfg.QuotaDay != quotaDay() {
		return 0
	}
	return a.cfg.QuotaUsed
}

func (a *App) spend() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	used := a.usedLocked()
	if used >= searchLimit {
		return fail(429, "วันนี้ค้น YouTube ครบ 100 ครั้งแล้ว ยังวางลิงก์คลิปได้")
	}
	a.cfg.QuotaDay, a.cfg.QuotaUsed = quotaDay(), used+1
	a.changedLocked()
	return nil
}

// ---------- เรียก YouTube

func (y *YT) key() string {
	y.a.mu.Lock()
	defer y.a.mu.Unlock()
	return y.a.cfg.APIKey
}

func (y *YT) get(path string, q url.Values, key string, out any) error {
	req, err := http.NewRequest("GET", y.api+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Goog-Api-Key", key) // ไม่ใส่คีย์ใน URL กันหลุดลงบันทึก
	res, err := y.hc.Do(req)
	if err != nil {
		log.Println("youtube:", err)
		return fail(502, "ต่อ YouTube ไม่ได้ ตรวจอินเทอร์เน็ตของเครื่องหลัก")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return fail(502, "YouTube ตอบกลับไม่ครบ ลองอีกครั้ง")
	}
	if res.StatusCode != 200 {
		var e struct {
			Error struct {
				Message string
				Errors  []struct{ Reason string }
				Details []struct{ Reason string }
			}
		}
		_ = json.Unmarshal(body, &e)
		why := ""
		for _, x := range e.Error.Errors {
			why += x.Reason + " "
		}
		for _, x := range e.Error.Details {
			why += x.Reason + " "
		}
		log.Println("youtube:", res.StatusCode, why, e.Error.Message)
		switch {
		case strings.Contains(why, "quota") || strings.Contains(why, "rateLimit") || strings.Contains(why, "RATE_LIMIT") || res.StatusCode == 429:
			return fail(429, "โควตา YouTube วันนี้หมดแล้ว ยังวางลิงก์คลิปได้")
		case strings.Contains(why, "API_KEY_INVALID") || strings.Contains(why, "keyInvalid"):
			return fail(400, "API key ไม่ถูกต้อง")
		case strings.Contains(why, "accessNotConfigured") || strings.Contains(why, "SERVICE_DISABLED"):
			return fail(400, "ยังไม่ได้เปิดใช้ YouTube Data API v3 ใน Google Cloud")
		case strings.Contains(why, "API_KEY") && strings.Contains(why, "BLOCKED"):
			return fail(400, "API key นี้ถูกจำกัดไว้ ให้อนุญาต YouTube Data API v3")
		case res.StatusCode == 404:
			return fail(404, "ไม่พบรายการนี้ใน YouTube")
		}
		return fail(502, "YouTube ไม่รับคำขอ (รหัส "+strconv.Itoa(res.StatusCode)+")")
	}
	return json.Unmarshal(body, out)
}

func (y *YT) testKey(k string) error {
	var out struct{}
	return y.get("/videos", url.Values{"part": {"id"}, "chart": {"mostPopular"}, "maxResults": {"1"}, "regionCode": {"TH"}}, k, &out)
}

func parseDur(s string) int {
	m := durRe.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n := func(i int) int { v, _ := strconv.Atoi(m[i]); return v }
	return n(1)*86400 + n(2)*3600 + n(3)*60 + n(4)
}

type ytVideo struct {
	ID           string
	Snippet      struct{ Title, ChannelTitle, ChannelID, CategoryID string }
	TopicDetails struct{ TopicCategories []string }

	ContentDetails struct {
		Duration          string
		RegionRestriction struct{ Allowed, Blocked []string }
	}
	Statistics struct{ ViewCount string }
	Status     struct{ Embeddable *bool }
	Player     struct{ EmbedWidth, EmbedHeight json.Number }
}

func has(l []string, x string) bool {
	for _, v := range l {
		if v == x {
			return true
		}
	}
	return false
}

func (v ytVideo) song() (Song, bool) {
	views, _ := strconv.ParseInt(v.Statistics.ViewCount, 10, 64)
	s := Song{VID: v.ID, Title: v.Snippet.Title, Channel: v.Snippet.ChannelTitle, Dur: parseDur(v.ContentDetails.Duration), Views: views}
	s.Kara = karaRe.MatchString(s.Title)
	s.Cat, s.ChID = v.Snippet.CategoryID, v.Snippet.ChannelID
	ew, _ := v.Player.EmbedWidth.Float64()
	eh, _ := v.Player.EmbedHeight.Float64()
	s.Ratio = sane(ew, eh)
	for _, t := range v.TopicDetails.TopicCategories {
		s.Genre = append(s.Genre, t[strings.LastIndex(t, "/")+1:])
	}
	rr := v.ContentDetails.RegionRestriction
	ok := s.Dur > 0 && (v.Status.Embeddable == nil || *v.Status.Embeddable) && !has(rr.Blocked, "TH") && (len(rr.Allowed) == 0 || has(rr.Allowed, "TH"))
	return s, ok && vidRe.MatchString(v.ID)
}

const videoParts = "snippet,contentDetails,statistics,status,topicDetails,player"

// sane คืนสัดส่วนภาพ กว้างต่อสูง ถ้าไม่รู้ใช้ 16:9
func sane(w, h float64) float64 {
	if w <= 0 || h <= 0 {
		return 16.0 / 9
	}
	return max(.5, min(2.8, w/h))
}

func (y *YT) ratio(id string) float64 {
	y.mu.Lock()
	defer y.mu.Unlock()
	if c, ok := y.songs[id]; ok {
		return c.Songs[0].Ratio
	}
	return 0
}

// ensureRatio หาสัดส่วนของคลิปที่เก็บไว้ตั้งแต่รุ่นก่อน
func (y *YT) ensureRatio(id string) {
	key := y.key()
	if key == "" || y.ratio(id) > 0 {
		return
	}
	if l, err := y.details([]string{id}, key); err == nil && len(l) > 0 {
		y.mu.Lock()
		y.remember(l)
		y.saveLocked()
		y.mu.Unlock()
		y.a.mu.Lock()
		y.a.changedLocked()
		y.a.mu.Unlock()
	}
}

// details เติมความยาวและยอดวิว 50 คลิปต่อ 1 หน่วยโควตา
func (y *YT) details(ids []string, key string) ([]Song, error) {
	out := []Song{}
	for len(ids) > 0 {
		n := min(50, len(ids))
		var r struct{ Items []ytVideo }
		if err := y.get("/videos", url.Values{"part": {videoParts}, "id": {strings.Join(ids[:n], ",")}, "maxResults": {"50"}, "maxWidth": {"1920"}}, key, &r); err != nil {
			return nil, err
		}
		by := map[string]ytVideo{}
		for _, v := range r.Items {
			by[v.ID] = v
		}
		for _, id := range ids[:n] {
			if v, ok := by[id]; ok {
				if s, ok := v.song(); ok {
					out = append(out, s)
				}
			}
		}
		ids = ids[n:]
	}
	return out, nil
}

func (y *YT) remember(l []Song) {
	for _, s := range l {
		y.songs[s.VID] = cached{At: time.Now(), Songs: []Song{s}}
	}
}

func norm(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

func (y *YT) usable(l []Song) []Song {
	out := []Song{}
	for _, s := range l {
		if !y.bad[s.VID] {
			out = append(out, s)
		}
	}
	return out
}

// lockFor คนค้นคำเดียวกันพร้อมกันจะเสียโควตาครั้งเดียว คืนมาแบบล็อกแล้ว
func (y *YT) lockFor(k string) *sync.Mutex {
	y.mu.Lock()
	lock := y.flight[k]
	if lock == nil {
		lock = &sync.Mutex{}
		y.flight[k] = lock
	}
	y.mu.Unlock()
	lock.Lock()
	return lock
}

func (y *YT) search(q, who string) ([]Song, bool, error) {
	k := norm(q)
	defer y.lockFor(k).Unlock()
	y.mu.Lock()
	if c, ok := y.cachedAskLocked(q); ok {
		l := y.usable(c.page(1))
		y.mu.Unlock()
		return l, true, nil
	}
	y.mu.Unlock()
	key := y.key()
	if key == "" {
		return nil, false, fail(409, "ยังไม่ได้ใส่ YouTube API key ตอนนี้เพิ่มเพลงด้วยการวางลิงก์คลิปได้")
	}
	if who != "" {
		y.a.mu.Lock()
		fast := time.Since(y.a.lastAsk[who]) < 1200*time.Millisecond
		y.a.lastAsk[who] = time.Now()
		y.a.mu.Unlock()
		if fast {
			return nil, false, fail(429, "ค้นถี่เกินไป รอสักครู่")
		}
	}
	if err := y.a.spend(); err != nil {
		return nil, false, err
	}
	l, next, err := y.ask(q, "", key)
	if err != nil {
		return nil, false, err
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	y.cache[k] = cached{time.Now(), l, next, []int{len(l)}}
	y.remember(l)
	y.saveLocked()
	return y.usable(l), false, nil
}

func videoID(s string) string {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "youtu") {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	h := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), "m.")
	id := ""
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case h == "youtu.be":
		id = parts[0]
	case h == "youtube.com" || h == "music.youtube.com":
		if id = u.Query().Get("v"); id == "" && len(parts) > 1 && has([]string{"shorts", "live", "embed"}, parts[0]) {
			id = parts[1]
		}
	}
	if vidRe.MatchString(id) {
		return id
	}
	return ""
}

func (y *YT) video(id string) (Song, error) {
	y.mu.Lock()
	c, ok := y.songs[id]
	bad := y.bad[id]
	y.mu.Unlock()
	if bad {
		return Song{}, fail(409, "เจ้าของคลิปไม่ให้เล่นนอก YouTube เลือกคลิปอื่นแทน")
	}
	if ok && time.Since(c.At) < keepFor {
		return c.Songs[0], nil
	}
	var s Song
	if key := y.key(); key != "" {
		l, err := y.details([]string{id}, key)
		if err != nil {
			return s, err
		}
		if len(l) == 0 {
			return s, fail(409, "คลิปนี้เล่นบนเว็บเราไม่ได้ เลือกคลิปอื่นแทน")
		}
		s = l[0]
	} else {
		res, err := y.hc.Get(y.oembed + "?format=json&maxwidth=1920&maxheight=1920&url=" + url.QueryEscape("https://www.youtube.com/watch?v="+id))
		if err != nil {
			return s, fail(502, "ต่อ YouTube ไม่ได้ ตรวจอินเทอร์เน็ตของเครื่องหลัก")
		}
		defer res.Body.Close()
		var o struct {
			Title  string  `json:"title"`
			Author string  `json:"author_name"`
			W      float64 `json:"width"`
			H      float64 `json:"height"`
		}
		if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&o) != nil || o.Title == "" {
			return s, fail(404, "ไม่พบคลิปนี้ หรือเจ้าของไม่ให้เล่นนอก YouTube")
		}
		s = Song{VID: id, Title: o.Title, Channel: o.Author, Kara: karaRe.MatchString(o.Title), Ratio: sane(o.W, o.H)}
	}
	y.mu.Lock()
	y.remember([]Song{s})
	y.saveLocked()
	y.mu.Unlock()
	return s, nil
}

func (y *YT) markBad(id string) {
	y.mu.Lock()
	y.bad[id] = true
	y.mu.Unlock()
}

// ---------- แนะนำเพลง

func (y *YT) popular() []Song {
	y.mu.Lock()
	c := y.pop
	y.mu.Unlock()
	if len(c.Songs) > 0 && time.Since(c.At) < 6*time.Hour {
		return c.Songs
	}
	key := y.key()
	if key == "" {
		return c.Songs
	}
	l, page := []Song{}, ""
	for range 4 { // หน้าละ 1 หน่วยจาก 10,000 ไม่ใช่โควตาค้นหา
		var r struct {
			Items         []ytVideo
			NextPageToken string
		}
		p := url.Values{"part": {videoParts}, "chart": {"mostPopular"}, "videoCategoryId": {"10"}, "regionCode": {"TH"}, "maxResults": {"50"}, "maxWidth": {"1920"}}
		if page != "" {
			p.Set("pageToken", page)
		}
		if err := y.get("/videos", p, key, &r); err != nil {
			if page == "" {
				return c.Songs
			}
			break
		}
		for _, v := range r.Items {
			if s, ok := v.song(); ok && !isMix(s) && !fillerRe.MatchString(s.Title) {
				l = append(l, s)
			}
		}
		if page = r.NextPageToken; page == "" {
			break
		}
	}
	y.mu.Lock()
	y.pop = cached{At: time.Now(), Songs: l}
	y.remember(l)
	y.saveLocked()
	y.mu.Unlock()
	return l
}

// opening คือเพลงเปิดงาน ใช้เมื่อยังไม่มีใครเพิ่มเพลงจึงยังไม่รู้รสนิยม
func (y *YT) opening(now time.Time, used []Song) []Pick {
	ids := []string{"r-fun", "r-old", "r-inter", "r-isan"}
	if m, d := now.Month(), now.Day(); m == 12 && d >= 20 || m == 1 && d <= 5 {
		ids = append([]string{"r-nye"}, ids...)
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	out, l := []Pick{}, [][]Pick{}
	for _, id := range ids {
		for _, r := range ready {
			if r.ID != id {
				continue
			}
			c := []Pick{}
			for _, s := range y.readyLocked(r) {
				c = append(c, Pick{s, r.Name})
			}
			sort.SliceStable(c, func(i, j int) bool { return y.shown[c[i].VID] < y.shown[c[j].VID] })
			l = append(l, c)
		}
	}
	for i := 0; i < 4; i++ {
	next:
		for _, c := range l {
			if i >= len(c) || len(out) >= 12 {
				continue
			}
			for _, u := range used {
				if u.VID == c[i].VID || sameSong(c[i].Song, u) {
					continue next
				}
			}
			out, used = append(out, c[i]), append(used, c[i].Song)
		}
	}
	return out
}

type Pick struct {
	Song
	Why string `json:"why"`
}

// home แนะนำสามแถว: เข้ากับปาร์ตี้ตอนนี้ ตรงรสนิยมของคนที่เปิดดู และเพลงฮิต
func (y *YT) home(who string) any {
	pop := y.popular()
	y.readyFill()
	a := y.a
	a.mu.Lock()
	taken := []Song{}
	party := []Song{}
	if n := a.st.Now; n != nil {
		party, taken = append(party, *n), append(taken, *n)
	}
	for i := len(a.st.Queue) - 1; i >= 0; i-- { // เพลงที่เพิ่งเพิ่มบอกทิศทางของงานได้ดีสุด
		if s := a.st.Queue[i]; len(party) < 4 && s.ByID != "auto" {
			party = append(party, s)
		}
		taken = append(taken, a.st.Queue[i])
	}
	mine := []Song{}
	for i := len(a.st.Queue) - 1; i >= 0 && who != ""; i-- {
		if a.st.Queue[i].ByID == who {
			mine = append(mine, a.st.Queue[i])
		}
	}
	if n := a.st.Now; n != nil && who != "" && n.ByID == who {
		mine = append(mine, *n)
	}
	for i := len(a.history) - 1; i >= 0; i-- {
		s := a.history[i]
		if len(a.history)-i <= 20 {
			taken = append(taken, s)
		}
		if s.ByID != "auto" && len(party) < 7 {
			party = append(party, s)
		}
		if who != "" && s.ByID == who && len(mine) < 6 {
			mine = append(mine, s)
		}
	}
	if len(party) == 0 && who == "host" { // ยังไม่มีใครเพิ่มเพลง ใช้เพลงที่ชอบและเพลงที่เปิดบ่อย
		if i := a.setAtLocked(likeID); i >= 0 {
			party = append(party, a.cfg.Sets[i].Songs[:min(4, len(a.cfg.Sets[i].Songs))]...)
		}
		top := []Play{}
		for _, p := range a.cfg.Plays {
			if p.Count > p.Skips {
				top = append(top, *p)
			}
		}
		sort.Slice(top, func(i, j int) bool { return top[i].Count > top[j].Count })
		for _, p := range top[:min(4, len(top))] {
			party = append(party, p.Song)
		}
	}
	a.mu.Unlock()
	mine = mine[:min(6, len(mine))]
	used := append([]Song{}, taken...)
	row := func(seeds []Song, need float64) []Pick {
		out := []Pick{}
		if len(seeds) == 0 {
			return out
		}
		per := map[string]int{}
		l := y.rank(autoSeed{by: "home", own: who == "host", now: seeds[0], seeds: seeds, kara: seeds[0].Kara})
	next:
		for _, c := range l {
			if len(out) >= 12 || c.score < need {
				break
			}
			for _, u := range used {
				if sameSong(c.song, u) || sameSong(u, c.song) {
					continue next
				}
			}
			for k := range whoKeys(c.song) { // ไม่ให้ศิลปินเดียวกินทั้งแถว
				if per[k]++; per[k] > 2 {
					continue next
				}
			}
			out, used = append(out, Pick{c.song, c.why}), append(used, c.song)
		}
		return out
	}
	you := []Pick{}
	if len(mine) >= 2 {
		if you = row(mine, 4); len(you) < 3 {
			you, used = []Pick{}, append([]Song{}, taken...)
		}
	}
	picks := row(party, 2.5)
	if len(party) == 0 {
		picks = y.opening(time.Now(), used)
	}
	y.mu.Lock()
	for _, l := range [][]Pick{picks, you} {
		for _, p := range l {
			y.shown[p.VID]++ // ครั้งหน้าเปลี่ยนเพลงให้เห็นบ้าง
		}
	}
	y.mu.Unlock()
	hits := []Song{}
	in := map[string]bool{}
	for _, s := range used {
		in[s.VID] = true
	}
	for _, s := range pop {
		if !in[s.VID] && len(hits) < 20 {
			hits = append(hits, s)
		}
	}
	return map[string]any{"picks": picks, "you": you, "hits": hits}
}

// ---------- คลังเพลงจากช่องหรือเพลย์ลิสต์

func (y *YT) sources() any {
	y.mu.Lock()
	defer y.mu.Unlock()
	type row struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Count int    `json:"count"`
	}
	out := []row{}
	for _, s := range y.lib {
		out = append(out, row{s.ID, s.Title, len(s.Songs)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func (y *YT) sourceSongs(id string) []Song {
	y.mu.Lock()
	defer y.mu.Unlock()
	if s := y.lib[id]; s != nil {
		return y.usable(s.Songs)
	}
	return nil
}

// upgrade เติมแนวเพลงให้คลิปที่เก็บไว้ตั้งแต่รุ่น 1.0 (50 คลิปต่อ 1 หน่วย ไม่ใช้โควตาค้นหา)
func (y *YT) upgrade() {
	key := y.key()
	if key == "" {
		return
	}
	y.mu.Lock()
	ids := []string{}
	for id, c := range y.songs {
		if c.Songs[0].ChID == "" && len(ids) < 1000 {
			ids = append(ids, id)
		}
	}
	y.mu.Unlock()
	if len(ids) == 0 {
		return
	}
	if l, err := y.details(ids, key); err == nil {
		y.mu.Lock()
		y.remember(l)
		y.saveLocked()
		y.mu.Unlock()
	}
}

func (y *YT) removeSource(id string) {
	y.mu.Lock()
	delete(y.lib, id)
	y.saveLocked()
	y.mu.Unlock()
}

// fetchList ดึงเพลงจากลิงก์เพลย์ลิสต์หรือช่อง all คือจำนวนคลิปทั้งหมดก่อนตัดคลิปที่เล่นในแอปไม่ได้
func (y *YT) fetchList(raw string, pages int) (list, title string, songs []Song, all int, err error) {
	key := y.key()
	if key == "" {
		return "", "", nil, 0, fail(409, "ใส่ YouTube API key ก่อนครับ")
	}
	in := raw
	if !strings.Contains(in, "://") && strings.Contains(in, "youtube.com") {
		in = "https://" + in
	}
	if u, err := url.Parse(in); err == nil && u.Host != "" {
		list = u.Query().Get("list")
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if list == "" && parts[0] != "" {
			in = parts[0]
			if in == "channel" && len(parts) > 1 {
				in = parts[1]
			}
		}
	}
	if list == "" {
		q := url.Values{"part": {"snippet,contentDetails"}}
		if strings.HasPrefix(in, "UC") && len(in) == 24 {
			q.Set("id", in)
		} else if strings.HasPrefix(in, "@") {
			q.Set("forHandle", in)
		} else {
			return "", "", nil, 0, fail(400, "วางลิงก์เพลย์ลิสต์ หรือชื่อช่องแบบ @ชื่อช่อง")
		}
		var r struct {
			Items []struct {
				Snippet        struct{ Title string }
				ContentDetails struct{ RelatedPlaylists struct{ Uploads string } }
			}
		}
		if err := y.get("/channels", q, key, &r); err != nil {
			return "", "", nil, 0, err
		}
		if len(r.Items) == 0 {
			return "", "", nil, 0, fail(404, "ไม่พบช่องนี้")
		}
		list, title = r.Items[0].ContentDetails.RelatedPlaylists.Uploads, r.Items[0].Snippet.Title
	} else {
		var r struct {
			Items []struct{ Snippet struct{ Title string } }
		}
		if err := y.get("/playlists", url.Values{"part": {"snippet"}, "id": {list}}, key, &r); err != nil {
			return "", "", nil, 0, err
		}
		if len(r.Items) == 0 {
			return "", "", nil, 0, fail(404, "ไม่พบเพลย์ลิสต์นี้ หรือเป็นแบบส่วนตัว")
		}
		title = r.Items[0].Snippet.Title
	}
	ids, page, seen := []string{}, "", map[string]bool{}
	for n := 0; n < pages; n++ {
		q := url.Values{"part": {"contentDetails"}, "playlistId": {list}, "maxResults": {"50"}}
		if page != "" {
			q.Set("pageToken", page)
		}
		var r struct {
			NextPageToken string
			Items         []struct{ ContentDetails struct{ VideoID string } }
		}
		if err := y.get("/playlistItems", q, key, &r); err != nil {
			return "", "", nil, 0, err
		}
		for _, i := range r.Items {
			if v := i.ContentDetails.VideoID; vidRe.MatchString(v) && !seen[v] {
				seen[v] = true
				ids = append(ids, i.ContentDetails.VideoID)
			}
		}
		if page = r.NextPageToken; page == "" {
			break
		}
	}
	songs, err = y.details(ids, key)
	return list, title, songs, len(ids), err
}

func (y *YT) importSource(raw string) (int, error) {
	list, title, songs, _, err := y.fetchList(raw, 40) // สูงสุด 2,000 เพลงต่อแหล่ง
	if err != nil {
		return 0, err
	}
	y.mu.Lock()
	y.lib[list] = &Source{ID: list, URL: raw, Title: title, At: time.Now(), Songs: songs}
	y.saveLocked()
	y.mu.Unlock()
	return len(songs), nil
}

// playlistID อ่านรหัสเพลย์ลิสต์จากลิงก์ YouTube หรือ YouTube Music
func playlistID(raw string) (string, error) {
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fail(400, "ไม่พบเพลย์ลิสต์ในลิงก์นี้")
	}
	h, id := strings.ToLower(u.Hostname()), u.Query().Get("list")
	if id == "" || h != "youtu.be" && h != "youtube.com" && !strings.HasSuffix(h, ".youtube.com") {
		return "", fail(400, "ไม่พบเพลย์ลิสต์ในลิงก์นี้ ลิงก์ต้องมี list= อยู่ด้วย")
	}
	if strings.HasPrefix(id, "RD") || id == "WL" || id == "LL" || id == "LM" {
		return "", fail(409, "มิกซ์อัตโนมัติ ดูภายหลัง และเพลงที่ถูกใจ YouTube ไม่ให้โปรแกรมอื่นดึง เพิ่มทีละคลิปแทน")
	}
	return id, nil
}

// background ต่ออายุข้อมูลที่เก็บไว้ก่อนครบ 30 วัน และลบถ้าต่อไม่ได้
func (y *YT) background() {
	for {
		y.mu.Lock()
		old := []*Source{}
		for _, s := range y.lib {
			if time.Since(s.At) > 20*24*time.Hour {
				old = append(old, s)
			}
		}
		y.mu.Unlock()
		for _, s := range old {
			if _, err := y.importSource(s.URL); err != nil && time.Since(s.At) > keepFor {
				y.removeSource(s.ID)
			}
		}
		y.popular()
		y.upgrade()
		time.Sleep(6 * time.Hour)
	}
}

// ---------- สลับไปคลิปคาราโอเกะ

func (y *YT) findKaraoke(another bool) error {
	a := y.a
	a.mu.Lock()
	if a.st.Now == nil {
		a.mu.Unlock()
		return fail(409, "ยังไม่มีเพลงเล่นอยู่")
	}
	now, alts := *a.st.Now, len(a.st.Alts)
	if alts > 0 {
		if another {
			a.st.Alt = (a.st.Alt + 1) % alts
		}
		a.st.VocalOn = false
		a.changedLocked()
		a.mu.Unlock()
		return nil
	}
	a.mu.Unlock()
	if now.Kara {
		return fail(409, "คลิปนี้เป็นคาราโอเกะอยู่แล้ว")
	}
	l, _, err := y.search(strings.TrimSpace(cleanTitle(now.Title))+" คาราโอเกะ", "")
	if err != nil {
		return err
	}
	core := squash(songNames(now.Title)[0])
	type hit struct {
		id   string
		diff int
	}
	hits := []hit{}
	for _, s := range l {
		if !s.Kara || s.VID == now.VID || core == "" || !strings.Contains(squash(s.Title), core) {
			continue
		}
		d := s.Dur - now.Dur
		if d < 0 {
			d = -d
		}
		if now.Dur > 0 && d > 45 {
			continue
		}
		hits = append(hits, hit{s.VID, d})
	}
	if len(hits) == 0 {
		return fail(404, "ไม่พบคลิปคาราโอเกะของเพลงนี้ ใช้ปุ่ม Music Only บน AME2 แทน")
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].diff < hits[j].diff })
	ids := []string{}
	for _, h := range hits[:min(5, len(hits))] {
		ids = append(ids, h.id)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.Pairs[now.VID] = ids
	if a.st.Now != nil && a.st.Now.Key == now.Key {
		a.st.Alts, a.st.Alt, a.st.VocalOn = ids, 0, false
		a.changedLocked()
	}
	return nil
}

// ---------- ภาพปก (ส่งผ่านเครื่องหลักเพื่อให้หน้าเว็บอ่านสีได้)

func (y *YT) cover(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("vid")
	if !vidRe.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	y.mu.Lock()
	p, ok := y.covers[id]
	y.mu.Unlock()
	if !ok {
		res, err := y.hc.Get(y.img + "/" + id + "/mqdefault.jpg")
		if err != nil {
			http.Error(w, "", 502)
			return
		}
		defer res.Body.Close()
		b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		t := res.Header.Get("Content-Type")
		if err != nil || res.StatusCode != 200 || (t != "image/jpeg" && t != "image/png" && t != "image/webp") {
			http.Error(w, "", 502)
			return
		}
		p = pic{t, b}
		y.mu.Lock()
		if len(y.covers) > 800 {
			y.covers = map[string]pic{}
		}
		y.covers[id] = p
		y.mu.Unlock()
	}
	w.Header().Set("Content-Type", p.typ)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(p.data)
}

// squash เหลือเฉพาะตัวอักษรและตัวเลข ใช้เทียบชื่อเพลง (เก็บสระวรรณยุกต์ไทยไว้)
func squash(s string) string {
	s = strings.NewReplacer("เเ", "แ", "ํา", "ำ").Replace(s) // พิมพ์คนละแบบแต่หน้าตาเหมือนกัน
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
