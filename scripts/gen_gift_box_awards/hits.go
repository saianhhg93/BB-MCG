// Finds reward names inside a description: longest match first, never overlapping, with the count, colour and
// duration written next to the name.
package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type hit struct {
	entry    *entry
	rewards  []reward
	start    int
	end      int
	counted  bool
	starred  bool
	near     bool
	pet      bool
	currency bool
}

type matcher struct {
	w       *world
	idx     *nameIndex
	selfID  int
	selfKey string
	usePets bool
	strict  bool
}

var (
	timesPattern   = regexp.MustCompile(`^x(\d{1,6})$`)
	integerPattern = regexp.MustCompile(`^\d{1,9}$`)
	unitWords      = map[string]bool{"cai": true, "vien": true, "quyen": true, "tam": true, "binh": true, "chiec": true, "cuon": true, "mieng": true, "bo": true}
	levelWords     = map[string]bool{"cap": true, "vong": true, "hang": true, "tang": true, "sao": true, "vip": true, "lv": true, "top": true, "loai": true, "chat": true}
	currencyNames  = []struct {
		words string
		id    int
	}{{"kim phieu", 4}, {"ngan phieu", 3}, {"vang", 1}, {"bac", 0}, {"danh vong", 2}}
)

func parseInteger(word string) (int, bool) {
	if !integerPattern.MatchString(word) {
		return 0, false
	}
	n, err := strconv.Atoi(word)
	return n, err == nil && n > 0
}

func (m *matcher) find(tokens []token) []hit {
	var hits []hit
	for i := 0; i < len(tokens); {
		joined := len(hits) > 0 && hits[len(hits)-1].end == i
		h, ok := m.longestAt(tokens, i, joined)
		if !ok {
			h, ok = matchCurrency(tokens, i)
		}
		if !ok {
			i++
			continue
		}
		readCount(tokens, &h, hits)
		hits = append(hits, h)
		i = h.end
	}
	return hits
}

func (m *matcher) longestAt(tokens []token, i int, joined bool) (hit, bool) {
	limit := min(len(tokens)-i, maxNameWords)
	for n := 1; n < limit; n++ {
		if tokens[i+n].brk || tokens[i+n].star {
			limit = n
			break
		}
	}
	for n := limit; n >= 1; n-- {
		span := tokens[i : i+n]
		if n == 1 && !aloneInSegment(tokens, i) {
			continue
		}
		petID := 0
		if m.usePets {
			petID = m.w.petAlias[joinPlain(span)]
		}
		if petID > 0 && m.acceptsPet(tokens, i, i+n, petID, joined) {
			h := hit{start: i, end: i + n, pet: true, rewards: []reward{{Type: typePet, ID: petID, Count: 1}}}
			h.entry = &entry{name: m.w.petNames[petID], rewards: h.rewards}
			if h.end+1 < len(tokens) && tokens[h.end].plain == "bao" && tokens[h.end+1].plain == "bao" {
				h.end += 2
			}
			return h, true
		}
		if e := m.lookup(span); e != nil && (n > 3 || m.standsAlone(tokens, i, i+n, joined)) && !continuesWithLevel(tokens, i+n) {
			return m.newHit(tokens, e, i, i+n), true
		}
		if e, minutes := m.timedEquip(span); e != nil {
			h := m.newHit(tokens, e, i, i+n)
			h.rewards[0].Minutes = minutes
			return h, true
		}
	}
	return hit{}, false
}

func (m *matcher) acceptsPet(tokens []token, start, end, petID int, joined bool) bool {
	span := tokens[start:end]
	if start > 0 && tokens[start-1].plain == "diem" {
		return false
	}
	official := tokenize(m.w.petNames[petID])
	if len(span) <= 2 && joinPlain(span) == joinPlain(official) && joinWords(span) != joinWords(official) {
		return false
	}
	if !m.strict {
		return true
	}
	inBag := start > 0 && tokens[start-1].plain == "tui"
	return inBag || m.standsAlone(tokens, start, end, joined)
}

