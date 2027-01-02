// FIX_124 Round 2 tests for F1 raw-defense scaling matrix and F2 20% minimum base damage floor.
package combat

import (
	"math"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata/models"
)

func TestFIX124_F1_NormalizeEncounterTemplate_ScalesRawBeforeConvert(t *testing.T) {
	mob := models.CreatureTemplate{
		ID: 2192, Name: "Kiếm Thánh",
		AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600,
		AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200,
		AttEnergy: 400, AptEnergy: 1700, GrowBase: 0.8, Life: 20000,
	}
	st := CalculateCreatureStats(&mob, 120)
	base := stats.BuildBaseStats(stats.Profile{
		SeedHP: 50, SeedMP: 20, SeedHit: 100, SeedSpeed: 100,
		GrowthScale: max(1.0, mob.GrowBase),
		Strength:    mob.AttStrength, AptStrength: mob.AptStrength,
		Agility: mob.AttAgility, AptAgility: mob.AptAgility,
		Stamina: mob.AttStamina, AptStamina: mob.AptStamina,
		Intelligence: mob.AttIntelligence, AptIntelligence: mob.AptIntelligence,
		Energy: mob.AttEnergy, AptEnergy: mob.AptEnergy,
	})
	rawDef := stats.ScaleCreatureCombatStat(base.Defense, 120)
	rawMDef := stats.ScaleCreatureCombatStat(base.MagicDefense, 120)
	ratio := 55.0 / 120.0
	wantDef := maxInt(10+55*2, stats.ScaleCreatureDefense(scaleTemplateStat(rawDef, ratio), 55))
	wantMDef := maxInt(10+55, stats.ScaleCreatureDefense(scaleTemplateStat(rawMDef, ratio), 55))

	got := NormalizeEncounterTemplateForPlayer(st, 50)
	if got.Defense != wantDef || got.MagicDefense != wantMDef {
		t.Errorf("NormalizeEncounterTemplateForPlayer(120->55): def=%d mdef=%d, want def=%d mdef=%d",
			got.Defense, got.MagicDefense, wantDef, wantMDef)
	}

	b := domaincombat.NewBattle(domaincombat.BattleTypePVE, 1)
	p := domaincombat.NewParticipant("npc_0", got.Name, domaincombat.SideEnemy, true)
	p.Position = 0
	p.EntityType = domaincombat.ParticipantTypeCreature
	applyTemplateStats(p, got)
	b.AddParticipant(p)
	dto := b.ToDTO()
	if cl, ok := dto["cList"].(map[string]interface{}); ok {
		if row, ok := cl["0"].(map[string]interface{}); ok {
			for _, bad := range []string{"rawDefense", "rawMagicDefense", "RawDefense", "RawMagicDefense"} {
				if _, exists := row[bad]; exists {
					t.Errorf("client battle cList leaked internal field %q", bad)
				}
			}
		}
	}
}

func TestFIX124_F1_KiemThanhMatrix_PhysAndMagic(t *testing.T) {
	kiemThanh := models.CreatureTemplate{
		ID: 2192, Name: "Kiếm Thánh",
		AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600,
		AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200,
		AttEnergy: 400, AptEnergy: 1700, GrowBase: 0.8, Life: 20000,
	}
	levels := []int{50, 70, 100, 130, 150}
	pcts := []int{5, 8, 10, 12, 20, 60, 100}
	for _, lv := range levels {
		rawD, rawM := rawOldDef(&kiemThanh, lv)
		st := CalculateCreatureStats(&kiemThanh, lv)
		hp := st.Life
		mdP := buildFix124RefPlayer(lv, false, fix124Tiers[1])
		mdM := buildFix124RefPlayer(lv, true, fix124Tiers[1])
		for _, pct := range pcts {
			oldD := max(1, rawD*pct/100)
			oldM := max(1, rawM*pct/100)
			newD := stats.ScaleCreatureDefense(oldD, lv)
			newM := stats.ScaleCreatureDefense(oldM, lv)
			hpScaled := max(1, hp*pct/100)
			pOld := hitsToKill(hpScaled, oldFormulaDmg(mdP.Attack, oldD, lv))
			pNew := hitsToKill(hpScaled, newFormulaDmg(mdP.Attack, newD))
			mOld := hitsToKill(hpScaled, oldFormulaDmg(mdM.MagicAttack, oldM, lv))
			mNew := hitsToKill(hpScaled, newFormulaDmg(mdM.MagicAttack, newM))
			pPct := (float64(pNew) - float64(pOld)) / float64(max(1, pOld)) * 100
			mPct := (float64(mNew) - float64(mOld)) / float64(max(1, mOld)) * 100
			if lv == 50 && pct == 100 {
				t.Logf("NOTE lv=50 pct=100 (documented): Phys %d->%d (%.1f%%), Mag %d->%d (%.1f%%)", pOld, pNew, pPct, mOld, mNew, mPct)
				continue
			}
			limit := 20.0
			if pct <= 20 {
				limit = 5.0
			}
			if math.Abs(pPct) > limit && pOld > 20 {
				t.Errorf("lv=%d pct=%d%% Phys: %d->%d (%.1f%%), exceeds +-%.0f%%", lv, pct, pOld, pNew, pPct, limit)
			}
			if math.Abs(mPct) > limit && mOld > 20 {
				t.Errorf("lv=%d pct=%d%% Mag: %d->%d (%.1f%%), exceeds +-%.0f%%", lv, pct, mOld, mNew, mPct, limit)
			}
		}
	}
}

func TestFIX124_F2_NoOneDamageRowsForWeakVsBossAndMobVsMedium(t *testing.T) {
	for _, s := range fix124Specimens {
		tpl := s.tpl
		st := CalculateCreatureStats(&tpl, s.level)
		newDef := st.Defense * s.scalePct / 100
		if s.scalePct != 100 {
			rawD, _ := rawOldDef(&tpl, s.level)
			newDef = stats.ScaleCreatureDefense(max(1, rawD*s.scalePct/100), s.level)
		}
		if s.group == "Quái bản đồ" {
			mp := buildFix124RefPlayer(s.level, false, fix124Tiers[1])
			atk := max(1, st.Attack*s.scalePct/100)
			dmg := newFormulaDmg(atk, mp.Defense)
			if dmg <= 1 {
				t.Errorf("map mob %s lv%d deals %.0f dmg to medium player (atk=%d plDef=%d), want > 1", s.name, s.level, dmg, atk, mp.Defense)
			}
		}
		if s.group == "Boss bản đồ" || s.group == "Boss ngày" {
			wp := buildFix124RefPlayer(s.level, false, fix124Tiers[0])
			dmg := newFormulaDmg(wp.Attack, newDef)
			if dmg <= 1 {
				t.Errorf("weak player lv%d deals %.0f dmg to boss %s (wkAtk=%d def=%d), want > 1", s.level, dmg, s.name, wp.Attack, newDef)
			}
		}
	}
}
