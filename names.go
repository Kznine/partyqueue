package main

import (
	"regexp"
	"strings"
	"sync"
	"unicode"
)

// ใครเป็นศิลปินของคลิป: ช่องค่ายเพลงมีหลายร้อยศิลปิน ใช้ชื่อช่องแทนศิลปินไม่ได้

// aliases ชื่อเดียวกันหลายแบบ ตัวแรกคือชื่อที่แสดง
var aliases = [][]string{
	{"LOSO", "โลโซ", "เสก โลโซ", "sek loso"}, {"bodyslam", "บอดี้สแลม", "บอดีสแลม", "body slam"}, {"Potato", "โปเตโต้", "โปเตโต"}, {"BIG ASS", "บิ๊กแอส", "bigass"},
	{"COCKTAIL", "ค็อกเทล", "คอกเทล"}, {"LABANOON", "ลาบานูน"}, {"PALMY", "ปาล์มมี่", "ปาลมมี่"}, {"KLEAR", "เคลียร์"}, {"Getsunova", "เก็ตสึโนวา", "เก็ทสึโนวา"},
	{"Silly Fools", "ซิลลี่ฟูลส์", "ซิลลี่ ฟูล", "sillyfools"}, {"Tattoo Colour", "แทททู คัลเลอร์", "แทตทูคัลเลอร์", "tattoo color"}, {"Three Man Down", "ทรีแมนดาวน์", "3 man down"},
	{"Tilly Birds", "ทิลลี่ เบิร์ดส", "ทิลลี่เบิร์ด"}, {"Paper Planes", "เปเปอร์ เพลนส์", "เปเปอร์เพลน"}, {"YOUNGOHM", "ยังโอม", "young ohm"}, {"Scrubb", "สครับบ์", "สครับ"},
	{"Moderndog", "โมเดิร์นด็อก", "โมเดิร์นดอก", "modern dog"}, {"ดา เอ็นโดรฟิน", "da endorphine", "endorphine", "เอ็นโดรฟิน"}, {"TaitosmitH", "ไททศมิตร", "ไททอสมิธ"},
	{"คาราบาว", "carabao", "แอ๊ด คาราบาว"}, {"เบิร์ด ธงไชย", "ธงไชย แมคอินไตย์", "เบิร์ด ธงไชย แมคอินไตย์", "bird thongchai", "พี่เบิร์ด"}, {"โจอี้ ภูวศิษฐ์", "joey phuwasit"},
	{"Joey Boy", "โจอี้บอย", "โจอี้ บอย"}, {"4EVE", "โฟร์อีฟ"}, {"Raptor", "แร็พเตอร์", "แรพเตอร์"}, {"อัสนี-วสันต์", "อัสนี & วสันต์", "อัสนี วสันต์", "อัสนี โชติกุล", "วสันต์ โชติกุล", "asanee wasan"},
	{"ใหม่ เจริญปุระ", "mai charoenpura"}, {"เจ เจตริน", "เจ เจตริน วรรธนะสิน", "jetrin"}, {"ทาทา ยัง", "tata young"}, {"คริสติน่า อากีล่าร์", "คริสติน่า", "christina aguilar"},
	{"ไผ่ พงศธร", "phai phongsathon"}, {"ก้อง ห้วยไร่", "kong huayrai"}, {"ลำไย ไหทองคำ", "lamyai"}, {"พุ่มพวง ดวงจันทร์", "pumpuang"}, {"จินตหรา พูนลาภ", "jintara poonlarp"},
	{"ABBA", "แอ๊บบ้า", "แอบบ้า"}, {"Queen", "ควีน"}, {"Oasis", "โอเอซิส"}, {"BTS", "บีทีเอส", "방탄소년단"}, {"Taylor Swift", "เทย์เลอร์ สวิฟต์", "เทเลอร์ สวิฟ"}, {"Bruno Mars", "บรูโน มาร์ส", "บรูโน่ มาร์"},
	{"Maroon 5", "มารูนไฟว์"}, {"ROSÉ", "โรเซ่", "rose blackpink"}, {"BLACKPINK", "แบล็กพิงก์", "แบล็คพิงค์"}, {"LISA", "ลิซ่า"}, {"JENNIE", "เจนนี่", "เจนนี่ แบล็กพิงก์", "เจนนี่ คิม", "jennie kim", "jennie blackpink", "jennierubyjane", "제니"}, {"PiXXiE", "พิกซี่"}, {"PROXIE", "พร็อกซี่"}, {"aespa", "เอสป้า", "에스파"}, {"LE SSERAFIM", "เลอเซราฟิม", "르세라핌"}, {"ใบเตย", "ใบเตย อาร์สยาม"}, {"Girly Berry", "เกิร์ลลี่ เบอร์รี่"}, {"Bon Jovi", "บอนโจวี"}, {"PSY", "ไซ"}, {"Avicii", "อาวีชี"},
	{"Slot Machine", "สล็อตแมชชีน"}, {"Lomosonic", "โลโมโซนิค"}, {"Polycat", "โพลีแคท"}, {"Atom ชนกันต์", "อะตอม ชนกันต์", "atom chanakan"}, {"NONT TANONT", "นนท์ ธนนท์", "non tanont"}, {"INK WARUNTORN", "อิ้งค์ วรันธร"},
	{"Jeff Satur", "เจฟ ซาเตอร์"}, {"BOWKYLION", "โบกี้ไลออน"}, {"PROXIE", "พร็อกซี"}, {"MILLI", "มิลลิ"}, {"F.HERO", "ฟักกลิ้ง ฮีโร่"}, {"Clash", "แคลช"}, {"Zeal", "ซีล"}, {"Retrospect", "เรโทรสเปกต์"},
	{"Stamp อภิวัชร์", "แสตมป์ อภิวัชร์", "stamp apiwat"}, {"Room 39", "รูมเธอร์ตี้ไนน์"}, {"Musketeers", "มัสเกตเทียร์"}, {"The TOYS", "เดอะทอยส์"}, {"Safeplanet", "เซฟแพลนเน็ต"}, {"Season Five", "ซีซันไฟฟ์"},
}

