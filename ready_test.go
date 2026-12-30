package main

import "testing"

func TestModded(t *testing.T) {
	a, _ := newApp(t.TempDir())
	a.yt.mu.Lock()
	base := len(ready[3].Songs)
	a.yt.mu.Unlock()
	id, first := ready[3].ID, ready[3].Songs[0]
	do := func(do, name, vid string, s Song) {
		t.Helper()
		if _, err := a.modReady(id, do, name, vid, s); err != nil {
			t.Fatal(err)
		}
	}
	do("drop", "", first.VID, Song{})
	do("drop", "", first.VID, Song{})
	do("add", "", "", Song{VID: "newSong0001", Title: "ใหม่"})
	do("rename", "ของฉัน", "", Song{})
	n, l := a.yt.readySongs(id)
	if n != "ของฉัน" || len(l) != base || l[0].VID == first.VID || l[base-1].VID != "newSong0001" {
		t.Error(n, len(l), base)
	}
	do("add", "", first.VID, first) // เอาเพลงเดิมกลับมา อยู่ที่เดิม ไม่ซ้ำ
	if _, l = a.yt.readySongs(id); len(l) != base+1 || l[0].VID != first.VID || len(a.cfg.Mods[0].Songs) != 1 {
		t.Error(len(l), a.cfg.Mods)
	}
	do("reset", "", "", Song{})
	if n, l = a.yt.readySongs(id); n != ready[3].Name || len(l) != base || len(a.cfg.Mods) != 0 || len(ready[3].Songs) != base {
		t.Error("คืนค่าเดิม", n, len(l))
	}
	if _, err := a.modReady("r-x", "rename", "x", "", Song{}); err == nil {
		t.Error("ไม่มีหมวดนี้")
	}
}
