package main

import (
	"testing"
	"time"
)

func TestWheel(t *testing.T) {
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wheelPace = .001
	defer func() { wheelPace = 1 }()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.st.Eve.Off = true
	if a.wheelSpinLocked("who", "", false) == nil {
		t.Fatal("ไม่มีชื่อต้องหมุนไม่ได้")
	}
	names := []string{"ก", "ข", "ค", "ง"}
	for _, n := range names {
		a.cfg.Wheel.Names = append(a.cfg.Wheel.Names, WheelItem{T: n})
	}
	a.cfg.Guests["x"] = &Guest{ID: "g1", Name: "ก", Seen: time.Now()} // ชื่อซ้ำกับที่พิมพ์ไว้
	if l := a.wheelNamesLocked(); len(l) != 4 {
		t.Fatal(l)
	}
	n := map[string]int{}
	for range 4000 {
		if err := a.wheelSpinLocked("who", "", false); err != nil {
			t.Fatal(err)
		}
		n[a.st.Wheel.List[a.st.Wheel.Pick]]++
	}
	for _, x := range names {
		if n[x] < 850 || n[x] > 1150 {
			t.Fatal("โอกาสไม่เท่ากัน", n)
		}
	}
	a.cfg.Wheel.Once = true
	for range 3 { // ไม่ซ้ำจนครบ แล้วเริ่มรอบใหม่เอง
		got := map[string]bool{}
		for range 4 {
			_ = a.wheelSpinLocked("who", "", false)
			got[a.st.Wheel.List[a.st.Wheel.Pick]] = true
		}
		if len(got) != 4 {
			t.Fatal("ซ้ำคนเดิม", got)
		}
	}
	_ = a.wheelSpinLocked("who", "", true)
	who := a.st.Wheel.List[a.st.Wheel.Pick]
	a.mu.Unlock()
	time.Sleep(30 * time.Millisecond)
	a.mu.Lock()
	if w := a.st.Wheel; w == nil || w.Kind != "what" || w.Who != who || len(w.Kinds) != len(w.List) {
		t.Fatal("ต้องต่อด้วยรางวัลของคนเดิม", w)
	}
	a.mu.Unlock()
	time.Sleep(120 * time.Millisecond)
	a.mu.Lock()
	if a.st.Wheel != nil {
		t.Fatal("ต้องกลับหน้าปกติเอง")
	}
	a.st.Eve = Eve{At: a.eveNowLocked().Add(100 * time.Second).UnixMilli()}
	if a.wheelSpinLocked("what", "", false) == nil {
		t.Fatal("ใกล้เที่ยงคืนต้องหมุนไม่ได้")
	}
	for s, k := range map[string]string{"3 ช็อต": "drink", "50 บาท": "cash", "ร้องคู่": "game"} {
		if wheelKind(s) != k {
			t.Error(s)
		}
	}
}
