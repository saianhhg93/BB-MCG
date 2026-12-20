// Shared pet gift box catalog, alias resolution, and uncovered-pet discovery helpers.
package item

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

const superPetGiftBoxTemplateID = 6050

var descriptionTrailingQualityPattern = regexp.MustCompile(`(?:cam|tím|tim|xanh\s+dương|xanh\s+duong|lam|lục|luc)\s+(\d+(?:[.,]\d+)?)`)

var curatedPetAliasTargetIDs = map[string]int{
	"bang thach long":    1115,
	"ban thach long":     1115,
	"bach ho":            2290,
	"bach ho cuong no":   2290,
	"huyen minh linh vo": 2281,
	"huyen minh vu":      2281,
	"huyen minh linh vu": 2281,
	"chuot jery":         2273,
	"jery":               2273,
	"kim nguu":           367,
	"kim nguu bao bao":   367,
	"kim duc chu linh":   2279,
	"kim tuoc":           2279,
	"bach bien chi ton":  2145,
	"dai thanh chi ton":  2145,
	"cong chua mo mo":    776,
	"momo":               776,
	"nam yeu":            32,
	"tieu nam yeu":       32,
	"de con":             728,
}

type creatureMatchCandidate struct {
	TemplateID int
	Alias      string
	Tier       int
	Exact      bool
	Count      int
	Start      int
	End        int
}

type creatureCatalog struct {
	byID          map[int]*models.CreatureTemplate
	handbookIDs   map[int]bool
	playablePets  []*models.CreatureTemplate
	exactEntries  []creatureMatchCandidate
	aliasEntries  []creatureMatchCandidate
	curatedTarget map[string]int
}

func buildCreatureCatalog(mgr *gamedata.Manager) *creatureCatalog {
	cat := &creatureCatalog{
		byID:          make(map[int]*models.CreatureTemplate),
		handbookIDs:   make(map[int]bool),
		curatedTarget: curatedPetAliasTargetIDs,
	}
	if mgr == nil {
		return cat
	}

	for _, hb := range mgr.GetAllCreatureHandbooks() {
		if hb != nil && hb.RelateID > 0 {
			cat.handbookIDs[int(hb.RelateID)] = true
		}
	}

	creatures := mgr.GetAllCreatures()
	sort.Slice(creatures, func(i, j int) bool {
		return creatures[i].ID < creatures[j].ID
	})

	for _, c := range creatures {
		if c == nil || c.ID <= 0 || strings.TrimSpace(c.Name) == "" {
			continue
		}
		cat.byID[int(c.ID)] = c
		if isPlayablePetTemplate(c, cat.handbookIDs) {
			cat.playablePets = append(cat.playablePets, c)
		}
	}

	bestExact := make(map[string]creatureMatchCandidate)
	for _, c := range creatures {
		if c == nil || c.ID <= 0 || strings.TrimSpace(c.Name) == "" {
			continue
		}
		tier := creatureResolutionTier(c, cat.handbookIDs)
		for _, alias := range creatureSummonAliases(c.Name) {
			if len(alias) < 3 {
				continue
			}
			existing, exists := bestExact[alias]
			if !exists || tier < existing.Tier || (tier == existing.Tier && int(c.ID) < existing.TemplateID) {
				bestExact[alias] = creatureMatchCandidate{
					TemplateID: int(c.ID),
					Alias:      alias,
					Tier:       tier,
					Exact:      true,
				}
			}
		}
	}

	for alias, targetID := range cat.curatedTarget {
		if existing, exists := bestExact[alias]; exists && existing.Tier <= 2 {
			continue
		}
		if c, ok := cat.byID[targetID]; ok && c != nil {
			bestExact[alias] = creatureMatchCandidate{
				TemplateID: targetID,
				Alias:      alias,
				Tier:       0,
				Exact:      true,
			}
		}
	}

	exactEntries := make([]creatureMatchCandidate, 0, len(bestExact))
	for _, entry := range bestExact {
		exactEntries = append(exactEntries, entry)
	}
	sort.Slice(exactEntries, func(i, j int) bool {
		if len(exactEntries[i].Alias) != len(exactEntries[j].Alias) {
			return len(exactEntries[i].Alias) > len(exactEntries[j].Alias)
		}
		if exactEntries[i].Tier != exactEntries[j].Tier {
			return exactEntries[i].Tier < exactEntries[j].Tier
		}
		return exactEntries[i].TemplateID < exactEntries[j].TemplateID
	})
	cat.exactEntries = exactEntries
	cat.aliasEntries = nil
	return cat
}