func (m *matcher) lookup(span []token) *entry {
	key := joinWords(span)
	e := m.idx.exact[key]
	if e == nil && len(span) >= 3 {
		e = m.idx.plain[joinPlain(span)]
	}
	if e == nil && len(span) >= 4 && !integerPattern.MatchString(span[0].word) && span[len(span)-1].plain != "cap" {
		e = m.idx.bag[bagKey(strings.Fields(joinPlain(span)))]
	}
	if e == nil || m.isSelf(e) || (e.container && key == m.selfKey) {
		return nil
	}
	return e
}

func continuesWithLevel(tokens []token, end int) bool {
	return end < len(tokens) && !tokens[end].brk && !tokens[end].bracket && tokens[end].plain == "cap"
}

func (m *matcher) standsAlone(tokens []token, start, end int, joined bool) bool {
	before := joined || tokens[start].brk || tokens[start].bracket || start == 0
	if !before {
		p := tokens[start-1]
		before = p.word != "la\u0301" && isFiller(p) || p.star || timesPattern.MatchString(p.word) || (boundaryBefore[p.plain] && p.word != "la\u0301") || unitWords[p.plain]
	}
	after := end >= len(tokens) || tokens[end].brk || tokens[end].bracket || tokens[end].star
	if !after {
		t := tokens[end]
		after = isFiller(t) || timesPattern.MatchString(t.word) || boundaryAfter[t.plain] || unicode.IsUpper([]rune(t.raw)[0]) && (startsName(t) || m.nameBeginsAt(tokens, end))
	}
	return before && after
}

var (
	boundaryBefore = wordSet("pet them duoc gom sau la nhan trang manh vat pham lay ky sach quyen dung bat ky luong cam tim lam")
	boundaryAfter  = wordSet("pham mau cam tim lam luc xanh do moi bao cap trong la tang va hoac nhung voi khi dung neu ngoai con de")
	nameStarts     = wordSet("tui bao hop ruong goi noi sach long chia huy the kim hoang tinh quang loa manh thuoc le tay da")
)

func (m *matcher) nameBeginsAt(tokens []token, start int) bool {
	for n := 2; n <= maxNameWords && start+n <= len(tokens); n++ {
		if tokens[start+n-1].brk && n > 1 {
			return false
		}
		if m.idx.exact[joinWords(tokens[start:start+n])] != nil {
			return true
		}
	}
	return false
}

func startsName(t token) bool {
	return nameStarts[t.plain]
}

func wordSet(words string) map[string]bool {
	set := make(map[string]bool)
	for _, word := range strings.Fields(words) {
		set[word] = true
	}
	return set
}

func (m *matcher) isSelf(e *entry) bool {
	return len(e.rewards) == 1 && e.rewards[0].Type == typeItem && e.rewards[0].ID == m.selfID
}

func (m *matcher) timedEquip(span []token) (*entry, int) {
	base, minutes := splitDuration(span)
	if minutes <= 0 {
		return nil, 0
	}
	variants := m.idx.base[joinPlain(base)]
	if len(variants) == 0 {
		return nil, 0
	}
	pick := variants[0]
	for _, eq := range variants {
		if int(eq.T) == minutes {
			pick, minutes = eq, 0
			break
		}
	}
	return &entry{
		name: strings.TrimSpace(pick.Name), kind: int(pick.Kind),
		rewards: []reward{{Type: typeEquip, ID: int(pick.ID), Count: 1}},
	}, minutes
}

func (m *matcher) newHit(tokens []token, e *entry, start, end int) hit {
	h := hit{entry: e, start: start, end: end, rewards: append([]reward(nil), e.rewards...)}
	if e.kind == kindWing {
		if q, n := colorAt(tokens, end); n > 0 {
			h.rewards[0].Quality = q
			h.end += n
		}
	}
	return h
}

