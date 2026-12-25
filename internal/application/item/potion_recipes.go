// Heal amounts written in the item texts that are not one fixed number: a share of the target's maximum, a base plus
// a share, or a number per target level. PotionAmounts resolves them, and the fixed potions, for one target.
package item

import "math"

type potionRecipe struct {
	hp, hpPerLevel int
	hpPct          float64
	mp, mpPerLevel int
	mpPct          float64
}

var potionRecipes = map[int]potionRecipe{
	1136: {hpPct: 30, mpPct: 30},
	1137: {hp: 5000, hpPct: 30},
	1138: {mp: 5000, mpPct: 30},
	2425: {hpPerLevel: 75},
	2426: {mpPerLevel: 40},
	2428: {hpPerLevel: 100},
	2429: {mpPerLevel: 60},
	2432: {hpPerLevel: 60},
	2433: {mpPerLevel: 30},
	2434: {hpPerLevel: 75},
	2437: {hp: 5000, hpPct: 25},
	2503: {hpPct: 100},
	2567: {hpPerLevel: 90},
	2570: {hpPerLevel: 100, hpPct: 10},
	2681: {mpPerLevel: 75},
	2684: {hpPerLevel: 1000},
	2685: {hp: 7000, hpPct: 25},
	3032: {hpPct: 100, mpPct: 100},
	3297: {mp: 1000},
	3299: {hp: 10000},
	3829: {hpPct: 100, mpPct: 100},
	4015: {hp: 10000, hpPct: 10},
	4016: {hp: 10000, hpPct: 30},
	4017: {mp: 10000, mpPct: 10},
	4018: {mp: 10000, mpPct: 30},
}

var spPotionAmounts = map[int]int{
	2427: 15,
	2430: 20,
	2431: 25,
	2568: 35,
	2569: 50,
}

func SPPotionAmount(templateID int) (int, bool) {
	amount, ok := spPotionAmounts[templateID]
	return amount, ok
}

func PotionAmounts(templateID, level, maxHP, maxMP int) (hp int, mp int, ok bool) {
	if amount, kind, fixed := GetPotionHealAmount(templateID); fixed {
		if kind == PotionHealMP {
			return 0, amount, true
		}
		return amount, 0, true
	}
	recipe, ok := potionRecipes[templateID]
	if !ok {
		return 0, 0, false
	}
	hp = recipe.hp + recipe.hpPerLevel*level + int(math.Ceil(float64(maxHP)*recipe.hpPct/100))
	mp = recipe.mp + recipe.mpPerLevel*level + int(math.Ceil(float64(maxMP)*recipe.mpPct/100))
	return hp, mp, true
}