func isExcludedMonsterName(normalizedName string) bool {
	return strings.Contains(normalizedName, " tien hoa ") ||
		strings.Contains(normalizedName, " quai test ") ||
		strings.Contains(normalizedName, " kiep nan ") ||
		strings.Contains(normalizedName, " ao ma thap ") ||
		strings.Contains(normalizedName, " tran ma thap ") ||
		strings.Contains(normalizedName, " su kien ") ||
		strings.Contains(normalizedName, " boss ") ||
		strings.Contains(normalizedName, " phan than ") ||
		strings.Contains(normalizedName, " so tay ma thu ") ||
		strings.Contains(normalizedName, " cung kim nguu ") ||
		strings.Contains(normalizedName, " ban truong thanh ") ||
		strings.Contains(normalizedName, " ty ty bat tu ")
}

func isPlayablePetTemplate(c *models.CreatureTemplate, handbookIDs map[int]bool) bool {
	if c == nil || c.ID <= 0 || strings.TrimSpace(c.Name) == "" {
		return false
	}
	if int(c.UseLv) >= 200 {
		return false
	}
	norm := normalizePetSummonText(c.Name)
	if isExcludedMonsterName(norm) {
		return false
	}
	if int(c.ShowAble) == 1 {
		return true
	}
	if handbookIDs[int(c.ID)] {
		return true
	}
	if int(c.Catchable) > 0 {
		return true
	}
	return false
}

func creatureResolutionTier(c *models.CreatureTemplate, handbookIDs map[int]bool) int {
	if c == nil {
		return 99
	}
	norm := normalizePetSummonText(c.Name)
	excluded := isExcludedMonsterName(norm)
	if int(c.ShowAble) == 1 && !excluded && int(c.UseLv) < 200 {
		return 1
	}
	if handbookIDs[int(c.ID)] && !excluded && int(c.UseLv) < 200 {
		return 2
	}
	if int(c.Catchable) > 0 && !excluded {
		return 3
	}
	if !excluded {
		return 4
	}
	return 5
}

func stripBaoBaoSuffix(alias string) string {
	trimmed := strings.TrimSpace(alias)
	trimmed = strings.TrimSuffix(trimmed, " bao bao")
	return strings.TrimSpace(trimmed)
}

func findCandidatesInText(text string, entries []creatureMatchCandidate) []creatureMatchCandidate {
	raw := make([]creatureMatchCandidate, 0)
	for _, entry := range entries {
		alias := stripBaoBaoSuffix(entry.Alias)
		if len(alias) < 3 {
			continue
		}

		countPattern := regexp.MustCompile(`(\d+)\s+(?:pet\s+)?` + regexp.QuoteMeta(alias) + `(?:\s+bao\s+bao)?`)
		for _, m := range countPattern.FindAllStringSubmatchIndex(text, -1) {
			if len(m) < 4 {
				continue
			}
			if m[0] > 0 && text[m[0]-1] != ' ' {
				continue
			}
			if m[1] < len(text) && text[m[1]] != ' ' {
				continue
			}
			cnt, err := strconv.Atoi(text[m[2]:m[3]])
			if err != nil || cnt <= 0 || cnt > 50 {
				continue
			}
			raw = append(raw, creatureMatchCandidate{
				TemplateID: entry.TemplateID,
				Alias:      alias,
				Tier:       entry.Tier,
				Exact:      entry.Exact,
				Count:      cnt,
				Start:      m[0],
				End:        m[1],
			})
		}

		singlePattern := regexp.MustCompile(`(?:pet\s+)?` + regexp.QuoteMeta(alias) + `(?:\s+bao\s+bao)?`)
		for _, m := range singlePattern.FindAllStringIndex(text, -1) {
			if m[0] > 0 && text[m[0]-1] != ' ' {
				continue
			}
			if m[1] < len(text) && text[m[1]] != ' ' {
				continue
			}
			raw = append(raw, creatureMatchCandidate{
				TemplateID: entry.TemplateID,
				Alias:      alias,
				Tier:       entry.Tier,
				Exact:      entry.Exact,
				Count:      1,
				Start:      m[0],
				End:        m[1],
			})
		}
	}
	return raw
}