func aloneInSegment(tokens []token, i int) bool {
	before := tokens[i].brk
	if i > 0 && (integerPattern.MatchString(tokens[i-1].word) || tokens[i-1].plain == "pet" || tokens[i-1].plain == "nhan" || tokens[i-1].plain == "va" || tokens[i-1].plain == "hoac") {
		before = true
	}
	after := i+1 >= len(tokens) || tokens[i+1].brk || tokens[i+1].star || timesPattern.MatchString(tokens[i+1].word)
	if !after {
		switch tokens[i+1].plain {
		case "pham", "va", "hoac", "bao", "cam", "tim", "xanh", "mau":
			after = true
		}
	}
	return before && after
}

func colorAt(tokens []token, i int) (int, int) {
	if i < len(tokens) && !tokens[i].brk && tokens[i].plain == "mau" {
		if q, n := colorAt(tokens, i+1); n > 0 {
			return q, n + 1
		}
		return 0, 0
	}
	if i >= len(tokens) || tokens[i].brk {
		return 0, 0
	}
	switch tokens[i].word {
	case "cam":
		return 16, 1
	case "trăng\u0301":
		return 0, 1
	case "lam":
		return 6, 1
	}
	switch tokens[i].plain {
	case "tim":
		return 11, 1
	case "luc":
		return 1, 1
	case "xanh":
		if i+1 < len(tokens) && (tokens[i+1].plain == "duong" || tokens[i+1].plain == "lam") {
			return 6, 2
		}
	}
	return 0, 0
}

func matchCurrency(tokens []token, i int) (hit, bool) {
	n, ok := parseInteger(strings.NewReplacer(".", "", ",", "").Replace(tokens[i].word))
	if !ok || (i > 0 && levelWords[tokens[i-1].plain]) {
		return hit{}, false
	}
	j := i + 1
	if j < len(tokens) && tokens[j].plain == "van" {
		n *= 10000
		j++
	}
	for _, c := range currencyNames {
		words := strings.Fields(c.words)
		if j+len(words) <= len(tokens) && joinPlain(tokens[j:j+len(words)]) == c.words {
			if c.id == 0 && tokens[j].word != "bac\u0323" {
				continue
			}
			r := reward{Type: typeMoney, ID: c.id, Count: n}
			return hit{entry: &entry{name: c.words, rewards: []reward{r}}, rewards: []reward{r}, start: i, end: j + len(words), counted: true, currency: true}, true
		}
	}
	return hit{}, false
}

func trailingStarCount(tokens []token, h *hit) int {
	for i := h.end; i < len(tokens) && i <= h.end+3; i++ {
		if n, ok := parseInteger(tokens[i].word); ok && tokens[i].star {
			h.end, h.starred = i+1, true
			return n
		}
		if tokens[i].brk || tokens[i].star {
			return 0
		}
	}
	return 0
}

func readCount(tokens []token, h *hit, previous []hit) {
	if h.currency {
		return
	}
	count := 0
	floor := 0
	if len(previous) > 0 {
		floor = previous[len(previous)-1].end
	}
	j := h.start - 1
	for j >= floor && (tokens[j].plain == "pet" || unitWords[tokens[j].plain]) {
		j--
	}
	if j >= floor && !tokens[h.start].brk && !tokens[j].star && !(j > 0 && tokens[j-1].plain == "trong") && !(j > 0 && !tokens[j].brk && levelWords[tokens[j-1].plain]) {
		if n, ok := parseInteger(tokens[j].word); ok {
			count = n
		}
	}
	if h.end < len(tokens) {
		t := tokens[h.end]
		if m := timesPattern.FindStringSubmatch(t.word); m != nil {
			count, _ = strconv.Atoi(m[1])
			h.end++
			h.starred = true
		} else if n, ok := parseInteger(t.word); ok && (t.star || (!t.brk && h.end+1 < len(tokens) && unitWords[tokens[h.end+1].plain])) {
			count = n
			h.end++
			h.starred = true
			if h.end < len(tokens) && unitWords[tokens[h.end].plain] {
				h.end++
			}
		}
	}
	if count <= 0 {
		count = trailingStarCount(tokens, h)
	}
	if count <= 0 {
		return
	}
	h.counted = true
	for i := range h.rewards {
		h.rewards[i].Count = count
	}
}
