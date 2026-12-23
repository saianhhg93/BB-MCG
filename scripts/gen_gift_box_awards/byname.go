// Fallback on the box name when the description names nothing, plus the default content of group 8.
package main

import (
	"regexp"
	"strings"

	"mcgame-server/internal/gamedata/models"
)

var (
	paidSuffix  = regexp.MustCompile(`【.*$`)
	dropPhrases = []string{"tu chon", "dac quyen", "tu do chon"}
)

func coreName(name string) ([]token, bool) {
	tokens := tokenize(paidSuffix.ReplaceAllString(cleanName(name), ""))
	for changed := true; changed; {
		changed = false
		for _, head := range containerHeads {
			words := strings.Fields(head)
			if len(words) < len(tokens) && joinPlain(tokens[:len(words)]) == head {
				tokens, changed = tokens[len(words):], true
				break
			}
		}
	}
	choose := false
	var kept []token
	for i := 0; i < len(tokens); {
		skipped := false
		for _, phrase := range dropPhrases {
			words := strings.Fields(phrase)
			if i+len(words) <= len(tokens) && joinPlain(tokens[i:i+len(words)]) == phrase {
				choose = choose || phrase != "dac quyen"
				i += len(words)
				skipped = true
				break
			}
		}
		if !skipped {
			kept = append(kept, tokens[i])
			i++
		}
	}
	for i := range kept {
		kept[i].brk, kept[i].star = i == 0, false
	}
	return kept, choose
}

func stripColor(tokens []token) ([]token, int, bool) {
	for i := 1; i < len(tokens); i++ {
		if q, n := colorAt(tokens, i); n > 0 && i+n == len(tokens) {
			return tokens[:i], q, true
		}
	}
	return tokens, 0, false
}

func stripCount(tokens []token) ([]token, int) {
	n := len(tokens)
	if n > 2 && unitWords[tokens[n-1].plain] {
		n--
	}
	if n > 1 && tokens[n-1].bracket && !levelWords[tokens[n-2].plain] {
		if count, ok := parseInteger(tokens[n-1].word); ok {
			return tokens[:n-1], count
		}
	}
	return tokens, 0
}

func (c *classifier) fromName(d *decision) bool {
	if c.inheritFreeTwin(d) {
		return true
	}
	core, choose := coreName(d.item.Name)
	if len(core) == 0 {
		return false
	}
	core, count := stripCount(core)
	h, ok := c.matchCore(d.item, core)
	if !ok {
		return false
	}
	if count > 0 {
		for i := range h.rewards {
			h.rewards[i].Count = count
		}
	}
	if n := amountInDescription(d.item.Description); count == 0 && n > 1 && len(h.rewards) == 1 && h.rewards[0].Type == typeItem {
		h.rewards[0].Count = n
	}
	d.source = "tên túi"
	m := modeAll
	if choose || strings.Contains(" "+plainOf(d.item.Description), " chon ") {
		m = modeChoose
	} else if len(h.rewards) > 1 {
		m = modeRandom
	}
	c.buildRows(d, []clause{{mode: m, hit: h}})
	if d.group == groupList {
		d.group = groupName
	}
	return len(d.rows) > 0
}

var amountPattern = regexp.MustCompile(`^(?:chua|mo nhan|nhan|mo nhan duoc) (\d{1,6}) (\S+)`)

func amountInDescription(text string) int {
	m := amountPattern.FindStringSubmatch(plainOf(text))
	if m == nil || levelWords[m[2]] || m[2] == "pet" || m[2] == "ngay" || m[2] == "gio" || m[2] == "trong" || m[2] == "bo" {
		return 0
	}
	n, _ := parseInteger(m[1])
	return n
}

var factionWeapon = regexp.MustCompile(`^tui qua (.+?) than binh( tro thu)?$`)

func (c *classifier) swapFactionWeapon(it *models.ItemTemplateTemplate, clauses []clause) {
	m := factionWeapon.FindStringSubmatch(plainOf(it.Name))
	if m == nil {
		return
	}
	e := c.idx.plain["vien co than binh "+m[1]+m[2]]
	if e == nil {
		return
	}
	for i := range clauses {
		if plainOf(clauses[i].hit.entry.name) == "vien co than binh" {
			clauses[i].hit.entry = e
			clauses[i].hit.rewards = append([]reward(nil), e.rewards...)
		}
	}
}

