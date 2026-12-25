// FIX_62(C4) Archer/Mage (class 4) elemental chain skill profiles: 100 base IDs and 100 upgraded (!) IDs.
// Preserves Template.Multiplier from DB descriptions (DamageMult = 0) and reads Element from the DB column.
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func elementChainNext(el int) []int {
	switch el {
	case 1:
		return []int{2}
	case 2:
		return []int{3, 4, 5, 6}
	case 3:
		return []int{4, 1}
	case 4:
		return []int{5, 1}
	case 5:
		return []int{6, 1}
	case 6:
		return []int{3, 1}
	default:
		return nil
	}
}

func registerArcherElementSkill(id, fallbackElem int, extraShotPct float64) {
	registerClassSkill(id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		el := int(tpl.Element)
		if el <= 0 {
			el = fallbackElem
		}
		profile := &combat.ClassSkillProfile{
			Mode:         combat.ClassSkillDamage,
			Target:       combat.TargetEnemy,
			MPCost:       tpl.UseMP,
			Element:      el,
			NextElements: elementChainNext(el),
		}
		if extraShotPct > 0 {
			profile.ExtraShotChance = combat.ClassSkillPhiVuExtraShotChance
			profile.ExtraShotDamagePct = extraShotPct
		}
		return profile
	})
}

func init() {
	phiVuBase := [10]int{1789, 1790, 1791, 1792, 1793, 1794, 1795, 1796, 1797, 1798}
	phiVuElems := [10]int{5, 6, 3, 4, 5, 6, 3, 4, 1, 2}
	for i := 0; i < 10; i++ {
		registerArcherElementSkill(phiVuBase[i], phiVuElems[i], 0)
		registerArcherElementSkill(40101+i, phiVuElems[i], float64(i+1))
	}

	tinhHaBase := [10]int{1851, 1852, 1853, 1854, 1855, 1856, 1857, 1859, 1858, 1861}
	tinhHaUp := [10]int{40701, 40702, 40703, 40704, 40705, 40706, 40707, 40709, 40708, 40710}
	tinhHaElems := [10]int{2, 2, 2, 2, 1, 1, 1, 1, 2, 1}
	for i := 0; i < 10; i++ {
		registerArcherElementSkill(tinhHaBase[i], tinhHaElems[i], 0)
		registerArcherElementSkill(tinhHaUp[i], tinhHaElems[i], 0)
	}

	vanThachBase := [10]int{1830, 1829, 1831, 1832, 1833, 1834, 1835, 1836, 1837, 1838}
	for i := 0; i < 10; i++ {
		registerArcherElementSkill(vanThachBase[i], 4, 0)
		registerArcherElementSkill(40501+i, 4, 0)
	}

	fixedFamilies := []struct {
		baseStart int
		upStart   int
		elem      int
	}{
		{1799, 40201, 3},
		{1809, 40301, 4},
		{1819, 40401, 5},
		{1840, 40601, 6},
		{1862, 40801, 5},
		{1872, 40901, 3},
		{1882, 41001, 6},
	}
	for _, fam := range fixedFamilies {
		for i := 0; i < 10; i++ {
			registerArcherElementSkill(fam.baseStart+i, fam.elem, 0)
			registerArcherElementSkill(fam.upStart+i, fam.elem, 0)
		}
	}
}