func overlapsSpan(start int, end int, occupied [][2]int) bool {
	for _, span := range occupied {
		if start < span[1] && end > span[0] {
			return true
		}
	}
	return false
}

func selectNonOverlappingCandidates(candidates []creatureMatchCandidate, occupied *[][2]int) []creatureMatchCandidate {
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Start != candidates[j].Start {
			return candidates[i].Start < candidates[j].Start
		}
		if len(candidates[i].Alias) != len(candidates[j].Alias) {
			return len(candidates[i].Alias) > len(candidates[j].Alias)
		}
		if candidates[i].Count != candidates[j].Count {
			return candidates[i].Count > candidates[j].Count
		}
		if candidates[i].Tier != candidates[j].Tier {
			return candidates[i].Tier < candidates[j].Tier
		}
		return candidates[i].TemplateID < candidates[j].TemplateID
	})

	selected := make([]creatureMatchCandidate, 0)
	for _, cand := range candidates {
		if overlapsSpan(cand.Start, cand.End, *occupied) {
			continue
		}
		selected = append(selected, cand)
		*occupied = append(*occupied, [2]int{cand.Start, cand.End})
	}
	return selected
}

func matchCreaturesInText(text string, cat *creatureCatalog) []creatureMatchCandidate {
	if strings.TrimSpace(text) == "" || cat == nil {
		return nil
	}

	occupied := make([][2]int, 0)
	exactMatches := selectNonOverlappingCandidates(findCandidatesInText(text, cat.exactEntries), &occupied)
	aliasMatches := selectNonOverlappingCandidates(findCandidatesInText(text, cat.aliasEntries), &occupied)

	combined := append(exactMatches, aliasMatches...)
	sort.Slice(combined, func(i, j int) bool {
		return combined[i].Start < combined[j].Start
	})
	return combined
}

func resolveDirectTemplateCreatureIDs(tpl *models.ItemTemplateTemplate, cat *creatureCatalog) []int {
	if tpl == nil || cat == nil {
		return nil
	}
	rawIDs := []int{int(tpl.I1), int(tpl.I2), int(tpl.I3)}
	result := make([]int, 0, 3)
	for _, cid := range rawIDs {
		if cid <= 0 {
			continue
		}
		if c, ok := cat.byID[cid]; ok && c != nil && isPlayablePetTemplate(c, cat.handbookIDs) {
			result = append(result, cid)
		}
	}
	return result
}

func isNonPetBoxTemplate(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil {
		return true
	}
	ln := strings.ToLower(tpl.Name)
	return strings.Contains(ln, "thú cưỡi") ||
		strings.Contains(ln, "phi hành") ||
		strings.Contains(ln, "cánh") ||
		strings.Contains(ln, "thời trang") ||
		strings.Contains(ln, "phù văn") ||
		strings.Contains(ln, "sách kỹ năng") ||
		strings.Contains(ln, "yếu quyết") ||
		strings.Contains(ln, "trang bị") ||
		strings.Contains(ln, "bảo thạch") ||
		strings.Contains(ln, "nội đơn") ||
		strings.Contains(ln, "thuốc") ||
		strings.Contains(ln, "tẩy tủy") ||
		strings.Contains(ln, "trứng gà") ||
		strings.Contains(ln, "ma tâm") ||
		strings.Contains(ln, "ma vật tâm")
}

