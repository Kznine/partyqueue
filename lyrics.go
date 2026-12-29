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
	"time"
)

type Line struct {
	T    float64 `json:"t"`
	Text string  `json:"text"`
	Gap  bool    `json:"gap,omitempty"` // มีบรรทัดว่างคั่นก่อนท่อนนี้
}

type Found struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
	Dur    int    `json:"dur"`
	Synced bool   `json:"synced"`
	Text   string `json:"-"`
	Raw    string `json:"raw,omitempty"`
}

type Lyrics struct {
	Status string          `json:"status"` // ok, plain, none, loading
	Lines  []Line          `json:"lines"`
	Name   string          `json:"name"`
	Artist string          `json:"artist"`
	Pick   int             `json:"pick"`
	Others []Found         `json:"others"`
	Manual bool            `json:"manual"`
	Dur    int             `json:"dur"`
	Taps   map[int]float64 `json:"taps,omitempty"` // ท่อนที่แตะบอกเวลาไว้
	V      int
	At     time.Time
}

var (
	bracketRe = regexp.MustCompile(`\[[^\]]*\]|【[^】]*】|\([^)]*\)|「|」`)
	noiseRe   = regexp.MustCompile(`(?i)official\s*(music\s*)?(video|audio|mv|m/v|lyric[s]?\s*video|teaser)?|\blyric[s]?\s*(video)?\b|\bm/?v\b|\baudio\b|\b(hd|hq|4k)\b|คาราโอเกะ|karaoke|instrumental|ตัดเสียงร้อง|เนื้อเพลง|เนื้อร้อง|cover(ed)? by.*$|\b(ft|feat)\.?\s.*$`)
	splitRe   = regexp.MustCompile(`\s+[-–—|:]\s+|\s*[|｜]\s*|\s+-|-\s+`)
	stampRe   = regexp.MustCompile(`\[(\d{1,3}):(\d{1,2}(?:[.:]\d{1,3})?)\]`)
	wordRe    = regexp.MustCompile(`<\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?>`)
	chanRe    = regexp.MustCompile(`(?i)official|channel|- topic|records?|music|entertainment`)
)

func cleanTitle(t string) string {
	c := noiseRe.ReplaceAllString(bracketRe.ReplaceAllString(t, " "), " ")
	c = strings.Trim(strings.Join(strings.Fields(c), " "), " -–—|:,.")
	if c == "" {
		return strings.TrimSpace(t)
	}
	return c
}

// songNames แยกชื่อคลิปเป็นส่วน ๆ เพราะบางช่องเขียน "เพลง - ศิลปิน" บางช่องสลับกัน
func songNames(t string) []string {
	out := []string{}
	for _, p := range splitRe.Split(cleanTitle(t), -1) {
		if p = strings.Trim(p, " -–—|:,."); squash(p) != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = []string{t}
	}
	return out
}

func parseLRC(s string) []Line {
	out := []Line{}
	for _, row := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		ms := stampRe.FindAllStringSubmatch(row, -1)
		if ms == nil {
			continue
		}
		text := strings.TrimSpace(wordRe.ReplaceAllString(stampRe.ReplaceAllString(row, ""), ""))
		for _, m := range ms {
			min, _ := strconv.ParseFloat(m[1], 64)
			sec, _ := strconv.ParseFloat(strings.Replace(m[2], ":", ".", 1), 64)
			out = append(out, Line{T: min*60 + sec, Text: text})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].T < out[j].T })
	return out
}

func parseText(s string) (string, []Line) {
	if l := parseLRC(s); len(l) > 1 {
		return "ok", l
	}
	out, gap := []Line{}, false
	for _, row := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if row = strings.TrimSpace(row); row != "" {
			out = append(out, Line{Text: row, Gap: gap && len(out) > 0})
		}
		gap = row == ""
	}
	if len(out) == 0 {
		return "none", out
	}
	return "plain", out
}

func (y *YT) lyrPath(id string) string {
	return filepath.Join(y.a.dir, "lyrics", id+".json")
}

func (y *YT) loadLyrics(id string) (*Lyrics, bool) {
	var l Lyrics
	if readJSON(y.lyrPath(id), &l) != nil {
		return nil, false
	}
	if l.V < lyricsVersion && !l.Manual { // จับคู่ด้วยวิธีเก่า หาใหม่ให้แม่นขึ้น
		return nil, false
	}
	if l.Status == "none" && !l.Manual && time.Since(l.At) > 24*time.Hour {
		return nil, false // เพลงที่เคยหาไม่เจอ ลองใหม่วันถัดไป
	}
	return &l, true
}

func (y *YT) storeLyrics(id string, l *Lyrics) error {
	if err := os.MkdirAll(filepath.Dir(y.lyrPath(id)), 0o700); err != nil {
		return err
	}
	l.At, l.V = time.Now(), lyricsVersion
	return writeJSON(y.lyrPath(id), l)
}

