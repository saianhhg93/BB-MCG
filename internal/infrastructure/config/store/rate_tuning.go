// Dynamic game rate and probability tuning loaded from public.game_tuning.
package store

import (
	"encoding/json"
	"math"
)

type RateTuning struct {
	EquipStarRates             [11]int
	JewelUpgradeBaseRate       float64
	CraftLv5OrangeRate         int
	MonsterHeartBaseRate       int
	MonsterHeartJingshiBonus   int
	WingStarRates              [11]int
	WingJoinRates              [4]int
	WingEvoCritX5Rate          int
	WingFeatherUpdateRates     [4]int
	WingFeatherUpdateLuckBonus int
	WingFeatherMixRateNormal   int
	WingFeatherMixRateRare     int
	WingFeatherMixLuckBonus    int
	PetEquColorRates           [4]int
	PetCatchBaseHigher         int
	PetCatchBaseEqual          int
	PetCatchBaseLower          int
	PetCatchMissingHPBonus     int
	PetCatchDeficitPenalty     int
	MountFeedCritRate          int
	WorldBossSilverRates       [5]int
	QuestDropMultiplier        int
	PetExpShareRatio           float64
	EncounterRateMultiplier    float64
	EncounterMaxRate           float64
	FairyBigCritRate           int
	FairySmallCritRate         int
	PetFeatherRateMultiplier   float64
	DungeonRareBoxRate         int
}

func DefaultRateTuning() RateTuning {
	return RateTuning{
		EquipStarRates:             [11]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30},
		JewelUpgradeBaseRate:       20,
		CraftLv5OrangeRate:         5,
		MonsterHeartBaseRate:       20,
		MonsterHeartJingshiBonus:   20,
		WingStarRates:              [11]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30},
		WingJoinRates:              [4]int{100, 80, 50, 30},
		WingEvoCritX5Rate:          20,
		WingFeatherUpdateRates:     [4]int{100, 90, 75, 55},
		WingFeatherUpdateLuckBonus: 5,
		WingFeatherMixRateNormal:   60,
		WingFeatherMixRateRare:     30,
		WingFeatherMixLuckBonus:    10,
		PetEquColorRates:           [4]int{80, 50, 30, 20},
		PetCatchBaseHigher:         50,
		PetCatchBaseEqual:          36,
		PetCatchBaseLower:          5,
		PetCatchMissingHPBonus:     65,
		PetCatchDeficitPenalty:     2,
		MountFeedCritRate:          5,
		WorldBossSilverRates:       [5]int{100, 85, 65, 45, 25},
		QuestDropMultiplier:        5,
		PetExpShareRatio:           0.5,
		EncounterRateMultiplier:    1.0,
		EncounterMaxRate:           0.75,
		FairyBigCritRate:           5,
		FairySmallCritRate:         15,
		PetFeatherRateMultiplier:   1,
		DungeonRareBoxRate:         50,
	}
}