var (
	labelRe  = regexp.MustCompile(`(?i)grammy|gmm|genie|genelab|white\s?music|rsiam|อาร์สยาม|\brs\b|rsmusic|kita|bakery|small\s?room|kamikaze|muzik\s?move|warner|\bsony\b|universal|spicy\s?disc|me\s?records|what\s?the\s?duck|loveis|topline|ท็อปไลน์|rose media|โรส มีเดีย|metro|hybe|\bsmtown\b|jyp|karaoke|คาราโอเกะ|\bgdh\b|ch3|thai\s?pbs|one31|cafe|คาเฟ่|รวมเพลง|เพลงเพราะ|ค่าย`)
	peopleRe = regexp.MustCompile(`(?i)\s*(?:,|&|;|\+|\bfeat\b\.?|\bft\b\.?|\s+x\s+|\s+และ\s+)\s*`)
	latinRe  = regexp.MustCompile(`[A-Za-z]`)
	aliasOf  = func() map[string]string {
		m := map[string]string{}
		for _, l := range aliases {
			for _, n := range l {
				m[fold(n)] = l[0]
			}
		}
		for _, r := range ready {
			for _, s := range r.Songs {
				for _, n := range peopleRe.Split(s.Channel, -1) {
					if k := fold(n); k != "" && m[k] == "" {
						m[k] = strings.TrimSpace(n)
					}
				}
			}
		}
		return m
	}()
	readyWho = func() map[string][]string {
		m := map[string][]string{}
		for _, r := range ready {
			for _, s := range r.Songs {
				m[s.VID] = people(s.Channel)
			}
		}
		return m
	}()
)

// fold ทำให้คำที่พิมพ์คนละแบบเทียบกันได้: ไม่สนวรรค วรรณยุกต์ การันต์ และพยัญชนะพ้องเสียง
func fold(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '่', '้', '๊', '๋', '์', '็', 'ๆ', 'ฯ', 'ฺ':
			return -1
		case 'ณ':
			return 'น'
		case 'ศ', 'ษ':
			return 'ส'
		case 'ฎ':
			return 'ด'
		case 'ฏ':
			return 'ต'
		case 'ญ':
			return 'ย'
		case 'ใ':
			return 'ไ'
		case 'é', 'è', 'ê':
			return 'e'
		}
		return r
	}, squash(s))
}

func nameOf(s string) string {
	if n := aliasOf[fold(s)]; n != "" {
		return n
	}
	return strings.TrimSpace(s)
}

func people(s string) []string {
	out := []string{}
	if n := aliasOf[fold(s)]; n != "" { // ชื่อวงที่มี & หรือจุลภาคในตัว
		return []string{n}
	}
	for _, p := range peopleRe.Split(s, -1) {
		if p = strings.Trim(p, " -–—:|."); fold(p) != "" {
			out = addOnce(out, nameOf(p))
		}
	}
	return out
}

func thaiOnly(s string) bool { return thai(s) && !latinRe.MatchString(s) }

// whoSings คืนชื่อศิลปินของคลิป ว่างเมื่อไม่รู้จริง ดีกว่าเดาเป็นชื่อค่าย
func whoSings(s Song) []string {
	k := s.VID + "\x00" + s.Title + "\x00" + s.Channel
	if w, ok := whoSeen.Load(k); ok {
		return w.([]string)
	}
	w := readWho(s)
	whoSeen.Store(k, w)
	return w
}

var whoSeen sync.Map // คลิปหนึ่งถูกถามซ้ำหลายรอบต่อการแนะนำหนึ่งครั้ง

