// FIX_118 Track C2 full 22-prop matrix verification for character and fielded pet (stat sheet and battle Effective()).
package statfeature

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFix118C2_CharacterAllPropsAndFractionalDecimals(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	cases := []struct {
		id       int64
		propType int
		propVal  float64
		preflag  float64
		check    func(t *testing.T, base, app *domainchar.Character, view map[string]interface{}, baseEff, appEff stats.EffectiveStats)
	}{
		{1001, 1, 5869200, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.MaxHP-b.MaxHP != 58692 || ae.Get(stats.PropHP)-be.Get(stats.PropHP) != 58692 {
				t.Fatalf("prop 1 flat: hp delta=%d eff=%d", a.MaxHP-b.MaxHP, ae.Get(stats.PropHP)-be.Get(stats.PropHP))
			}
		}},
		{1002, 1, 2000, 1, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, _ stats.EffectiveStats) {
			want := int(math.Round(float64(b.MaxHP) * 1.20))
			if a.MaxHP != want {
				t.Fatalf("prop 1 preflag=1: MaxHP=%d want %d (base=%d)", a.MaxHP, want, b.MaxHP)
			}
		}},
		{1003, 2, 391300, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.MaxMP-b.MaxMP != 3913 || ae.Get(stats.PropMP)-be.Get(stats.PropMP) != 3913 {
				t.Fatalf("prop 2: mp delta=%d", a.MaxMP-b.MaxMP)
			}
		}},
		{1004, 4, 1173900, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.Attack-b.Attack != 11739 || ae.Get(stats.PropPhysAtk)-be.Get(stats.PropPhysAtk) != 11739 {
				t.Fatalf("prop 4: atk delta=%d", a.Attack-b.Attack)
			}
		}},
		{1005, 5, 782600, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.MagicAttack-b.MagicAttack != 7826 || ae.Get(stats.PropMagAtk)-be.Get(stats.PropMagAtk) != 7826 {
				t.Fatalf("prop 5: matk delta=%d", a.MagicAttack-b.MagicAttack)
			}
		}},
		{1006, 6, 4891000, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.Defense-b.Defense != 48910 || ae.Get(stats.PropPhysDef)-be.Get(stats.PropPhysDef) != 48910 {
				t.Fatalf("prop 6: def delta=%d", a.Defense-b.Defense)
			}
		}},
		{1007, 7, 4891000, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.MagicDefense-b.MagicDefense != 48910 || ae.Get(stats.PropMagDef)-be.Get(stats.PropMagDef) != 48910 {
				t.Fatalf("prop 7: mdef delta=%d", a.MagicDefense-b.MagicDefense)
			}
		}},
		{1008, 8, 3522, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if math.Abs((a.FinalHit-b.FinalHit)-35.22) > 1e-6 || ae.Get(stats.PropAccuracy)-be.Get(stats.PropAccuracy) != 35 {
				t.Fatalf("prop 8: hit=%.4f eff=%d", a.FinalHit-b.FinalHit, ae.Get(stats.PropAccuracy)-be.Get(stats.PropAccuracy))
			}
		}},
		{1009, 9, 2348, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if math.Abs((a.FinalDodge-b.FinalDodge)-23.48) > 1e-6 || ae.Get(stats.PropDodge)-be.Get(stats.PropDodge) != 23 {
				t.Fatalf("prop 9: dodge=%.4f eff=%d", a.FinalDodge-b.FinalDodge, ae.Get(stats.PropDodge)-be.Get(stats.PropDodge))
			}
		}},
		{1010, 10, 1957, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalCounter-19.57) > 1e-6 || ae.Get(stats.PropCounter) != 196 {
				t.Fatalf("prop 10: counter=%.4f eff=%d", a.FinalCounter, ae.Get(stats.PropCounter))
			}
		}},
		{1011, 11, 4700, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, be, ae stats.EffectiveStats) {
			if a.Speed-b.Speed != 47 || ae.Get(stats.PropSpeed)-be.Get(stats.PropSpeed) != 47 {
				t.Fatalf("prop 11: speed delta=%d", a.Speed-b.Speed)
			}
		}},
		{1012, 12, 1000, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalCombo-10.0) > 1e-6 || ae.Get(stats.PropCombo) != 100 {
				t.Fatalf("prop 12: combo=%.4f eff=%d", a.FinalCombo, ae.Get(stats.PropCombo))
			}
		}},
		{1013, 13, 1174, 0, func(t *testing.T, b, a *domainchar.Character, v map[string]interface{}, be, ae stats.EffectiveStats) {
			if math.Abs((a.FinalCritical-b.FinalCritical)-11.74) > 1e-6 || ae.Get(stats.PropCritRate)-be.Get(stats.PropCritRate) != 117 {
				t.Fatalf("prop 13: crit=%.4f view=%v eff=%d", a.FinalCritical-b.FinalCritical, v["finalCritical"], ae.Get(stats.PropCritRate)-be.Get(stats.PropCritRate))
			}
		}},
		{1014, 14, 489, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalDefy-4.89) > 1e-6 || ae.Get(stats.PropDefy) != 49 {
				t.Fatalf("prop 14: defy=%.4f eff=%d", a.FinalDefy, ae.Get(stats.PropDefy))
			}
		}},
		{1015, 31, 1174, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalResiCritical-11.74) > 1e-6 || ae.Get(stats.PropResistCrit) != 117 {
				t.Fatalf("prop 31: resiCrit=%.4f eff=%d", a.FinalResiCritical, ae.Get(stats.PropResistCrit))
			}
		}},
		{1016, 32, 1174, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalDebuffSuccRate-11.74) > 1e-6 || ae.Get(stats.PropDebuffHit) != 117 {
				t.Fatalf("prop 32: debuffHit=%.4f eff=%d", a.FinalDebuffSuccRate, ae.Get(stats.PropDebuffHit))
			}
		}},
		{1017, 34, 1174, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalRebornRate-11.74) > 1e-6 || ae.Get(stats.PropDeathImmune) != 117 {
				t.Fatalf("prop 34: reborn=%.4f eff=%d", a.FinalRebornRate, ae.Get(stats.PropDeathImmune))
			}
		}},
		{1018, 58, 1174, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalDebuffResiRate-11.74) > 1e-6 || ae.Get(stats.PropResistDebuff) != 117 {
				t.Fatalf("prop 58: debuffResi=%.4f eff=%d", a.FinalDebuffResiRate, ae.Get(stats.PropResistDebuff))
			}
		}},
		{1019, 59, 1174, 1, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalPraDef-11.74) > 1e-6 || ae.Get(stats.PropFinalPhysDmgDown) != 117 {
				t.Fatalf("prop 59: praDef=%.4f eff=%d", a.FinalPraDef, ae.Get(stats.PropFinalPhysDmgDown))
			}
		}},
		{1020, 60, 1174, 1, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalPraMagDef-11.74) > 1e-6 || ae.Get(stats.PropFinalMagDmgDown) != 117 {
				t.Fatalf("prop 60: praMagDef=%.4f eff=%d", a.FinalPraMagDef, ae.Get(stats.PropFinalMagDmgDown))
			}
		}},
		{1021, 61, 490, 0, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalResiDefy-4.90) > 1e-6 || ae.Get(stats.PropResistDefy) != 49 {
				t.Fatalf("prop 61: resiDefy=%.4f eff=%d", a.FinalResiDefy, ae.Get(stats.PropResistDefy))
			}
		}},
		{1022, 62, 1336, 1, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalEnhPhyHurt-13.36) > 1e-6 || ae.Get(stats.PropFinalPhysDmgUp) != 1134 {
				t.Fatalf("prop 62: enhPhy=%.4f eff=%d", a.FinalEnhPhyHurt, ae.Get(stats.PropFinalPhysDmgUp))
			}
		}},
		{1023, 63, 1336, 1, func(t *testing.T, b, a *domainchar.Character, _ map[string]interface{}, _, ae stats.EffectiveStats) {
			if math.Abs(a.FinalEnhMagicHurt-13.36) > 1e-6 || ae.Get(stats.PropFinalMagDmgUp) != 1134 {
				t.Fatalf("prop 63: enhMag=%.4f eff=%d", a.FinalEnhMagicHurt, ae.Get(stats.PropFinalMagDmgUp))
			}
		}},
	}

	rawRows := make([]json.RawMessage, 0, len(cases))
	for _, c := range cases {
		raw, _ := json.Marshal(models.MedalTemplate{
			ID:       c.id,
			Sid:      2001,
			BasicTid: float64(c.id),
			Level:    1,
			PropType: float64(c.propType),
			PropVal:  c.propVal,
			Preflag:  c.preflag,
		})
		rawRows = append(rawRows, raw)
	}
	if err := mgr.GetCache().LoadTable(models.TableMedal, rawRows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}

	for _, c := range cases {
		repo := &c2MedalRepo{states: []*domainfeature.CharacterFeatureState{{
			CharacterID: 1,
			FeatureKey:  domainfeature.FeatureMedal,
			State: map[string]interface{}{
				"bag": map[string]interface{}{
					"2001": map[string]interface{}{"i": 2001, "t": int(c.id), "n": 1},
				},
			},
		}}}
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(mgr)
		bonuses := svc.AggregateCharacterStatBonuses(context.Background(), 1)

		base := &domainchar.Character{ID: 1, Level: 100, Strength: 100, Agility: 100, Stamina: 100, Intelligence: 100, Spirit: 100, CriticalDmg: 150}
		base.RecalculateStats()
		app := base.Clone()
		app.RecalculateStats()
		app.ApplyEquipmentBonuses(bonuses)
		view := domainchar.BuildViewPropertiesWithEquipment(base, bonuses)
		c.check(t, base, app, view, base.Effective(), app.Effective())
	}
}

