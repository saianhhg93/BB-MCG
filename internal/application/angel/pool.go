// Dynamic quest pool builder for Angel Blessing (type 12) sourced strictly from loaded game data.
package angel

import (
	"sort"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
)

type QuestCatalog interface {
	GetAllQuests() []*models.QuestTemplate
	GetQuest(id int) *models.QuestTemplate
}

type poolEntry struct {
	id       int
	minLevel int
	maxLevel int
}

type Pool struct {
	brackets []int
	byTier   map[int]map[string][]poolEntry
}

func NewPool(data QuestCatalog) *Pool {
	p := &Pool{
		byTier: make(map[int]map[string][]poolEntry),
	}
	if data == nil {
		return p
	}
	bracketSet := make(map[int]bool)
	for _, tpl := range data.GetAllQuests() {
		if tpl == nil || int(tpl.Type) != predef.QuestTypeAngel {
			continue
		}
		if !IsAngelSubType(tpl.SubType) {
			continue
		}
		minLv := int(tpl.MinLevel)
		if minLv < MinLevel {
			minLv = MinLevel
		}
		if p.byTier[minLv] == nil {
			p.byTier[minLv] = make(map[string][]poolEntry)
		}
		p.byTier[minLv][tpl.SubType] = append(p.byTier[minLv][tpl.SubType], poolEntry{
			id:       int(tpl.ID),
			minLevel: minLv,
			maxLevel: int(tpl.MaxLevel),
		})
		bracketSet[minLv] = true
	}
	p.brackets = make([]int, 0, len(bracketSet))
	for b := range bracketSet {
		p.brackets = append(p.brackets, b)
		for sub := range p.byTier[b] {
			entries := p.byTier[b][sub]
			sort.Slice(entries, func(i, j int) bool {
				return entries[i].id < entries[j].id
			})
			p.byTier[b][sub] = entries
		}
	}
	sort.Ints(p.brackets)
	return p
}

func PickTier(roll func(int) int) string {
	r := roll(TierWeightDenom)
	if r < TierWeightNormal {
		return SubTypeNormal
	}
	if r < TierWeightNormal+TierWeightMedium {
		return SubTypeMedium
	}
	return SubTypeHigh
}

func (p *Pool) PickQuest(level int, roll func(int) int) (int, bool) {
	if p == nil || level < MinLevel || len(p.brackets) == 0 {
		return 0, false
	}
	chosenBracket := -1
	for i := len(p.brackets) - 1; i >= 0; i-- {
		b := p.brackets[i]
		if b > level {
			continue
		}
		if p.bracketHasEligible(b, level) {
			chosenBracket = b
			break
		}
	}
	if chosenBracket < 0 {
		return 0, false
	}
	tier := PickTier(roll)
	candidates := p.eligibleForTier(chosenBracket, tier, level)
	if len(candidates) == 0 {
		return 0, false
	}
	idx := 0
	if len(candidates) > 1 {
		idx = roll(len(candidates))
		if idx < 0 || idx >= len(candidates) {
			idx = 0
		}
	}
	return candidates[idx], true
}

func (p *Pool) bracketHasEligible(bracket, level int) bool {
	tiers := p.byTier[bracket]
	for _, entries := range tiers {
		for _, e := range entries {
			if e.maxLevel <= 0 || level <= e.maxLevel {
				return true
			}
		}
	}
	return false
}

func (p *Pool) eligibleForTier(bracket int, tier string, level int) []int {
	entries := p.byTier[bracket][tier]
	if len(entries) == 0 {
		return nil
	}
	out := make([]int, 0, len(entries))
	for _, e := range entries {
		if e.maxLevel <= 0 || level <= e.maxLevel {
			out = append(out, e.id)
		}
	}
	return out
}