func readWho(s Song) []string {
	if w := readyWho[s.VID]; w != nil {
		return w
	}
	parts := songNames(s.Title)
	for _, p := range parts { // ชื่อที่รู้จักแน่ ๆ มาก่อน
		for _, n := range peopleRe.Split(p, -1) {
			if aliasOf[fold(n)] != "" {
				return people(p)
			}
		}
	}
	ch := strings.TrimSpace(strings.Trim(chanRe.ReplaceAllString(vevoRe.ReplaceAllString(s.Channel, ""), " "), " -"))
	if ownChannel(s) || len(parts) < 2 {
		if labelRe.MatchString(s.Channel) || fold(ch) == "" || s.Kara {
			return nil
		}
		for _, p := range parts { // ชื่อในคลิปมักเขียนสวยกว่าชื่อช่อง
			if overlap(squash(p), squash(ch)) && len(parts) > 1 {
				return people(p)
			}
		}
		return []string{nameOf(ch)}
	}
	a, b := parts[0], parts[1]
	switch {
	case !thai(a) && thaiOnly(b):
		return people(a) // วงชื่ออังกฤษ - เพลงไทย
	case thai(a) || thai(b):
		return people(b) // เพลง - ศิลปิน ตามแบบค่ายไทย
	}
	return people(a) // Artist - Song
}

var vevoRe = regexp.MustCompile(`(?i)vevo$`)

func whoKeys(s Song) map[string]bool {
	m := map[string]bool{}
	for _, n := range whoSings(s) {
		m[fold(n)] = true
	}
	return m
}

// catsOf คืนหมวดของเพลง จากตัวเพลงเองหรือจากศิลปินที่อยู่ในหมวดพร้อมใช้
var catByWho = func() map[string]map[string]bool {
	m := map[string]map[string]bool{}
	for _, r := range ready {
		if r.ID == "r-nye" || r.ID == "r-kara" {
			continue
		}
		for _, s := range r.Songs {
			for _, n := range people(s.Channel) {
				if m[fold(n)] == nil {
					m[fold(n)] = map[string]bool{}
				}
				m[fold(n)][r.ID] = true
			}
		}
	}
	return m
}()

func catsOf(s Song) map[string]bool {
	m := map[string]bool{}
	for _, r := range ready {
		for _, x := range r.Songs {
			if x.VID == s.VID && r.ID != "r-kara" {
				m[r.ID] = true
			}
		}
	}
	if len(m) == 0 {
		for k := range whoKeys(s) {
			for c := range catByWho[k] {
				m[c] = true
			}
		}
	}
	if lukRe.MatchString(s.Title + s.Channel) {
		m["r-isan"] = true
	}
	return m
}

func share(a, b map[string]bool) bool {
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

// ---------- ลืมเปลี่ยนภาษาแป้นพิมพ์

const (
	keysEN = "`1234567890-=qwertyuiop[]\\asdfghjkl;'zxcvbnm,./" + "~!@#$%^&*()_+QWERTYUIOP{}|ASDFGHJKL:\"ZXCVBNM<>?"
	keysTH = "_ๅ/-ภถุึคตจขชๆไำพะัีรนยบลฃฟหกดเ้่าสวงผปแอิืทมใฝ" + "%+๑๒๓๔ู฿๕๖๗๘๙๐\"ฎฑธํ๊ณฯญฐ,ฅฤฆฏโฌ็๋ษศซ.()ฉฮฺ์?ฒฬฦ"
)

var toTH, toEN = func() (map[rune]rune, map[rune]rune) {
	a, b, en, th := map[rune]rune{}, map[rune]rune{}, []rune(keysEN), []rune(keysTH)
	for i := range en {
		a[en[i]] = th[i]
		if _, ok := b[th[i]]; !ok {
			b[th[i]] = en[i]
		}
	}
	return a, b
}()

// otherKeys แปลงข้อความที่พิมพ์ผิดภาษา odd บอกว่าดูแล้วไม่ใช่คำจริง
func otherKeys(q string) (out string, odd bool) {
	m, isTH := toTH, thai(q)
	if isTH {
		m = toEN
	}
	out = strings.Map(func(r rune) rune {
		if x, ok := m[r]; ok {
			return x
		}
		return r
	}, q)
	if isTH {
		mark := true // วรรณยุกต์หรือสระบนล่างขึ้นต้นคำหรือซ้อนกัน ไม่มีในภาษาไทย
		for _, r := range q {
			is := strings.ContainsRune("ัิีึืฺุู็่้๊๋์ํ", r)
			tone := strings.ContainsRune("่้๊๋์", r)
			if is && mark && !tone || r == 'ะ' && mark {
				odd = true
			}
			mark = is || unicode.IsSpace(r)
		}
		out = strings.ToLower(out)
		return out, odd
	}
	n := 0
	for _, r := range strings.ToLower(q) {
		if strings.ContainsRune("aeiouy", r) {
			n++
		}
	}
	return out, strings.ContainsAny(q, ";[]\\/") || len([]rune(q)) >= 5 && n == 0
}
