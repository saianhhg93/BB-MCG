// Open-sourced by BaoLT

// Pet stone refine pools (changePetStoneEnergy). Type 1 draws a stone passive: kind 2,
// type 11 skills 60901-60938, each carrying one stat buff. Type 2 draws a pet attribute
// skill: a base skill whose ex_stone_sid names an existing "Bảo Thạch*" version. The
// base id is what the stone stores, because both clients follow ex_stone_sid from it.
// Pools are sorted and memoised per cache snapshot so a reload rebuilds them.
package gamedata

import (
	"sort"
	"sync"
)

const (
	petStonePassiveFirstID = 60901
	petStonePassiveLastID  = 60938
)

type petStoneSkillPools struct {
	cache     *Cache
	passive   []int
	attribute []int
}

var petStoneSkillPoolCache sync.Map

func (m *Manager) PetStoneSkillPools() (passive []int, attribute []int) {
	cache := m.cache.Load()
	if raw, ok := petStoneSkillPoolCache.Load(m); ok {
		if pools := raw.(petStoneSkillPools); pools.cache == cache && len(pools.passive) > 0 {
			return pools.passive, pools.attribute
		}
	}
	pools := petStoneSkillPools{cache: cache}
	for _, s := range cache.GetAllSkills() {
		if s == nil {
			continue
		}
		id := int(s.ID)
		if id >= petStonePassiveFirstID && id <= petStonePassiveLastID && int(s.Kind) == 2 {
			pools.passive = append(pools.passive, id)
		}
		if target := int(s.ExStoneSid); target > 0 && cache.GetSkill(target) != nil {
			pools.attribute = append(pools.attribute, id)
		}
	}
	sort.Ints(pools.passive)
	sort.Ints(pools.attribute)
	petStoneSkillPoolCache.Store(m, pools)
	return pools.passive, pools.attribute
}
