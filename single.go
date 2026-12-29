package main

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// แยกคลิปเพลงเดี่ยวออกจากคลิปรวมเพลง

var (
	mixRe = regexp.MustCompile(`(?i)รวมเพลง|รวมฮิต|รวมเพลย์|เพลย์ลิสต์|ฟังยาว|ฟังเพลิน.*ยาว|อัลบั้มเต็ม|เต็มอัลบั้ม|non[\s-]?stop|นอนสต็อป|play\s?list|full album|compilation|mixtape|long\s?play|ชั่วโมง|\b\d+\s*(hours?|hrs?)\b|\bhour (loop|version)\b`)
	// คำที่เพลงเดี่ยวก็ใช้ได้ จึงนับเป็นคลิปรวมเฉพาะเมื่อคลิปยาวผิดปกติ
	maybeMixRe = regexp.MustCompile(`(?i)ต่อเนื่อง|เมดเลย์|medley|best of|greatest hits|\btop\s*\d+|\d+\s*เพลง|เพลงฮิต|เพลงเพราะ|เพลงดัง|\bmix\b|รวม`)
	askMixRe   = regexp.MustCompile(`(?i)รวม|เมดเลย์|medley|non[\s-]?stop|play\s?list|เพลย์ลิสต์|อัลบั้ม|album|ชั่วโมง|hour|\bmix\b|ต่อเนื่อง`)
	fillerRe   = regexp.MustCompile(`(?i)teaser|reaction|รีแอค|เบื้องหลัง|behind the|สอนร้อง|สอนเล่น|สอนเต้น|คอร์ด|tutorial|trailer|interview|สัมภาษณ์|#shorts|\bdance practice\b`)
	chIDRe     = regexp.MustCompile(`^UC[A-Za-z0-9_-]{22}$`)
)

const noMix = " -รวมเพลง -รวมฮิต -เพลย์ลิสต์ -playlist -nonstop -ต่อเนื่อง"

func isMix(s Song) bool {
	return s.Dur > 600 || mixRe.MatchString(s.Title) || (s.Dur > 390 && maybeMixRe.MatchString(s.Title))
}

func singles(l []Song) (one, mix []Song) {
	one, mix = []Song{}, []Song{}
	for _, s := range l {
		switch {
		case isMix(s):
			mix = append(mix, s)
		case s.Dur > 0 && s.Dur < 60: // คลิปสั้น ไม่ใช่เพลงเต็ม
		default:
			one = append(one, s)
		}
	}
	return
}

// ownChannel บอกว่าช่องนี้น่าจะเป็นของศิลปินเอง ไม่ใช่ค่ายหรือช่องรวมเพลง
func ownChannel(s Song) bool {
	ch := squash(chanRe.ReplaceAllString(s.Channel, " "))
	if s.Kara || len([]rune(ch)) < 2 {
		return false
	}
	for _, p := range songNames(s.Title) {
		if q := squash(p); len([]rune(q)) >= 2 && overlap(q, ch) {
			return true
		}
	}
	return strings.HasSuffix(s.Channel, " - Topic")
}

// tidy ขยับคลิปของศิลปินเองขึ้น และดันคลิปที่ไม่ใช่เพลงลง โดยยังยึดลำดับของ YouTube เป็นหลัก
func tidy(l []Song, q string) []Song {
	nq := squash(q)
	type item struct {
		s Song
		p float64
	}
	it := make([]item, len(l))
	for i, s := range l {
		p := float64(i)
		if ownChannel(s) {
			p -= 7
		}
		if ch := squash(chanRe.ReplaceAllString(s.Channel, " ")); overlap(nq, ch) {
			p -= 5
		}
		if s.Cat != "" && s.Cat != "10" && !s.Kara {
			p += 8
		}
		if fillerRe.MatchString(s.Title) && !fillerRe.MatchString(q) {
			p += 25
		}
		it[i] = item{s, p}
	}
	sort.SliceStable(it, func(i, j int) bool { return it[i].p < it[j].p })
	out := make([]Song, len(it))
	for i := range it {
		out[i] = it[i].s
	}
	return out
}

// artistSongs ดึงเพลงจากช่องของศิลปินโดยตรง ใช้โควตาทั่วไปไม่กี่หน่วย ไม่กินโควตาค้นหา
func (y *YT) artistSongs(ch string) ([]Song, error) {
	if !chIDRe.MatchString(ch) {
		return nil, fail(400, "ไม่พบช่องนี้")
	}
	k := "ch:" + ch
	y.mu.Lock()
	c, ok := y.cache[k]
	y.mu.Unlock()
	if !ok || time.Since(c.At) > 7*24*time.Hour {
		key := y.key()
		if key == "" {
			return nil, fail(409, "ใส่ YouTube API key ก่อนครับ")
		}
		ids, page := []string{}, ""
		for range 10 { // หน้าละ 50 คลิป ใช้โควตาทั่วไปหน้าละ 2 หน่วย
			q := url.Values{"part": {"contentDetails"}, "playlistId": {"UU" + ch[2:]}, "maxResults": {"50"}}
			if page != "" {
				q.Set("pageToken", page)
			}
			var r struct {
				NextPageToken string
				Items         []struct{ ContentDetails struct{ VideoID string } }
			}
			if err := y.get("/playlistItems", q, key, &r); err != nil {
				return nil, err
			}
			for _, i := range r.Items {
				if vidRe.MatchString(i.ContentDetails.VideoID) {
					ids = append(ids, i.ContentDetails.VideoID)
				}
			}
			if page = r.NextPageToken; page == "" {
				break
			}
		}
		l, err := y.details(ids, key)
		if err != nil {
			return nil, err
		}
		c = cached{At: time.Now(), Songs: l}
		y.mu.Lock()
		y.cache[k] = c
		y.remember(l)
		y.saveLocked()
		y.mu.Unlock()
	}
	y.mu.Lock()
	one, _ := singles(y.usable(c.Songs))
	y.mu.Unlock()
	out := []Song{}
	for _, s := range one {
		if !fillerRe.MatchString(s.Title) && (s.Cat == "" || s.Cat == "10" || s.Kara) {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Views > out[j].Views })
	return out, nil
}
