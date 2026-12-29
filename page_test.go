package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSongsOnly(t *testing.T) {
	for _, c := range []struct {
		s    Song
		q    string
		want bool
	}{
		{Song{Title: "คู่กัด", Cat: "10"}, "", true},
		{Song{Title: "คู่กัด คาราโอเกะ", Cat: "22", Kara: true}, "", true},
		{Song{Title: "คู่กัด แสดงสด", Cat: "24", Genre: []string{"Music", "Pop_music"}}, "", true},
		{Song{Title: "เล่นเกมกับคู่กัด", Cat: "20", Genre: []string{"Video_game_culture"}}, "", false},
		{Song{Title: "ข่าวเช้า", Cat: "25"}, "", false},
		{Song{Title: "คู่กัด reaction", Cat: "24", Genre: []string{"Music"}}, "", false},
		{Song{Title: "สอนเล่น คู่กัด คอร์ด", Cat: "10"}, "คอร์ด คู่กัด", true},
		{Song{Title: "วางลิงก์มา ไม่รู้หมวด"}, "", true},
	} {
		if got := len(songsOnly([]Song{c.s}, c.q)) == 1; got != c.want {
			t.Error(c.s.Title, got)
		}
	}
	if askParams("คู่กัด", "").Get("videoCategoryId") != "10" || askParams("คู่กัด คาราโอเกะ", "").Has("videoCategoryId") || askParams("คู่กัด แสดงสด", "x").Get("pageToken") != "x" {
		t.Error("ตัวกรองหมวดเพลง")
	}
}

func TestPages(t *testing.T) {
	asks := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search" {
			asks++
			p, items := r.URL.Query().Get("pageToken"), []any{}
			for i := range 50 {
				items = append(items, map[string]any{"id": map[string]any{"videoId": fmt.Sprintf("vvx%08d", i+len(p)*50)}})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"nextPageToken": p + "n", "items": items})
			return
		}
		items := []any{}
		for _, id := range r.URL.Query()["id"] {
			for i := 0; i+11 <= len(id); i += 12 {
				items = append(items, map[string]any{"id": id[i : i+11], "snippet": map[string]any{"title": "เพลง " + id[i:i+11], "categoryId": "10"}, "contentDetails": map[string]any{"duration": "PT3M"}})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
	}))
	defer srv.Close()
	a, _ := newApp(t.TempDir())
	a.yt.api, a.cfg.APIKey = srv.URL, "k"
	y := a.yt
	get := func(n int, host bool) SearchPage {
		p, err := y.morePage("อะไรสักอย่าง", n, host)
		if err != nil {
			t.Fatal(n, err)
		}
		return p
	}
	if _, err := y.morePage("ไม่เคยค้น", 3, true); err == nil {
		t.Error("ต้องค้นหน้าแรกก่อน")
	}
	p, err := y.firstPage("อะไรสักอย่าง", "")
	if err != nil || len(p.Songs) != 50 || p.Next != 2 || !p.Free {
		t.Fatal(err, len(p.Songs), p.Next)
	}
	if p = get(2, false); p.Next != 3 || p.Free || asks != 1 {
		t.Error("หน้าสองต้องไม่ใช้โควตา", p.Next, asks)
	}
	if p = get(3, false); len(p.Songs) != 50 || p.Next != 4 || asks != 2 || a.cfg.QuotaUsed != 2 {
		t.Error("หน้าสาม", len(p.Songs), p.Next, asks)
	}
	if p = get(3, false); len(p.Songs) != 50 || asks != 2 || p.Free {
		t.Error("เลื่อนดูซ้ำต้องไม่เสียเพิ่ม", asks)
	}
	if p, _ = y.firstPage("อะไรสักอย่าง", ""); len(p.Songs) != 50 || asks != 2 {
		t.Error("หน้าแรกต้องไม่ปนหน้าหลัง", len(p.Songs))
	}
	a.cfg.QuotaUsed = searchLimit - keepAsks
	if p = get(4, false); p.Note == "" || asks != 2 || p.Next != 0 {
		t.Error("ต้องเก็บโควตาไว้ค้นคำใหม่", p.Note, asks)
	}
	if p = get(4, true); len(p.Songs) != 50 || asks != 3 {
		t.Error("เจ้าของงานเลื่อนต่อได้", p.Note)
	}
	for n := 5; n <= maxPages+1; n++ {
		p = get(n, true)
	}
	if p.Next != 0 {
		t.Error("ต้องมีที่สิ้นสุด")
	}
	c := y.cache[norm("อะไรสักอย่าง")]
	c.Ends, c.Next, c.Songs, asks = nil, "", c.Songs[:50], 0 // ผลที่เก็บจากรุ่นก่อน
	y.cache[norm("อะไรสักอย่าง")] = c
	if p = get(3, true); len(p.Songs) != 50 || asks != 2 {
		t.Error("ผลจากรุ่นก่อนต้องเลื่อนต่อได้", len(p.Songs), asks)
	}
}
