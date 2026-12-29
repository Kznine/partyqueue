package main

import (
	"math/rand/v2"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
)

// เล่นต่ออัตโนมัติเมื่อคิวหมด

const autoSearchLimit = 30 // กันโควตาค้นหาอีก 70 ครั้งไว้ให้คนในงาน

type Mood struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Query string `json:"query"`
}

var moods = []Mood{
	{"fun", "สนุก เต้นได้", "เพลงไทย สนุก เต้น official mv"},
	{"sad", "ช้าซึ้ง อกหัก", "เพลงไทย เศร้า อกหัก official mv"},
	{"luk", "ลูกทุ่ง หมอลำ", "เพลงลูกทุ่ง หมอลำ official mv"},
	{"all", "ร้องด้วยกัน", "เพลงไทย ยุค 90 official mv"},
	{"kara", "คาราโอเกะ", "คาราโอเกะ เพลงไทย"},
	{"inter", "สากล", "english pop hits official music video"},
}

func moodByID(id string) *Mood {
	for i := range moods {
		if moods[i].ID == id {
			return &moods[i]
		}
	}
	return nil
}

var (
	lukRe = regexp.MustCompile(`ลูกทุ่ง|หมอลำ|อีสาน|ลำซิ่ง`)
)

func thai(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Thai, r) })
}

// artists คืนชื่อที่น่าจะเป็นศิลปิน: ชื่อช่อง และทุกส่วนของชื่อคลิปที่ตรงกับช่อง
func artists(s Song) []string {
	out := []string{}
	if ch := squash(chanRe.ReplaceAllString(s.Channel, " ")); len([]rune(ch)) >= 2 && !s.Kara {
		out = append(out, ch)
	}
	for _, n := range whoSings(s) { // คลิปของค่าย ชื่อช่องไม่ใช่ศิลปิน
		for _, x := range allNames(n) {
			if len([]rune(x)) >= 2 {
				out = addOnce(out, x)
			}
		}
		out = addOnce(out, squash(n))
	}
	if n := songNames(s.Title); len(n) > 1 && !s.Kara {
		for _, p := range n[:2] {
			q := squash(p)
			if len(out) > 0 && (strings.Contains(out[0], q) || strings.Contains(q, out[0])) && len([]rune(q)) >= 3 {
				out = append(out, q)
			}
		}
	}
	return out
}

// artistName เลือกคำที่จะใช้ค้นหาศิลปิน
func artistName(s Song) string {
	if s.Kara {
		return ""
	}
	if w := whoSings(s); len(w) > 0 {
		return w[0]
	}
	if labelRe.MatchString(s.Channel) { // ค้นด้วยชื่อค่ายได้เพลงปนกันทุกแนว
		return ""
	}
	as := artists(s)
	for _, p := range songNames(s.Title) {
		q := squash(p)
		for _, a := range as {
			if len([]rune(q)) >= 3 && (strings.Contains(a, q) || strings.Contains(q, a)) {
				return p
			}
		}
	}
	return strings.Join(strings.Fields(strings.Trim(chanRe.ReplaceAllString(s.Channel, " "), " -")), " ")
}

// sameSong จับเพลงเดียวกันคนละคลิป เช่น MV กับเวอร์ชันแสดงสด
type songKey struct {
	names, by []string
	title     string
}

var songKeys sync.Map

func keyOf(s Song) songKey {
	k := s.VID + "\x00" + s.Title + "\x00" + s.Channel
	if v, ok := songKeys.Load(k); ok {
		return v.(songKey)
	}
	d := songKey{by: artists(s), title: squash(cleanTitle(s.Title))}
	for _, p := range songNames(s.Title) {
		if q := squash(p); len([]rune(q)) >= 4 {
			d.names = append(d.names, q)
		}
	}
	songKeys.Store(k, d)
	return d
}

func sameSong(a, b Song) bool {
	if a.VID == b.VID {
		return true
	}
	x, y := keyOf(a), keyOf(b)
next:
	for _, q := range x.names {
		if !strings.Contains(y.title, q) {
			continue
		}
		for _, l := range [][]string{x.by, y.by} {
			for _, n := range l {
				if strings.Contains(n, q) || strings.Contains(q, n) {
					continue next
				}
			}
		}
		return true
	}
	return false
}

func genres(s Song) map[string]bool {
	out := map[string]bool{}
	for _, g := range s.Genre {
		if g != "Music" && g != "Entertainment" && g != "Music_of_Asia" {
			out[g] = true
		}
	}
	if lukRe.MatchString(s.Title + s.Channel) {
		out["luk"] = true
	}
	return out
}

