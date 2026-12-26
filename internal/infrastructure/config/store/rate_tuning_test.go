// Unit tests for RateTuning decoding, clamping bounds, and hot-reload updates.
package store

import (
	"encoding/json"
	"testing"
)

func TestDefaultRateTuningMatchesLegacyConstants(t *testing.T) {
	rt := DefaultRateTuning()
	if rt.EquipStarRates != [11]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30} {
		t.Fatalf("unexpected default EquipStarRates: %v", rt.EquipStarRates)
	}
	if rt.JewelUpgradeBaseRate != 20 || rt.CraftLv5OrangeRate != 5 {
		t.Fatalf("unexpected item defaults: jewel=%v craft=%d", rt.JewelUpgradeBaseRate, rt.CraftLv5OrangeRate)
	}
	if rt.MonsterHeartBaseRate != 20 || rt.MonsterHeartJingshiBonus != 20 {
		t.Fatalf("unexpected monster heart defaults: %+v", rt)
	}
	if rt.WingEvoCritX5Rate != 20 || rt.WingFeatherUpdateLuckBonus != 5 {
		t.Fatalf("unexpected wing defaults: %+v", rt)
	}
	if rt.WorldBossSilverRates != [5]int{100, 85, 65, 45, 25} {
		t.Fatalf("unexpected WB silver defaults: %v", rt.WorldBossSilverRates)
	}
	if rt.QuestDropMultiplier != 5 || rt.PetExpShareRatio != 0.5 || rt.EncounterMaxRate != 0.75 {
		t.Fatalf("unexpected combat defaults: %+v", rt)
	}
	if rt.PetCatchBaseHigher != 50 || rt.PetCatchBaseEqual != 36 || rt.PetCatchBaseLower != 5 || rt.PetCatchMissingHPBonus != 65 || rt.PetCatchDeficitPenalty != 2 {
		t.Fatalf("unexpected pet catch defaults: %+v", rt)
	}
}

func TestNilStoreRateTuningFallback(t *testing.T) {
	var nilStore *Store
	if got := nilStore.RateTuning(); got != DefaultRateTuning() {
		t.Fatalf("nil Store.RateTuning() mismatch: %+v", got)
	}
	if nilStore.ExpMultiplier() != 1.0 || nilStore.DropMultiplier() != 1.0 || nilStore.GoldMultiplier() != 1.0 {
		t.Fatalf("nil Store multipliers must default to 1.0")
	}
}

func TestDecodeRateTuningOverridesAndClamping(t *testing.T) {
	values := map[string]json.RawMessage{
		"equip_star_rates":            json.RawMessage(`[100, 100, 95, 85, 75, 65, 55, 45, 35, 25, 200]`),
		"jewel_upgrade_base_rate":     json.RawMessage(`33.5`),
		"craft_lv5_orange_rate":       json.RawMessage(`15`),
		"monster_heart_base_rate":     json.RawMessage(`30`),
		"monster_heart_jingshi_bonus": json.RawMessage(`25`),
		"wing_evo_crit_x5_rate":       json.RawMessage(`40`),
		"worldboss_silver_rates":      json.RawMessage(`[100, 90, 80, 70, 60]`),
		"encounter_max_rate":          json.RawMessage(`85`),
		"encounter_rate_multiplier":   json.RawMessage(`1.5`),
		"quest_drop_multiplier":       json.RawMessage(`-10`),
		"pet_exp_share_ratio":         json.RawMessage(`"invalid"`),
	}

	rt := decodeRateTuning(values)
	if rt.EquipStarRates[10] != 100 || rt.EquipStarRates[9] != 25 {
		t.Fatalf("expected clamped EquipStarRates[10]=100 and [9]=25, got %v", rt.EquipStarRates)
	}
	if rt.JewelUpgradeBaseRate != 33.5 || rt.CraftLv5OrangeRate != 15 {
		t.Fatalf("unexpected decoded item rates: %+v", rt)
	}
	if rt.MonsterHeartBaseRate != 30 || rt.MonsterHeartJingshiBonus != 25 {
		t.Fatalf("unexpected decoded monster heart rates: %+v", rt)
	}
	if rt.WingEvoCritX5Rate != 40 || rt.WorldBossSilverRates[4] != 60 {
		t.Fatalf("unexpected decoded wing/wb rates: %+v", rt)
	}
	if rt.EncounterMaxRate != 0.85 || rt.EncounterRateMultiplier != 1.5 {
		t.Fatalf("unexpected encounter max/mult: %v / %v", rt.EncounterMaxRate, rt.EncounterRateMultiplier)
	}
	if rt.QuestDropMultiplier != 1 {
		t.Fatalf("expected QuestDropMultiplier clamped to 1, got %d", rt.QuestDropMultiplier)
	}
	if rt.PetExpShareRatio != 0.5 {
		t.Fatalf("expected malformed PetExpShareRatio to fall back to 0.5, got %v", rt.PetExpShareRatio)
	}
}

func TestDecodeRateTuningPetCatchKeysAndIgnoreLegacy(t *testing.T) {
	legacyOnly := decodeRateTuning(map[string]json.RawMessage{
		"pet_catch_base_rate": json.RawMessage(`20`),
	})
	if legacyOnly.PetCatchBaseHigher != 50 || legacyOnly.PetCatchBaseEqual != 36 || legacyOnly.PetCatchBaseLower != 5 || legacyOnly.PetCatchMissingHPBonus != 65 || legacyOnly.PetCatchDeficitPenalty != 2 {
		t.Fatalf("legacy pet_catch_base_rate must be ignored, got %+v", legacyOnly)
	}

	custom := decodeRateTuning(map[string]json.RawMessage{
		"pet_catch_base_rate":        json.RawMessage(`20`),
		"pet_catch_base_higher":      json.RawMessage(`150`),
		"pet_catch_base_equal":       json.RawMessage(`40`),
		"pet_catch_base_lower":       json.RawMessage(`-5`),
		"pet_catch_missing_hp_bonus": json.RawMessage(`70`),
		"pet_catch_deficit_penalty":  json.RawMessage(`99`),
	})
	if custom.PetCatchBaseHigher != 100 || custom.PetCatchBaseEqual != 40 || custom.PetCatchBaseLower != 0 || custom.PetCatchMissingHPBonus != 70 || custom.PetCatchDeficitPenalty != 20 {
		t.Fatalf("unexpected decoded/clamped pet catch rates: %+v", custom)
	}
}

func TestStoreRateTuningHotUpdate(t *testing.T) {
	s := &Store{snap: defaultSnapshot()}
	s.write(func(snap *snapshot) {
		snap.Rates = decodeRateTuning(map[string]json.RawMessage{
			"monster_heart_base_rate": json.RawMessage(`42`),
			"encounter_max_rate":      json.RawMessage(`0.60`),
		})
	})

	rt := s.RateTuning()
	if rt.MonsterHeartBaseRate != 42 || rt.EncounterMaxRate != 0.60 {
		t.Fatalf("unexpected updated store RateTuning: %+v", rt)
	}
}