func (c *classifier) matchCore(it *models.ItemTemplateTemplate, core []token) (hit, bool) {
	m := c.matcherFor(it, false)
	bare, quality, colored := stripColor(core)
	for _, span := range [][]token{core, bare} {
		e := m.lookup(span)
		if e == nil && len(span) >= 3 {
			e = m.recover(span)
		}
		if e != nil && (len(span) == len(core) || e.kind == kindWing) {
			h := m.newHit(span, e, 0, len(span))
			if colored && e.kind == kindWing {
				h.rewards[0].Quality = quality
			}
			return h, true
		}
		if e, minutes := m.timedEquip(span); e != nil {
			h := m.newHit(span, e, 0, len(span))
			h.rewards[0].Minutes = minutes
			return h, true
		}
	}
	for _, span := range [][]token{core, bare} {
		if id := c.w.petAlias[joinPlain(span)]; id > 0 && m.acceptsPet(span, 0, len(span), id, true) {
			rewards := []reward{{Type: typePet, ID: id, Count: 1}}
			return hit{entry: &entry{name: c.w.petNames[id], rewards: rewards}, rewards: rewards, pet: true}, true
		}
	}
	if variants := c.idx.base[joinPlain(bare)]; len(variants) > 0 {
		eq := variants[0]
		rewards := []reward{{Type: typeEquip, ID: int(eq.ID), Count: 1}}
		return hit{entry: &entry{name: strings.TrimSpace(eq.Name), kind: int(eq.Kind), rewards: rewards}, rewards: rewards}, true
	}
	return hit{}, false
}

func (c *classifier) inheritFreeTwin(d *decision) bool {
	if !isPaidName(d.item.Name) {
		return false
	}
	free := paidSuffix.ReplaceAllString(cleanName(d.item.Name), "")
	e := c.idx.exact[joinWords(tokenize(free))]
	if e == nil && isContainerName(free) {
		core, _ := coreName(free)
		e = c.idx.core[joinPlain(core)]
	}
	if e == nil || len(e.rewards) != 1 || e.rewards[0].Type != typeItem || e.rewards[0].ID == int(d.item.ID) {
		return false
	}
	twin := c.w.itemByID[e.rewards[0].ID]
	if twin == nil {
		return false
	}
	d.source = "tên túi (bản miễn phí " + strings.TrimSpace(twin.Name) + ")"
	if c.isBox(twin) {
		if t := c.decide(twin); t.preserved == "" && !t.isDefault && len(t.rows) > 0 {
			d.rows = append([]awardRow(nil), t.rows...)
			d.group = t.group
			d.dedupe()
			return len(d.rows) > 0
		}
	}
	d.rows = []awardRow{{reward: e.rewards[0], Sure: true}}
	d.group = groupNested
	return true
}

func defaultRows(w *world) []awardRow {
	var rows []awardRow
	level4 := levelQuality(4)
	for _, id := range materialIDs {
		rows = append(rows, awardRow{Pool: "1-nguyen-lieu", reward: reward{Type: typeItem, ID: id, Min: defaultMinQty, Max: defaultMaxQty, Quality: level4}})
	}
	for _, gem := range w.itemSet(func(it *models.ItemTemplateTemplate) bool { return int(it.Type) == 503 && int(it.ItemLevel) == 4 }) {
		gem.Count, gem.Min, gem.Max = 0, defaultMinQty, defaultMaxQty
		rows = append(rows, awardRow{Pool: "2-bao-thach", reward: gem})
	}
	rows = append(rows, awardRow{Pool: "3-kim-cuong", reward: reward{Type: typeItem, ID: itemDiamond, Count: 5, Quality: level4}})
	for _, id := range purplePillIDs {
		rows = append(rows, awardRow{Pool: "4-tay-tuy-dan-tim", reward: reward{Type: typeItem, ID: id, Count: 1}})
	}
	return rows
}