func isExplicitItemChoiceBox(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil {
		return false
	}
	ln := strings.ToLower(tpl.Name)
	ld := strings.ToLower(tpl.Description)
	if strings.Contains(ln, "sắc cam") || strings.Contains(ln, "mộng mơ") || strings.Contains(ln, "tự chọn 11/11") {
		return true
	}
	return strings.Contains(ld, "túi quà cánh") ||
		strings.Contains(ld, "túi quà pet cam") ||
		strings.Contains(ld, "sách kỹ năng pet")
}

func parseExactPetQuality(tpl *models.ItemTemplateTemplate) float64 {
	if tpl == nil {
		return 0
	}
	if m := descriptionQualityPattern.FindStringSubmatch(tpl.Description); len(m) >= 2 {
		s := strings.ReplaceAll(m[1], ",", ".")
		if f, err := strconv.ParseFloat(s, 64); err == nil && f > 0 && f <= 25 {
			return f
		}
	}
	if m := descriptionTrailingQualityPattern.FindStringSubmatch(strings.ToLower(tpl.Description)); len(m) >= 2 {
		s := strings.ReplaceAll(m[1], ",", ".")
		if f, err := strconv.ParseFloat(s, 64); err == nil && f > 0 && f <= 25 {
			return f
		}
	}

	normDesc := normalizePetSummonText(tpl.Description)
	diacDesc := normalizeDiacriticLower(tpl.Description)
	if strings.Contains(diacDesc, " phẩm chất cam ") || strings.Contains(diacDesc, " màu cam ") || strings.Contains(diacDesc, " pet cam ") || strings.Contains(diacDesc, " ảo hóa cam ") || strings.Contains(diacDesc, " bảo bảo cam ") || strings.Contains(diacDesc, " cam ") {
		return 2.5
	}
	if strings.Contains(diacDesc, " phẩm chất tím ") || strings.Contains(diacDesc, " màu tím ") || strings.Contains(diacDesc, " pet tím ") || strings.Contains(diacDesc, " tím ") {
		return 1.9
	}
	if strings.Contains(normDesc, " pham chat xanh duong ") || strings.Contains(normDesc, " mau xanh duong ") || strings.Contains(normDesc, " xanh duong ") || strings.Contains(normDesc, " xanh lam ") || strings.Contains(diacDesc, " pet lam ") || strings.Contains(diacDesc, " màu lam ") || strings.Contains(diacDesc, " lam ") {
		return 1.5
	}
	if strings.Contains(diacDesc, " phẩm chất lục ") || strings.Contains(diacDesc, " màu lục ") || strings.Contains(normDesc, " xanh la ") || strings.Contains(diacDesc, " pet lục ") {
		return 1.3
	}
	if strings.Contains(normDesc, " mau xanh ") {
		return 1.4
	}

	diacName := normalizeDiacriticLower(tpl.Name)
	if strings.Contains(diacName, " cam ") {
		return 2.5
	}
	if strings.Contains(diacName, " tím ") {
		return 1.9
	}
	if strings.Contains(diacName, " lam ") || strings.Contains(normalizePetSummonText(tpl.Name), " xanh duong ") {
		return 1.5
	}
	if strings.Contains(diacName, " lục ") {
		return 1.3
	}

	switch int(tpl.Color) {
	case 1:
		return 1.3
	case 2:
		return 1.5
	case 3:
		return 1.9
	case 4:
		return 2.5
	}
	return 0
}

func normalizeDiacriticLower(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	lowered := strings.ToLower(value)
	var builder strings.Builder
	builder.Grow(len(lowered) + 2)
	builder.WriteByte(' ')
	lastSpace := true
	for _, r := range lowered {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) {
			builder.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace {
			builder.WriteByte(' ')
			lastSpace = true
		}
	}
	if !lastSpace {
		builder.WriteByte(' ')
	}
	return builder.String()
}

func parseGiftBoxQuality(tpl *models.ItemTemplateTemplate) int {
	if q := parseExactPetQuality(tpl); q > 0 {
		return int(math.Round(q * 10))
	}
	if tpl == nil {
		return 15
	}
	return parsePetTierQuality(normalizePetSummonText(tpl.Name+" "+tpl.Description), 0)
}