func (y *YT) lrcGet(q url.Values) ([]Found, error) {
	req, err := http.NewRequest("GET", y.lrc+"/search?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PartyQueue/1.0 (home karaoke queue)")
	res, err := y.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var rs []struct {
		ID           int
		TrackName    string
		ArtistName   string
		Duration     float64
		Instrumental bool
		PlainLyrics  string
		SyncedLyrics string
	}
	if res.StatusCode != 200 {
		return nil, fail(502, "ค้นเนื้อร้องไม่ได้")
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&rs); err != nil {
		return nil, err
	}
	out := []Found{}
	for _, r := range rs {
		f := Found{ID: r.ID, Name: r.TrackName, Artist: r.ArtistName, Dur: int(r.Duration), Synced: r.SyncedLyrics != ""}
		if f.Raw = r.SyncedLyrics; f.Raw == "" {
			f.Raw = r.PlainLyrics
		}
		if f.Raw != "" && !r.Instrumental {
			out = append(out, f)
		}
	}
	return out, nil
}

func (y *YT) retryLyrics(s Song) {
	if l, ok := y.loadLyrics(s.VID); ok && (l.Status != "none" || l.Manual) {
		return
	}
	_ = os.Remove(y.lyrPath(s.VID))
	y.prepareLyrics(s)
}

func (y *YT) prepareLyrics(s Song) {
	if _, ok := y.loadLyrics(s.VID); ok {
		return
	}
	y.mu.Lock()
	if y.lyrBusy[s.VID] {
		y.mu.Unlock()
		return
	}
	y.lyrBusy[s.VID] = true
	y.mu.Unlock()
	l, err := y.findLyrics(s)
	if err == nil {
		err = y.storeLyrics(s.VID, l)
	}
	if err != nil {
		log.Println("เนื้อร้อง:", err)
	}
	y.mu.Lock()
	delete(y.lyrBusy, s.VID)
	y.mu.Unlock()
	y.a.mu.Lock()
	if n := y.a.st.Now; n != nil && n.VID == s.VID {
		y.a.st.LyricsRev++
		y.a.changedLocked()
	}
	y.a.mu.Unlock()
}

func (y *YT) lyricsView() any {
	y.a.mu.Lock()
	var now *Song
	if y.a.st.Now != nil {
		c := *y.a.st.Now
		now = &c
	}
	off := y.a.cfg.Offsets[y.a.playingVIDLocked()]
	y.a.mu.Unlock()
	if now == nil {
		return map[string]any{"status": "none", "lines": []Line{}, "offset": 0}
	}
	l, ok := y.loadLyrics(now.VID)
	if !ok {
		y.mu.Lock()
		busy := y.lyrBusy[now.VID]
		y.mu.Unlock()
		st := "none"
		if busy {
			st = "loading"
		}
		return map[string]any{"status": st, "key": now.Key, "lines": []Line{}, "offset": off}
	}
	others := []Found{}
	for _, f := range l.Others {
		f.Raw = ""
		others = append(others, f)
	}
	if l.Status == "plain" {
		return map[string]any{"status": l.Status, "est": true, "taps": len(l.Taps), "key": now.Key, "by": now.ByID, "lines": guessTimes(l.Lines, float64(now.Dur), l.Taps), "name": l.Name, "artist": l.Artist, "pick": l.Pick, "others": others, "offset": off}
	}
	return map[string]any{"status": l.Status, "key": now.Key, "lines": l.Lines, "name": l.Name, "artist": l.Artist, "pick": l.Pick, "others": others, "offset": off, "loose": l.Dur > 0 && now.Dur > 0 && (l.Dur-now.Dur > 5 || now.Dur-l.Dur > 5)}
}

func (y *YT) setLyrics(c *ctx) (any, error) {
	var in struct {
		Text   string
		Pick   int
		Search string
		VID    string // จับเวลาเสร็จหลังเพลงเปลี่ยนไปแล้ว ก็ยังบันทึกให้ถูกเพลง
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	if in.VID != "" && !vidRe.MatchString(in.VID) {
		return nil, fail(400, "ไม่รู้จักเพลงนี้")
	}
	y.a.mu.Lock()
	if y.a.st.Now == nil && in.VID == "" {
		y.a.mu.Unlock()
		return nil, fail(409, "ยังไม่มีเพลงเล่นอยู่")
	}
	s := Song{VID: in.VID}
	if in.VID == "" {
		s = *y.a.st.Now
	}
	y.a.mu.Unlock()
	l, ok := y.loadLyrics(s.VID)
	if !ok {
		l = &Lyrics{Status: "none", Lines: []Line{}}
	}
	switch {
	case in.Search != "":
		fs, err := y.lrcGet(url.Values{"q": {cleanText(in.Search, 120)}})
		if err != nil {
			return nil, fail(502, "ค้นเนื้อร้องไม่ได้ ลองอีกครั้ง")
		}
		l.Others = fs[:min(12, len(fs))]
	case in.Pick != 0:
		for _, f := range l.Others {
			if f.ID == in.Pick {
				l.Status, l.Lines = parseText(f.Raw)
				l.Taps = nil
				l.Name, l.Artist, l.Pick, l.Dur, l.Manual = f.Name, f.Artist, f.ID, f.Dur, true
			}
		}
	default:
		l.Status, l.Lines = parseText(in.Text)
		l.Taps = nil
		l.Name, l.Artist, l.Pick, l.Dur, l.Manual = "", "", 0, 0, true
	}
	if err := y.storeLyrics(s.VID, l); err != nil {
		return nil, err
	}
	y.a.mu.Lock()
	y.a.st.LyricsRev++
	y.a.changedLocked()
	y.a.mu.Unlock()
	return y.lyricsView(), nil
}