type autoSeed struct {
	own      bool // เจ้าของงานดูเอง เห็นเพลงที่ชอบและที่เคยเปิดได้
	by, mood string
	now      Song
	seeds    []Song // เพลงที่คนเลือกล่าสุด น้ำหนักมากไปน้อย
	recent   []Song
	kara     bool
}

func (a *App) seedLocked() (autoSeed, bool) {
	s := autoSeed{by: a.st.AutoBy, mood: a.st.AutoMood}
	all := append([]Song(nil), a.history...)
	if a.st.Now != nil {
		all = append(all, *a.st.Now)
	}
	if len(all) == 0 {
		return s, false
	}
	s.now = all[len(all)-1]
	s.seeds = []Song{s.now}
	for i := len(all) - 2; i >= 0 && len(s.seeds) < 4; i-- {
		if all[i].ByID != "auto" { // ยึดรสนิยมคนในงาน ไม่ให้เพลงอัตโนมัติพาไหลออกนอกแนว
			s.seeds = append(s.seeds, all[i])
		}
	}
	s.recent = all[max(0, len(all)-40):]
	s.kara = s.now.Kara
	return s, true
}

type autoPick struct {
	song  Song
	why   string
	score float64
}

func (y *YT) rank(sd autoSeed) []autoPick {
	plays, liked := map[string]Play{}, map[string]bool{}
	y.a.mu.Lock()
	for id, p := range y.a.cfg.Plays {
		plays[id] = *p
	}
	if i := y.a.setAtLocked(likeID); i >= 0 {
		for _, s := range y.a.cfg.Sets[i].Songs {
			liked[s.VID] = true
		}
	}
	y.a.mu.Unlock()
	y.mu.Lock()
	defer y.mu.Unlock()
	seedCats, seedWho := map[string]map[string]bool{}, make([]map[string]bool, len(sd.seeds))
	for i, x := range sd.seeds {
		seedCats[x.VID], seedWho[i] = catsOf(x), whoKeys(x)
	}
	pool, lib, together, hot := map[string]Song{}, map[string]bool{}, map[string]float64{}, map[string]bool{}
	for id, c := range y.songs {
		if !readyIDs[id] { // หมวดพร้อมใช้เข้ามาเฉพาะตอนที่คนเปิดเพลงในหมวดนั้น
			pool[id] = c.Songs[0]
		}
	}
	group := func(l []Song, w float64) { // เคยขึ้นในผลค้นหาหรือเพลย์ลิสต์เดียวกัน = น่าจะแนวเดียวกัน
		in := 0.0
		for _, s := range l {
			for i, x := range sd.seeds {
				if s.VID == x.VID {
					in = max(in, w/float64(i+1))
				}
			}
		}
		for _, s := range l {
			if _, ok := pool[s.VID]; !ok {
				pool[s.VID] = s
			}
			together[s.VID] = max(together[s.VID], in)
		}
	}
	for _, c := range y.cache {
		group(c.page(1), 2.5) // หน้าลึก ๆ ไกลจากคำค้นแล้ว
	}
	for _, r := range ready {
		l, on := []Song{}, false
		for _, s := range r.Songs {
			for _, x := range sd.seeds {
				on = on || x.VID == s.VID
			}
			if c, ok := y.songs[s.VID]; ok {
				l = append(l, c.Songs[0])
			} else if sd.by == "home" {
				l = append(l, s)
			}
		}
		for _, x := range sd.seeds { // ศิลปินอยู่หมวดเดียวกัน ก็นับว่าแนวเดียวกัน
			on = on || seedCats[x.VID][r.ID]
		}
		if on && (r.ID != "r-kara" || sd.kara) {
			group(l, 2.5)
		}
	}
	for _, src := range y.lib {
		w := 3.0
		if len(src.Songs) > 300 {
			w = 1
		}
		group(src.Songs, w)
		for _, s := range src.Songs {
			lib[s.VID] = true
		}
	}
	for _, s := range y.pop.Songs {
		hot[s.VID] = true
	}
	if sd.own { // หน้าแนะนำเลือกจากเพลงที่คนในบ้านเคยเปิดหรือกดชอบด้วย
		for id, p := range plays {
			if _, ok := pool[id]; !ok {
				pool[id] = p.Song
			}
		}
	}
	inMood := map[string]bool{}
	mood := moodByID(sd.mood)
	if mood != nil {
		for _, s := range y.cache[norm(mood.Query)].Songs {
			inMood[s.VID] = true
		}
	}
	out := []autoPick{}
	for id, s := range pool {
		if y.bad[id] || s.Dur < 90 && (s.Dur > 0 || sd.by != "home") || s.Dur > 480 || fillerRe.MatchString(s.Title) || isMix(s) || (s.Cat != "" && s.Cat != "10" && !s.Kara) {
			continue
		}
		wantKara := sd.kara || sd.mood == "kara" || sd.mood == "inter" && s.Kara
		if s.Kara != wantKara {
			continue
		}
		dup := false
		for _, r := range sd.recent {
			dup = dup || sameSong(s, r)
		}
		if dup {
			continue
		}
		p := autoPick{song: s, why: "ใกล้เคียงกัน"}
		artist, genre := 0.0, 0.0
		g, who, cats, name := genres(s), whoKeys(s), catsOf(s), ""
		for i, x := range sd.seeds {
			w := 1 / float64(i+1)
			if share(who, seedWho[i]) {
				if artist == 0 {
					name = strings.Join(whoSings(x), ", ")
				}
				artist = max(artist, 5*w)
			}
			if share(cats, seedCats[x.VID]) {
				genre = max(genre, 2.5*w)
			}
			for k := range genres(x) {
				if g[k] {
					genre = max(genre, 3*w)
				}
			}
		}
		genre = max(genre, together[id])
		if thai(s.Title+s.Channel) == thai(sd.now.Title+sd.now.Channel) {
			p.score += 1
		} else if mood == nil {
			p.score -= 4
		}
		switch sd.by {
		case "artist":
			p.score += artist*2 + genre*.5
			if artist == 0 {
				p.score -= 3
			}
		case "library":
			if !lib[id] {
				continue
			}
			p.score += 5 + artist*.3 + genre*.5
		case "mood":
			if mood != nil {
				if !inMood[id] {
					continue
				}
				p.score += 6
			} else {
				p.score += genre*2 + artist*.3
			}
		default:
			p.score += artist + genre*1.3
			// ผสม: ไม่ให้ช่องเดียวเล่นติดกันเกินสองเพลง
			if n := len(sd.recent); n > 1 && share(who, whoKeys(sd.recent[n-1])) && share(who, whoKeys(sd.recent[n-2])) {
				p.score -= 5
			}
		}
		if hot[id] {
			p.score += .8
		}
		pl := plays[id]
		p.score += min(1.5, float64(pl.Count)*.5) - min(6, float64(pl.Skips)*2) // เพลงที่เคยถูกข้าม ค่อย ๆ หายไป
		if liked[id] {
			p.score += 1.5
		}
		if sd.by == "home" {
			p.score -= min(1.2, float64(y.shown[id])*.2)
		}
		switch {
		case sd.by == "library":
			p.why = "จากคลังเพลงของงาน"
		case mood != nil && sd.by == "mood":
			p.why = mood.Name
		case artist >= 2.5:
			p.why = "ศิลปินเดียวกัน"
			if sd.by == "home" && name != "" {
				p.why = "เพราะมีเพลงของ " + name
			}
		case sd.own && liked[id]:
			p.why = "เพลงที่กดชอบไว้"
		case sd.own && pl.Count >= 2:
			p.why = "เปิดบ่อยที่นี่"
		case genre >= 1:
			p.why = "แนวเดียวกัน"
		case hot[id]:
			p.why = "กำลังฮิตในไทย"
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score > out[j].score
		}
		return out[i].song.VID < out[j].song.VID
	})
	return out
}

