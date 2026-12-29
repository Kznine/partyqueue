package main

import "time"

// เตรียมเนื้อร้องไว้ก่อนวันงาน หาทีละเพลงแล้วเก็บลงเครื่อง วันงานจึงขึ้นทันที

type lyrPrep struct {
	On    bool   `json:"on"`
	ID    string `json:"id"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
	stop  bool
}

// prepSongs คืนเพลงในชุด คลิปคาราโอเกะไม่ต้องหา เพราะมีเนื้อในคลิปแล้ว
func (y *YT) prepSongs(id string) []Song {
	l := []Song{}
	if id == "all" {
		for _, r := range ready {
			_, s := y.readySongs(r.ID)
			l = append(l, s...)
		}
	} else if isReady(id) {
		_, l = y.readySongs(id)
	}
	y.a.mu.Lock()
	for _, x := range y.a.cfg.Sets {
		if id == "all" || x.ID == id {
			l = append(l, x.Songs...)
		}
	}
	y.a.mu.Unlock()
	out := []Song{}
	for _, s := range plain(l) {
		if !s.Kara {
			out = append(out, s)
		}
	}
	return out
}

func (y *YT) prepView(id string) any {
	m := map[string]string{} // ok มีเวลา, plain มีแต่คำ, none หาไม่เจอ, ว่าง ยังไม่เคยหา
	for _, s := range y.prepSongs(id) {
		m[s.VID] = ""
		if l, ok := y.loadLyrics(s.VID); ok {
			m[s.VID] = l.Status
		}
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	return map[string]any{"songs": m, "run": y.prep}
}

func (y *YT) prepLyrics(c *ctx) (any, error) {
	if c.r.Method == "GET" {
		return y.prepView(c.r.URL.Query().Get("id")), nil
	}
	var in struct {
		ID   string
		Stop bool
	}
	if err := c.body(&in); err != nil {
		return nil, err
	}
	if in.Stop {
		y.mu.Lock()
		y.prep.stop = true
		y.mu.Unlock()
		return y.prepView(in.ID), nil
	}
	l := []Song{}
	for _, s := range y.prepSongs(in.ID) {
		if x, ok := y.loadLyrics(s.VID); !ok || x.Status == "none" && !x.Manual {
			l = append(l, s)
		}
	}
	y.mu.Lock()
	if y.prep.On {
		y.mu.Unlock()
		return nil, fail(409, "กำลังเตรียมเนื้อร้องอยู่แล้ว")
	}
	y.prep = lyrPrep{On: len(l) > 0, ID: in.ID, Total: len(l)}
	y.mu.Unlock()
	if len(l) > 0 {
		go y.runPrep(l)
	}
	return y.prepView(in.ID), nil
}

func (y *YT) runPrep(l []Song) {
	for _, s := range l {
		y.mu.Lock()
		stop := y.prep.stop
		y.mu.Unlock()
		if stop {
			break
		}
		y.retryLyrics(s)
		y.mu.Lock()
		y.prep.Done++
		y.mu.Unlock()
		time.Sleep(prepGap) // คลังเนื้อเป็นของฟรี ไม่รัวถาม
	}
	y.mu.Lock()
	y.prep.On = false
	y.mu.Unlock()
}

const prepGap = 400 * time.Millisecond