func TestFix118C2_PetAllPropsSheetAndBattle(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	cases := []struct {
		id       int64
		propType int
		propVal  float64
		preflag  float64
		sheetKey string
		effProp  stats.PropID
		wantVal  float64
		wantEff  int64
	}{
		{2001, 1, 69300, 0, "finalHp", stats.PropHP, 693, 693},
		{2002, 2, 4600, 0, "finalMp", stats.PropMP, 46, 46},
		{2003, 4, 17300, 0, "finalAttack", stats.PropPhysAtk, 173, 173},
		{2004, 5, 13900, 0, "finalMAttack", stats.PropMagAtk, 139, 139},
		{2005, 6, 55400, 0, "finalDefence", stats.PropPhysDef, 554, 554},
		{2006, 7, 55400, 0, "finalMDefence", stats.PropMagDef, 554, 554},
		{2007, 8, 2347, 0, "finalHit", stats.PropAccuracy, 23.47, 23},
		{2008, 9, 2347, 0, "finalDodge", stats.PropDodge, 23.47, 23},
		{2009, 10, 2000, 0, "finalCounter", stats.PropCounter, 20.0, 200},
		{2010, 11, 6900, 0, "finalSpeed", stats.PropSpeed, 69, 69},
		{2011, 12, 1000, 0, "finalCombo", stats.PropCombo, 10.0, 100},
		{2012, 13, 1173, 0, "finalCritical", stats.PropCritRate, 11.73, 117},
		{2013, 14, 489, 0, "finalDefy", stats.PropDefy, 4.89, 49},
		{2014, 31, 1173, 0, "finalResiCritical", stats.PropResistCrit, 11.73, 117},
		{2015, 32, 1173, 0, "finalDebuffSuccRate", stats.PropDebuffHit, 11.73, 117},
		{2016, 34, 1173, 0, "finalRebornRate", stats.PropDeathImmune, 11.73, 117},
		{2017, 58, 1173, 0, "finalDebuffResiRate", stats.PropResistDebuff, 11.73, 117},
		{2018, 59, 1200, 1, "finalPraDef", stats.PropFinalPhysDmgDown, 12.0, 120},
		{2019, 60, 1200, 1, "finalPraMagDef", stats.PropFinalMagDmgDown, 12.0, 120},
		{2020, 61, 490, 0, "finalResiDefy", stats.PropResistDefy, 4.90, 49},
		{2021, 62, 1336, 1, "finalEnhPhyHurt", stats.PropFinalPhysDmgUp, 13.36, 134},
		{2022, 63, 1336, 1, "finalEnhMagicHurt", stats.PropFinalMagDmgUp, 13.36, 134},
	}

	rawRows := make([]json.RawMessage, 0, len(cases))
	for _, c := range cases {
		raw, _ := json.Marshal(models.MedalTemplate{
			ID:       c.id,
			Sid:      1001,
			BasicTid: float64(c.id),
			Level:    1,
			PropType: float64(c.propType),
			PropVal:  c.propVal,
			Preflag:  c.preflag,
		})
		rawRows = append(rawRows, raw)
	}
	if err := mgr.GetCache().LoadTable(models.TableMedal, rawRows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}

	for _, c := range cases {
		repo := &c2MedalRepo{states: []*domainfeature.CharacterFeatureState{{
			CharacterID: 1,
			FeatureKey:  domainfeature.FeatureMedal,
			State: map[string]interface{}{
				"bag": map[string]interface{}{
					"1001": map[string]interface{}{"i": 1001, "t": int(c.id), "n": 1},
				},
			},
		}}}
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(mgr)

		base := makeC2Pet(domainpet.PetStateBattle)
		p := makeC2Pet(domainpet.PetStateBattle)
		bonuses := svc.AggregateCharacterPetBonuses(context.Background(), 1, p)
		p.SetEquipmentBonuses(bonuses)
		p.RecalculateStats()

		baseProps := base.ToDTO()["data"].(map[string]interface{})["property"].(map[string]interface{})
		gotProps := p.ToDTO()["data"].(map[string]interface{})["property"].(map[string]interface{})
		baseSheet, _ := floatValue(baseProps[c.sheetKey])
		gotSheet, _ := floatValue(gotProps[c.sheetKey])
		if math.Abs((gotSheet-baseSheet)-c.wantVal) > 1e-6 {
			t.Fatalf("pet prop %d (%s): sheet delta=%.4f want %.4f", c.propType, c.sheetKey, gotSheet-baseSheet, c.wantVal)
		}
		pEff := p.Effective()
		bEff := base.Effective()
		effDelta := pEff.Get(c.effProp) - bEff.Get(c.effProp)
		if effDelta != c.wantEff {
			t.Fatalf("pet prop %d (eff %d): delta=%d want %d", c.propType, c.effProp, effDelta, c.wantEff)
		}
	}
}