func collectExcludedMapDungeonCreatureIDs(mgr *gamedata.Manager) map[int]bool {
	excluded := make(map[int]bool)
	if mgr == nil {
		return excluded
	}
	for _, mc := range mgr.GetAllMapCreatures() {
		if mc != nil && mc.Cid > 0 {
			excluded[int(mc.Cid)] = true
		}
	}
	for _, nc := range mgr.GetAllNpcCreatures() {
		if nc != nil && nc.Cid > 0 {
			excluded[int(nc.Cid)] = true
		}
	}
	return excluded
}

func collectCoveredPetTemplateIDs(mgr *gamedata.Manager, cat *creatureCatalog) map[int]bool {
	covered := make(map[int]bool)
	if mgr == nil || cat == nil {
		return covered
	}
	for _, tpl := range mgr.GetAllItems() {
		if tpl == nil || tpl.ID <= 0 || int(tpl.ID) == superPetGiftBoxTemplateID {
			continue
		}
		if int(tpl.UseType) != 1 || (int(tpl.Type) != 508 && int(tpl.Type) != 550) {
			continue
		}
		if isNonPetBoxTemplate(tpl) || isExplicitItemChoiceBox(tpl) {
			continue
		}
		for _, cid := range resolveDirectTemplateCreatureIDs(tpl, cat) {
			covered[cid] = true
		}
		text := normalizePetSummonText(tpl.Description)
		if text == "" {
			continue
		}
		if !hasPetBoxSignal(tpl) {
			continue
		}
		for _, cand := range matchCreaturesInText(text, cat) {
			covered[cand.TemplateID] = true
		}
	}
	return covered
}

func hasPetBoxSignal(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil {
		return false
	}
	combined := normalizePetSummonText(tpl.Name + " " + tpl.Description)
	if strings.Contains(combined, " pet ") || strings.Contains(combined, " than thu ") {
		return true
	}
	if parseDescriptionQuality(tpl.Description) > 0 {
		return true
	}
	if descriptionTrailingQualityPattern.MatchString(strings.ToLower(tpl.Description)) {
		return true
	}
	normDesc := normalizePetSummonText(tpl.Description)
	if (strings.Contains(normDesc, " chua ") || strings.Contains(normDesc, " mo nhan ")) && parseExactPetQuality(tpl) > 0 {
		return true
	}
	return false
}

func buildSuperPetChoices(mgr *gamedata.Manager, tierQuality int) []*GiftBoxChoice {
	cat := buildCreatureCatalog(mgr)
	covered := collectCoveredPetTemplateIDs(mgr, cat)
	excludedMapDungeon := collectExcludedMapDungeonCreatureIDs(mgr)

	candidates := make([]*models.CreatureTemplate, 0)
	for _, c := range cat.playablePets {
		if int(c.ShowAble) != 1 {
			continue
		}
		if excludedMapDungeon[int(c.ID)] || covered[int(c.ID)] {
			continue
		}
		candidates = append(candidates, c)
	}

	if len(candidates) == 0 {
		for _, c := range cat.playablePets {
			if int(c.ShowAble) == 1 && !excludedMapDungeon[int(c.ID)] {
				candidates = append(candidates, c)
			}
		}
	}

	if len(candidates) == 0 {
		for _, c := range mgr.GetAllCreatures() {
			if c != nil && c.ID > 0 && strings.TrimSpace(c.Name) != "" && c.GrowBase > 0 && !excludedMapDungeon[int(c.ID)] {
				candidates = append(candidates, c)
			}
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].QLevel != candidates[j].QLevel {
			return candidates[i].QLevel > candidates[j].QLevel
		}
		return candidates[i].ID < candidates[j].ID
	})

	choices := make([]*GiftBoxChoice, 0, len(candidates))
	for _, c := range candidates {
		q := tierQuality
		if q <= 0 {
			q = int(c.GrowBase * 10)
		}
		if q <= 0 {
			q = 15
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 12,
			ID:        int(c.ID),
			StackNum:  1,
			Quality:   q,
		})
	}
	return choices
}
