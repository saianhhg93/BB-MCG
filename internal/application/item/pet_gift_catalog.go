// Shared pet gift box catalog, alias resolution, and uncovered-pet discovery helpers.
package item

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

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
	Count      int
	Start      int
	End        int
}

type creatureCatalog struct {
	byID          map[int]*models.CreatureTemplate
	handbookIDs   map[int]bool
	playablePets  []*models.CreatureTemplate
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

	bestByAlias := make(map[string]creatureMatchCandidate)
	for alias, targetID := range cat.curatedTarget {
		if c, ok := cat.byID[targetID]; ok && c != nil {
			bestByAlias[alias] = creatureMatchCandidate{
				TemplateID: targetID,
				Alias:      alias,
				Tier:       0,
			}
		}
	}

	for _, c := range creatures {
		if c == nil || c.ID <= 0 || strings.TrimSpace(c.Name) == "" {
			continue
		}
		tier := creatureResolutionTier(c, cat.handbookIDs)
		for _, alias := range creatureSummonAliases(c.Name) {
			if len(alias) < 3 {
				continue
			}
			existing, exists := bestByAlias[alias]
			if !exists || tier < existing.Tier || (tier == existing.Tier && int(c.ID) < existing.TemplateID) {
				bestByAlias[alias] = creatureMatchCandidate{
					TemplateID: int(c.ID),
					Alias:      alias,
					Tier:       tier,
				}
			}
		}
	}

	entries := make([]creatureMatchCandidate, 0, len(bestByAlias))
	for _, entry := range bestByAlias {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		if len(entries[i].Alias) != len(entries[j].Alias) {
			return len(entries[i].Alias) > len(entries[j].Alias)
		}
		if entries[i].Tier != entries[j].Tier {
			return entries[i].Tier < entries[j].Tier
		}
		return entries[i].TemplateID < entries[j].TemplateID
	})
	cat.aliasEntries = entries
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

func isWordBoundaryAt(text string, idx int) bool {
	if idx <= 0 || idx >= len(text) {
		return true
	}
	return text[idx] == ' '
}

func matchCreaturesInText(text string, cat *creatureCatalog) []creatureMatchCandidate {
	if strings.TrimSpace(text) == "" || cat == nil {
		return nil
	}

	raw := make([]creatureMatchCandidate, 0)
	for _, entry := range cat.aliasEntries {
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
				Count:      1,
				Start:      m[0],
				End:        m[1],
			})
		}
	}

	if len(raw) == 0 {
		return nil
	}

	sort.Slice(raw, func(i, j int) bool {
		if raw[i].Start != raw[j].Start {
			return raw[i].Start < raw[j].Start
		}
		if len(raw[i].Alias) != len(raw[j].Alias) {
			return len(raw[i].Alias) > len(raw[j].Alias)
		}
		if raw[i].Count != raw[j].Count {
			return raw[i].Count > raw[j].Count
		}
		if raw[i].Tier != raw[j].Tier {
			return raw[i].Tier < raw[j].Tier
		}
		return raw[i].TemplateID < raw[j].TemplateID
	})

	selected := make([]creatureMatchCandidate, 0)
	coveredUntil := -1
	for _, cand := range raw {
		if cand.Start < coveredUntil {
			continue
		}
		selected = append(selected, cand)
		coveredUntil = cand.End
	}
	return selected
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
		strings.Contains(ln, "trứng gà")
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

func parseGiftBoxQuality(tpl *models.ItemTemplateTemplate) int {
	if tpl == nil {
		return 15
	}
	if q := parseDescriptionQuality(tpl.Description); q > 0 {
		return q
	}
	if m := descriptionTrailingQualityPattern.FindStringSubmatch(strings.ToLower(tpl.Description)); len(m) >= 2 {
		s := strings.ReplaceAll(m[1], ",", ".")
		if f, err := strconv.ParseFloat(s, 64); err == nil && f > 0 {
			q := int(f*10 + 0.5)
			if q > 0 && q <= 250 {
				return q
			}
		}
	}
	return parsePetTierQuality(normalizePetSummonText(tpl.Name+" "+tpl.Description), 0)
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
	return descriptionTrailingQualityPattern.MatchString(strings.ToLower(tpl.Description))
}

func buildSuperPetChoices(mgr *gamedata.Manager, tierQuality int) []*GiftBoxChoice {
	cat := buildCreatureCatalog(mgr)
	covered := collectCoveredPetTemplateIDs(mgr, cat)

	candidates := make([]*models.CreatureTemplate, 0)
	for _, c := range cat.playablePets {
		if !covered[int(c.ID)] {
			candidates = append(candidates, c)
		}
	}

	if len(candidates) == 0 {
		candidates = append(candidates, cat.playablePets...)
	}

	if len(candidates) == 0 {
		for _, c := range mgr.GetAllCreatures() {
			if c != nil && c.ID > 0 && strings.TrimSpace(c.Name) != "" && c.GrowBase > 0 {
				candidates = append(candidates, c)
			}
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		ti := creatureResolutionTier(candidates[i], cat.handbookIDs)
		tj := creatureResolutionTier(candidates[j], cat.handbookIDs)
		if ti != tj {
			return ti < tj
		}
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