// queries คือคำที่จะค้นเพิ่มเมื่อเพลงในเครื่องยังมีให้เลือกไม่พอ
func (sd autoSeed) queries() []string {
	name := artistName(sd.now)
	byArtist, like := "", ""
	if name != "" {
		byArtist = name + " official mv"
		if !thai(sd.now.Title + sd.now.Channel) {
			byArtist = name + " official video"
		}
		like = "เพลงแนวเดียวกับ " + name
	}
	g := genres(sd.now)
	switch {
	case sd.kara:
		like = moodByID("kara").Query
	case g["luk"]:
		like = moodByID("luk").Query
	}
	var q []string
	switch sd.by {
	case "artist":
		q = []string{byArtist}
	case "library":
		return nil
	case "mood":
		if m := moodByID(sd.mood); m != nil {
			return []string{m.Query}
		}
		q = []string{like}
	default:
		q = []string{byArtist, like}
	}
	out := []string{}
	for _, x := range q {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

func (a *App) autoMaySearch() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cfg.AutoDay != quotaDay() {
		a.cfg.AutoDay, a.cfg.AutoUsed = quotaDay(), 0
	}
	return a.cfg.APIKey != "" && a.cfg.AutoUsed < autoSearchLimit
}

func (y *YT) choose(sd autoSeed, not string) *autoPick {
	good := func() []autoPick {
		out := []autoPick{}
		for _, p := range y.rank(sd) {
			if p.song.VID != not {
				out = append(out, p)
			}
		}
		return out
	}
	l := good()
	strong := func() int {
		n := 0
		for _, p := range l {
			if p.score >= 4 {
				n++
			}
		}
		return n
	}
	// ช่องของศิลปินเองให้เพลงตรงที่สุด และไม่กินโควตาค้นหา
	if (sd.by == "artist" || sd.by == "mix") && strong() < 8 && ownChannel(sd.now) && chIDRe.MatchString(sd.now.ChID) {
		if _, err := y.artistSongs(sd.now.ChID); err == nil {
			l = good()
		}
	}
	for _, q := range sd.queries() {
		if strong() >= 5 {
			break
		}
		y.mu.Lock()
		_, known := y.cache[norm(q)]
		y.mu.Unlock()
		if !known && !y.a.autoMaySearch() {
			continue
		}
		if _, hit, err := y.search(q, ""); err != nil {
			break
		} else if !hit {
			y.a.mu.Lock()
			y.a.cfg.AutoUsed++
			y.a.mu.Unlock()
		}
		l = good()
	}
	if len(l) == 0 { // เล่นไปหมดแล้ว ยอมวนเพลงเก่า แต่ไม่ซ้ำสองเพลงล่าสุด
		sd.recent = sd.recent[max(0, len(sd.recent)-2):]
		if l = good(); len(l) == 0 {
			sd.by, sd.mood = "mix", ""
			l = good()
		}
	}
	if len(l) == 0 {
		return nil
	}
	// สุ่มจากกลุ่มคะแนนนำ เพื่อไม่ให้ลำดับซ้ำทุกงาน
	n := 1
	for n < len(l) && n < 6 && l[n].score >= l[0].score-2 {
		n++
	}
	p := l[rand.IntN(n)]
	return &p
}

// refreshAuto เตรียมเพลงถัดไปไว้ล่วงหน้า เพลงจึงต่อกันโดยไม่มีช่วงเงียบ
func (a *App) refreshAuto(change bool) {
	a.autoMu.Lock()
	defer a.autoMu.Unlock()
	for try := 0; try < 3; try++ {
		a.mu.Lock()
		sd, ok := a.seedLocked()
		off := a.st.AutoOff
		gen := a.autoGen
		not := ""
		if change && a.st.Up != nil {
			not = a.st.Up.VID
		}
		a.mu.Unlock()
		if off {
			return
		}
		if !ok { // ยังไม่เคยมีเพลงในงาน เริ่มจากแนวที่เลือก หรือเพลงฮิต
			if m := moodByID(sd.mood); m != nil && sd.by == "mood" {
				_, _, _ = a.yt.search(m.Query, "")
			}
			if l := a.yt.popular(); len(l) > 0 {
				sd.now = l[0]
			}
		}
		p := a.yt.choose(sd, not)
		a.mu.Lock()
		if gen != a.autoGen { // ระหว่างเลือก เพลงหรือการตั้งค่าเปลี่ยนไปแล้ว
			a.mu.Unlock()
			continue
		}
		a.st.Up = nil
		if p != nil {
			s := p.song
			s.Key, s.By, s.ByID, s.Why = randHex(6), "เล่นอัตโนมัติ", "auto", p.why
			a.st.Up = &s
			go a.yt.prepareLyrics(s)
			if a.autoWait && a.st.Now == nil && len(a.st.Queue) == 0 {
				a.nextLocked()
			}
		} else if a.autoWait {
			a.toastLocked("ยังหาเพลงเล่นต่อเองไม่ได้ เพิ่มเพลงแรกให้ก่อน")
		}
		a.autoWait = false
		a.changedLocked()
		a.mu.Unlock()
		return
	}
}

func (a *App) autoDirtyLocked() {
	a.autoGen++
	if len(a.st.Queue) > 0 { // ยังมีคิวอยู่ ไม่ต้องเปลืองโควตาหาเพลง
		a.st.Up = nil
		return
	}
	go a.refreshAuto(false)
}
