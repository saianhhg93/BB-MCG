// Assigns every box to one of the eight groups and builds its award rows.
package main

import (
	"fmt"
	"regexp"
	"strings"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	groupFashion  = 1
	groupChoose   = 2
	groupPet      = 3
	groupList     = 4
	groupName     = 5
	groupNested   = 6
	groupPaid     = 7
	groupDefault  = 8
	bonusChance   = 500
	defaultMinQty = 1
	defaultMaxQty = 10
)

type awardRow struct {
	reward
	Sure   bool
	Choose bool
	Chance int
	Pool   string
}

type decision struct {
	item      *models.ItemTemplateTemplate
	group     int
	preserved string
	cost      int64
	rows      []awardRow
	isDefault bool
	source    string
	notes     []string
	missing   []string
	near      []string
}

type classifier struct {
	w         *world
	idx       *nameIndex
	shared    map[string]int
	byID      map[int]*decision
	defaultRw []awardRow
}

type audit struct {
	decisions []*decision
	defaults  []awardRow
	untouched int
	cycles    []string
}

func newClassifier(w *world) *classifier {
	c := &classifier{w: w, idx: buildIndex(w), byID: make(map[int]*decision)}
	c.countSignatures()
	c.defaultRw = defaultRows(w)
	return c
}

func (c *classifier) run() *audit {
	a := &audit{defaults: c.defaultRw}
	for _, it := range c.w.items {
		if !c.isBox(it) {
			if len(c.w.awards[int(it.ID)]) > 0 {
				a.untouched++
			}
			continue
		}
		a.decisions = append(a.decisions, c.decide(it))
	}
	a.cycles = c.breakCycles(a.decisions)
	return a
}

func (c *classifier) decide(it *models.ItemTemplateTemplate) *decision {
	if d, ok := c.byID[int(it.ID)]; ok {
		return d
	}
	d := &decision{item: it, cost: appitem.PackageOpenCost(it)}
	c.byID[int(it.ID)] = d
	if d.preserved = c.lockedReason(it); d.preserved != "" {
		return d
	}
	if !requestedDefault[int(it.ID)] && (c.fromDescription(d) || c.fromName(d)) {
		c.finish(d)
		return d
	}
	if d.preserved = c.curatedReason(it); d.preserved != "" {
		return d
	}
	if !isContainerName(it.Name) && !isPaidName(it.Name) && !hasOpeningInfo(it) {
		d.preserved = "không khớp tên nào, tên không phải túi: giữ nguyên"
		return d
	}
	d.group, d.isDefault, d.source = groupDefault, true, "mặc định 4 loại"
	c.finish(d)
	return d
}

func hasOpeningInfo(it *models.ItemTemplateTemplate) bool {
	info := plainOf(it.Info)
	for _, phrase := range openingPhrases {
		if strings.Contains(info, phrase) {
			return true
		}
	}
	return false
}

func (c *classifier) finish(d *decision) {
	if d.cost > 0 {
		if d.isDefault {
			d.notes = append(d.notes, "túi trả phí nhưng không khớp tên vật phẩm nào")
		}
		d.group = groupPaid
	} else if isPaidName(d.item.Name) {
		d.notes = append(d.notes, "tên ghi tốn phí nhưng mô tả không có giá: mở miễn phí")
	}
}

func (c *classifier) matcherFor(it *models.ItemTemplateTemplate, pets bool) *matcher {
	return &matcher{w: c.w, idx: c.idx, selfID: int(it.ID), selfKey: joinWords(tokenize(cleanName(it.Name))), usePets: pets}
}

var (
	givesSomething = regexp.MustCompile(`\b(nhan|chua|gom|chon)\b`)
	atLeastPattern = regexp.MustCompile(`\btoi thieu (\d{1,5})\b`)
	upToPattern    = regexp.MustCompile(`\btoi da (?:nhan duoc )?(\d{2,5})\b`)
)

func spreadUpTo(clauses []clause, text string) {
	m := upToPattern.FindStringSubmatch(plainOf(text))
	if m == nil || len(clauses) != 1 || len(clauses[0].hit.rewards) != 1 || clauses[0].hit.rewards[0].Type != typeItem {
		return
	}
	most, _ := parseInteger(m[1])
	r := &clauses[0].hit.rewards[0]
	r.Count, r.Min, r.Max = 1, 1, most
	if m := atLeastPattern.FindStringSubmatch(plainOf(text)); m != nil {
		r.Min, _ = parseInteger(m[1])
	}
}

var petGrade = regexp.MustCompile(`\p{L} 1\.[2-9]\b`)

var petSignal = regexp.MustCompile(`\b(pet|than thu|thanh thu|thu cung|pham chat|cap do mang theo|cap do su dung|tinh linh|ao hoa|bao bao)\b`)

func (c *classifier) fromDescription(d *decision) bool {
	it := d.item
	text := descriptionBody(it.Description)
	m := c.matcherFor(it, false)
	desc := m.describe(text)
	if unmarkedPetBoxes[int(it.ID)] || petSignal.MatchString(leftover(m, text)) || c.isNamedPet(it) || petGrade.MatchString(text) {
		desc = c.matcherFor(it, true).describe(text)
	} else if len(desc.clauses) == 0 && givesSomething.MatchString(plainOf(text)) {
		pets := c.matcherFor(it, true)
		pets.strict = true
		desc = pets.describe(text)
	}
	if len(desc.clauses) == 0 {
		return false
	}
	c.swapFactionWeapon(it, desc.clauses)
	spreadUpTo(desc.clauses, text)
	d.missing, d.near = desc.unmatched, desc.near
	d.source = "mô tả"
	c.buildRows(d, desc.clauses)
	return len(d.rows) > 0
}

