package main

import (
	"testing"
	"time"
)

func eveApp(t *testing.T) *App {
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.st.AutoOff = true
	return a
}

func TestMidnight(t *testing.T) {
	a := eveApp(t)
	a.mu.Lock()
	defer a.mu.Unlock()
	T := time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local)
	at := func(d time.Duration) time.Duration { return a.eveStepLocked(T.Add(d)) }
	a.st.Now = &Song{Key: "x", VID: "singingNow1", Title: "ร้องอยู่", Dur: 240, By: "มายด์", ByID: "g1"}
	a.st.Queue = []Song{{Key: "y", VID: "nextSong001", ByID: "g2"}}
	a.st.StopAfter = true
	at(-time.Hour)
	if a.st.Eve.At != T.UnixMilli() || isEve(a.st.Now) {
		t.Fatal("ยังไม่ควรสลับเพลง", a.st.Eve)
	}
	a.pos, a.posAt = 100, time.Now()
	if d := at(-15*time.Second - 40*time.Millisecond); d != 40*time.Millisecond {
		t.Fatal("ควรตื่นตรงเวลา", d)
	}
	at(-15 * time.Second)
	if !a.st.Eve.Arm || !isEve(a.st.Now) || a.st.Now.VID != eveVID || len(a.st.Queue) != 2 || a.st.Queue[0].Key != "x" || a.st.Queue[0].From < 96 || a.st.Queue[0].From > 98 {
		t.Fatal("พักเพลงไม่ถูก", a.st.Eve, a.st.Queue)
	}
	a.nextLocked()
	if !isEve(a.st.Now) {
		t.Fatal("กดข้ามระหว่างนับไม่ได้")
	}
	a.eveBrokeLocked(150)
	if !isEve(a.st.Now) || a.st.Now.VID == eveVID || !a.st.Eve.Arm {
		t.Fatal("คลิปเสียต้องเปลี่ยนเพลง")
	}
	at(-10 * time.Millisecond)
	if a.st.Eve.Live {
		t.Fatal("เริ่มก่อนเวลา")
	}
	at(0)
	if !a.st.Eve.Live || a.st.Eve.Arm || !a.st.Playing {
		t.Fatal("ไม่เริ่มตอนเที่ยงคืน")
	}
	a.pos = 50
	at(2 * time.Minute)
	if !isEve(a.st.Now) || a.st.Eve.At != T.UnixMilli() {
		t.Fatal("เพลงเที่ยงคืนหาย")
	}
	a.nextLocked()
	if a.st.Now == nil || a.st.Now.Key != "x" || a.pos < 96 || len(a.st.Queue) != 1 || a.st.Eve.Live {
		t.Fatal("ไม่กลับไปเพลงเดิม", a.st.Now)
	}
	for _, d := range []time.Duration{2*time.Minute + time.Second, 4 * time.Minute, time.Hour} {
		at(d)
		if isEve(a.st.Now) || a.st.Eve.At != 0 {
			t.Fatal("ฉลองซ้ำ", d, a.st.Eve)
		}
	}
	if a.cfg.Plays[eveVID] != nil {
		t.Fatal("เพลงเที่ยงคืนไม่ควรนับเป็นเพลงโปรด")
	}
}

// ซ้อม แล้วของจริงต้องยังทำงาน และปิดโปรแกรมกลางการซ้อมไม่ค้าง
func TestRehearse(t *testing.T) {
	a := eveApp(t)
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local)
	a.st.Eve.Clock = now.Sub(time.Now()).Milliseconds()
	a.eveStepLocked(now)
	real := a.st.Eve.At
	a.st.VocalOn, a.st.Alts, a.st.Alt = false, []string{"kara1", "kara2"}, 1
	a.cfg.Pairs["singingNow1"] = a.st.Alts
	a.st.Now = &Song{Key: "x", VID: "singingNow1", Dur: 200}
	if err := a.eveControl("eveTry", "", true); err != nil {
		t.Fatal(err)
	}
	T := time.UnixMilli(a.st.Eve.At)
	a.eveStepLocked(T.Add(-14 * time.Second))
	a.eveStepLocked(T)
	if !a.st.Eve.Live || !isEve(a.st.Now) || a.st.Eve.Done != 0 {
		t.Fatal(a.st.Eve)
	}
	if err := a.eveControl("eveStop", "", true); err != nil {
		t.Fatal(err)
	}
	if a.st.Now.Key != "x" || a.st.VocalOn || a.st.Alt != 1 || len(a.history) != 0 {
		t.Fatal("ไม่กลับไปคลิปคาราโอเกะเดิม", a.st.Now, a.st.VocalOn, a.st.Alt)
	}
	a.eveStepLocked(T.Add(time.Second))
	if a.st.Eve.At != real {
		t.Fatal("ซ้อมแล้วของจริงหาย", a.st.Eve)
	}
	a.eveControl("eveTry", "", true)
	a.eveStepLocked(time.UnixMilli(a.st.Eve.At))
	a.save()
	b, _ := newApp(a.dir)
	if b.st.Eve.Try || b.st.Eve.Arm || isEve(b.st.Now) || b.st.Queue[0].Key != "x" {
		t.Fatal("ค้างอยู่ในการซ้อม")
	}
	b.eveStepLocked(time.UnixMilli(real + 20000)) // เปิดโปรแกรมช้าไป 20 วินาที
	if !b.st.Eve.Live || !isEve(b.st.Now) {
		t.Fatal("เปิดช้าแล้วไม่ฉลอง", b.st.Eve)
	}
	b.st.Eve.Off = true
}

func TestNewYearOnlyDecember(t *testing.T) {
	a := eveApp(t)
	a.eveStepLocked(time.Date(2026, 11, 30, 12, 0, 0, 0, time.Local))
	if a.st.Eve.At != 0 {
		t.Fatal(a.st.Eve)
	}
	a.st.Eve.Off = true
	a.eveStepLocked(time.Date(2026, 12, 31, 23, 59, 59, 0, time.Local))
	if a.st.Eve.At != 0 || a.st.Now != nil {
		t.Fatal("ปิดไว้แล้วต้องไม่ทำอะไร")
	}
	if d, ok := netClock(); ok {
		t.Log("เวลาคอมช้ากว่าจริง", d)
	}
}