func decodeRateTuning(values map[string]json.RawMessage) RateTuning {
	rt := DefaultRateTuning()
	if len(values) == 0 {
		return rt
	}

	decodeIntArrayInto(values["equip_star_rates"], rt.EquipStarRates[:], 0, 100)
	rt.JewelUpgradeBaseRate = decodeClampedFloat(values["jewel_upgrade_base_rate"], rt.JewelUpgradeBaseRate, 1, 100)
	rt.CraftLv5OrangeRate = decodeClampedInt(values["craft_lv5_orange_rate"], rt.CraftLv5OrangeRate, 0, 100)
	rt.MonsterHeartBaseRate = decodeClampedInt(values["monster_heart_base_rate"], rt.MonsterHeartBaseRate, 1, 100)
	rt.MonsterHeartJingshiBonus = decodeClampedInt(values["monster_heart_jingshi_bonus"], rt.MonsterHeartJingshiBonus, 0, 100)

	decodeIntArrayInto(values["wing_star_rates"], rt.WingStarRates[:], 0, 100)
	decodeIntArrayInto(values["wing_join_rates"], rt.WingJoinRates[:], 0, 100)
	rt.WingEvoCritX5Rate = decodeClampedInt(values["wing_evo_crit_x5_rate"], rt.WingEvoCritX5Rate, 0, 100)
	decodeIntArrayInto(values["wing_feather_update_rates"], rt.WingFeatherUpdateRates[:], 0, 100)
	rt.WingFeatherUpdateLuckBonus = decodeClampedInt(values["wing_feather_update_luck_bonus"], rt.WingFeatherUpdateLuckBonus, 0, 100)
	rt.WingFeatherMixRateNormal = decodeClampedInt(values["wing_feather_mix_rate_normal"], rt.WingFeatherMixRateNormal, 0, 100)
	rt.WingFeatherMixRateRare = decodeClampedInt(values["wing_feather_mix_rate_rare"], rt.WingFeatherMixRateRare, 0, 100)
	rt.WingFeatherMixLuckBonus = decodeClampedInt(values["wing_feather_mix_luck_bonus"], rt.WingFeatherMixLuckBonus, 0, 100)

	decodeIntArrayInto(values["pet_equ_color_rates"], rt.PetEquColorRates[:], 0, 100)
	rt.PetCatchBaseHigher = decodeClampedInt(values["pet_catch_base_higher"], rt.PetCatchBaseHigher, 0, 100)
	rt.PetCatchBaseEqual = decodeClampedInt(values["pet_catch_base_equal"], rt.PetCatchBaseEqual, 0, 100)
	rt.PetCatchBaseLower = decodeClampedInt(values["pet_catch_base_lower"], rt.PetCatchBaseLower, 0, 100)
	rt.PetCatchMissingHPBonus = decodeClampedInt(values["pet_catch_missing_hp_bonus"], rt.PetCatchMissingHPBonus, 0, 100)
	rt.PetCatchDeficitPenalty = decodeClampedInt(values["pet_catch_deficit_penalty"], rt.PetCatchDeficitPenalty, 0, 20)
	rt.MountFeedCritRate = decodeClampedInt(values["mount_feed_crit_rate"], rt.MountFeedCritRate, 0, 100)

	decodeIntArrayInto(values["worldboss_silver_rates"], rt.WorldBossSilverRates[:], 0, 100)
	rt.QuestDropMultiplier = decodeClampedInt(values["quest_drop_multiplier"], rt.QuestDropMultiplier, 1, 50)
	rt.PetExpShareRatio = decodeClampedFloat(values["pet_exp_share_ratio"], rt.PetExpShareRatio, 0, 10)
	rt.EncounterRateMultiplier = decodeClampedFloat(values["encounter_rate_multiplier"], rt.EncounterRateMultiplier, 0, 10)
	rt.EncounterMaxRate = decodePercentRatio(values["encounter_max_rate"], rt.EncounterMaxRate, 0.01, 1.0)

	rt.FairyBigCritRate = decodeClampedInt(values["fairy_big_crit_rate"], rt.FairyBigCritRate, 0, 100)
	rt.FairySmallCritRate = decodeClampedInt(values["fairy_small_crit_rate"], rt.FairySmallCritRate, 0, 100)
	rt.PetFeatherRateMultiplier = decodeClampedFloat(values["pet_feather_rate_multiplier"], rt.PetFeatherRateMultiplier, 0, 10)
	rt.DungeonRareBoxRate = decodeClampedInt(values["dungeon_rare_box_rate"], rt.DungeonRareBoxRate, 0, 100)

	return rt
}

func decodeClampedInt(raw json.RawMessage, fallback, minVal, maxVal int) int {
	if len(raw) == 0 {
		return fallback
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	res := int(math.Round(v))
	if res < minVal {
		return minVal
	}
	if res > maxVal {
		return maxVal
	}
	return res
}

func decodeClampedFloat(raw json.RawMessage, fallback, minVal, maxVal float64) float64 {
	if len(raw) == 0 {
		return fallback
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func decodePercentRatio(raw json.RawMessage, fallback, minVal, maxVal float64) float64 {
	if len(raw) == 0 {
		return fallback
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	if v > 1 {
		v = v / 100.0
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func decodeIntArrayInto(raw json.RawMessage, target []int, minVal, maxVal int) {
	if len(raw) == 0 || len(target) == 0 {
		return
	}
	var vals []float64
	if err := json.Unmarshal(raw, &vals); err != nil || len(vals) == 0 {
		return
	}
	limit := len(target)
	if len(vals) < limit {
		limit = len(vals)
	}
	for i := 0; i < limit; i++ {
		if math.IsNaN(vals[i]) || math.IsInf(vals[i], 0) {
			continue
		}
		v := int(math.Round(vals[i]))
		if v < minVal {
			v = minVal
		}
		if v > maxVal {
			v = maxVal
		}
		target[i] = v
	}
}
