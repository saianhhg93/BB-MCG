// Pure mount stat calculation and dress ownership shared by statfeature and mount services.
package statfeature

import (
	"math"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

const (
	MountPermanentExpiry = int64(1)
	MountMaxLevelProbe   = 60
)

type MountTemplateLookup interface {
	FindMountByTypeAndLevel(mountType, level int) *models.MountTemplate
	GetMountDress(id int) *models.MountDressTemplate
}

func MaxMountLevel(lookup MountTemplateLookup) int {
	if lookup == nil {
		return 0
	}
	maxLv := 0
	for lvl := 0; lvl <= MountMaxLevelProbe; lvl++ {
		if lookup.FindMountByTypeAndLevel(1, lvl) != nil {
			maxLv = lvl
		}
	}
	return maxLv
}

func ClampMountLevel(lv int, lookup MountTemplateLookup) int {
	if lv < 0 {
		return 0
	}
	maxLv := MaxMountLevel(lookup)
	if maxLv > 0 && lv > maxLv {
		return maxLv
	}
	return lv
}

func IsMountDressExpired(expiryMs, nowMs int64) bool {
	return expiryMs > MountPermanentExpiry && expiryMs <= nowMs
}

func OwnedMountDresses(upLv int, extraDresses map[string]int64, nowMs int64, lookup MountTemplateLookup) map[int]int64 {
	owned := map[int]int64{}
	if lookup != nil {
		for lvl := 0; lvl <= upLv; lvl++ {
			row := lookup.FindMountByTypeAndLevel(2, lvl)
			if row == nil {
				continue
			}
			if did := int(row.DressID); did > 0 {
				owned[did] = MountPermanentExpiry
			}
		}
	}
	for id, expiry := range extraDresses {
		n, err := strconv.Atoi(id)
		if err != nil || owned[n] == MountPermanentExpiry || IsMountDressExpired(expiry, nowMs) {
			continue
		}
		owned[n] = expiry
	}
	return owned
}

func ApplyMountStateBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}, nowMs int64, lookup MountTemplateLookup) {
	if bonuses == nil || lookup == nil {
		return
	}
	lv := ClampMountLevel(mountStateInt(state, "lv"), lookup)
	upLv := mountStateInt(state, "upLv")
	if upLv < 0 {
		upLv = 0
	}
	extra := mountStateExtraDresses(state)

	basicRow := lookup.FindMountByTypeAndLevel(1, lv)
	perRow := lookup.FindMountByTypeAndLevel(2, upLv)
	var (
		lifeBasic, phyAtkBasic, magAtkBasic, phyDefBasic, magDefBasic, debuffBasic float64
		lifePer, phyAtkPer, magAtkPer, phyDefPer, magDefPer, debuffPer             float64
	)
	if basicRow != nil {
		lifeBasic = basicRow.LifeBasic
		phyAtkBasic = basicRow.PhyAttackBasic
		magAtkBasic = basicRow.MagAttackBasic
		phyDefBasic = basicRow.PhyDefenseBasic
		magDefBasic = basicRow.MagDefenseBasic
		debuffBasic = basicRow.DebuffBasic
	}
	if perRow != nil {
		lifePer = perRow.LifePer
		phyAtkPer = perRow.PhyAttackPer
		magAtkPer = perRow.MagAttackPer
		phyDefPer = perRow.PhyDefensePer
		magDefPer = perRow.MagDefensePer
		debuffPer = perRow.DebuffPer
	}

	for dressID := range OwnedMountDresses(upLv, extra, nowMs, lookup) {
		dress := lookup.GetMountDress(dressID)
		if dress == nil {
			continue
		}
		lifeBasic += dress.LifeBasic
		phyAtkBasic += dress.PhyAttackBasic
		magAtkBasic += dress.MagAttackBasic
		phyDefBasic += dress.PhyDefenseBasic
		magDefBasic += dress.MagDefenseBasic
		debuffBasic += dress.DebuffBasic
		lifePer += dress.LifePer
		phyAtkPer += dress.PhyAttackPer
		magAtkPer += dress.MagAttackPer
		phyDefPer += dress.PhyDefensePer
		magDefPer += dress.MagDefensePer
		debuffPer += dress.DebuffPer
	}

	addFlat := func(propID int, basic, per float64) {
		total := basic * (1 + per/100)
		if total != 0 {
			bonuses.AddFlat(propID, int(math.Round(total)))
		}
	}
	addFlat(domainchar.PropMaxHP, lifeBasic, lifePer)
	addFlat(domainchar.PropAttack, phyAtkBasic, phyAtkPer)
	addFlat(domainchar.PropMagicAttack, magAtkBasic, magAtkPer)
	addFlat(domainchar.PropDefense, phyDefBasic, phyDefPer)
	addFlat(domainchar.PropMagicDef, magDefBasic, magDefPer)

	debuffTotal := debuffBasic * (1 + debuffPer/100)
	if debuffTotal != 0 {
		bonuses.AddFloat(domainchar.PropDebuffResist, debuffTotal)
	}
}

func mountStateInt(state map[string]interface{}, key string) int {
	if state == nil {
		return 0
	}
	switch n := state[key].(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func mountStateInt64(raw interface{}) int64 {
	switch n := raw.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}

func mountStateExtraDresses(state map[string]interface{}) map[string]int64 {
	if state == nil {
		return nil
	}
	out := map[string]int64{}
	switch raw := state["extraDresses"].(type) {
	case map[string]interface{}:
		for id, expiry := range raw {
			out[id] = mountStateInt64(expiry)
		}
	case map[string]int64:
		for id, expiry := range raw {
			out[id] = expiry
		}
	}
	return out
}