func descriptionBody(text string) string {
	if i := strings.Index(strings.ToLower(text), "giá gốc"); i >= 0 {
		text = text[:i]
	}
	text = priceTag.ReplaceAllString(text, " ")
	return costClause.ReplaceAllString(text, ".")
}

var priceTag = regexp.MustCompile(`(?i)[（(]\s*\d+\s*kim\s+phiếu\s*[)）]`)

var costClause = regexp.MustCompile(`(?i)cần\s+(?:dùng\s+|tiêu\s+phí\s+)?\d[\d.,]*\s*vàng\s+để\s+mở`)

func leftover(m *matcher, text string) string {
	tokens := tokenize(text)
	var words []string
	last := 0
	for _, h := range m.find(tokens) {
		words = append(words, joinPlain(tokens[last:h.start]))
		last = h.end
	}
	return strings.Join(append(words, joinPlain(tokens[last:])), " ")
}

func (c *classifier) isNamedPet(it *models.ItemTemplateTemplate) bool {
	core, _ := coreName(it.Name)
	core, _, _ = stripColor(core)
	return len(core) > 0 && c.w.petAlias[joinPlain(core)] > 0
}

func (c *classifier) buildRows(d *decision, clauses []clause) {
	petQuality := appitem.PackagePetQuality(d.item)
	var choose, random, always, bonus []clause
	for _, cl := range clauses {
		for i := range cl.hit.rewards {
			if cl.hit.rewards[i].Type == typePet {
				cl.hit.rewards[i].Quality = petQuality
			}
		}
		switch {
		case cl.mode == modeChoose:
			choose = append(choose, cl)
		case cl.mode == modeRandom:
			random = append(random, cl)
		case cl.mode == modeBonus:
			bonus = append(bonus, cl)
		default:
			always = append(always, cl)
		}
	}
	isFeather := func(cl clause) bool {
		return cl.hit.entry.set && strings.HasPrefix(plainOf(cl.hit.entry.name), "long vu")
	}
	if len(choose) == 0 && len(always)+len(random) == 1 {
		if only := append(append([]clause(nil), always...), random...)[0]; isFeather(only) {
			choose, always, random = []clause{only}, nil, nil
		}
	}
	d.rows = nil
	if optionCount(choose) > 1 {
		for _, cl := range choose {
			for _, r := range cl.hit.rewards {
				d.rows = append(d.rows, awardRow{reward: r, Choose: true})
			}
		}
	} else {
		always = append(always, choose...)
	}
	if optionCount(random) == 1 {
		always = append(always, random...)
		random = nil
	}
	for i, cl := range random {
		pool := ""
		if optionCount(random) > len(random) {
			pool = fmt.Sprintf("n%02d", i+1)
		}
		for _, r := range cl.hit.rewards {
			d.rows = append(d.rows, awardRow{reward: r, Pool: pool})
		}
	}
	for _, cl := range always {
		if len(cl.hit.rewards) == 1 {
			d.rows = append(d.rows, awardRow{reward: cl.hit.rewards[0], Sure: true})
			continue
		}
		if len(random) > 0 {
			d.notes = append(d.notes, "bỏ loại \""+cl.hit.entry.name+"\" vì túi đã có bể ngẫu nhiên")
			continue
		}
		random = append(random, cl)
		for _, r := range cl.hit.rewards {
			d.rows = append(d.rows, awardRow{reward: r})
		}
	}
	for _, cl := range bonus {
		share := max(bonusChance/len(cl.hit.rewards), 1)
		for _, r := range cl.hit.rewards {
			d.rows = append(d.rows, awardRow{reward: r, Chance: share})
		}
	}
	if len(choose) > 0 && len(d.rows) > 0 && d.rows[0].Choose && len(always)+len(random) > 0 {
		d.notes = append(d.notes, "vừa chọn 1 vừa nhận kèm")
	}
	d.dedupe()
	d.group = groupOf(d, clauses)
}

func optionCount(clauses []clause) int {
	n := 0
	for _, cl := range clauses {
		n += len(cl.hit.rewards)
	}
	return n
}

func (d *decision) dedupe() {
	seen := make(map[awardRow]bool)
	kept := d.rows[:0]
	for _, row := range d.rows {
		if row.Type == typeItem && row.ID == int(d.item.ID) {
			d.notes = append(d.notes, "bỏ phần thưởng trùng chính túi này")
			continue
		}
		if !seen[row] {
			seen[row] = true
			kept = append(kept, row)
		}
	}
	d.rows = kept
}

func groupOf(d *decision, clauses []clause) int {
	hasPet, hasContainer := false, false
	for _, row := range d.rows {
		hasPet = hasPet || row.Type == typePet && row.Chance == 0
		if row.Choose {
			return groupChoose
		}
	}
	for _, cl := range clauses {
		hasContainer = hasContainer || cl.hit.entry.container
	}
	if hasPet {
		return groupPet
	}
	if len(clauses) == 1 {
		switch kind := clauses[0].hit.entry.kind; {
		case hasContainer:
			return groupNested
		case kind == kindFashion || kind == kindFlight || kind == kindWing && clauses[0].hit.rewards[0].Minutes > 0:
			return groupFashion
		}
	}
	return groupList
}
