// FIX_118 Track B Round 2 F2 tests exercising pet fractional stat sources via real production functions.
package combat

import (
	"context"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func assertF2PetAligned(t *testing.T, name string, pet *domainpet.Pet, check func(t *testing.T, pet *domainpet.Pet, p *domaincombat.Participant, eff stats.EffectiveStats)) {
	t.Helper()
	svc := NewService(fix118EmptyBattleRepo{}, nil, nil, nil, nil, mapPetRepo{}, zap.NewNop())
	p := svc.buildPetParticipantFromPet(context.Background(), pet, 1, 15)
	if p == nil {
		t.Fatalf("%s: nil pet participant", name)
	}
	check(t, pet, p, pet.Effective())
}

func TestFix118B_R2_PetSourcesPerSourceMatrix(t *testing.T) {
	t.Run("pet_soul_and_guard_via_EnrichPet", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TablePetSoul, []models.PetSoulTemplate{
			{ID: 1, PropType: 4, PropVal: 0.6},
			{ID: 2, PropType: 13, PropVal: 1.35},
			{ID: 3, PropType: 71, PropVal: 155.5},
		})
		loadF2Table(t, gd, models.TablePetGuard, []models.PetGuardTemplate{
			{ID: 1, Lev: 1, Prop1: 13, PropVal1: 2500, Prop2: 14, PropVal2: 3500},
		})
		ch := &domainchar.Character{
			ID: 1, Name: "Master",
			PetGuardData: map[string]interface{}{
				"petData": map[string]interface{}{"0": float64(50)},
				"levData": map[string]interface{}{"1": float64(1)},
			},
		}
		pet := &domainpet.Pet{
			ID: 50, CharacterID: 1, Level: 10, GrowRate: 1.0,
			Property: map[string]interface{}{},
			SoulInfo: map[string]interface{}{
				"data": map[string]interface{}{
					"0": map[string]interface{}{"sid": float64(1)},
					"1": map[string]interface{}{"sid": float64(2)},
					"2": map[string]interface{}{"sid": float64(3)},
				},
			},
		}
		petBase := pet.Clone()
		petBase.SoulInfo = nil
		petBase.RecalculateStats()
		baseAtk := petBase.GetCombatStats()["attack"]

		petSvc := apppet.NewService(mapPetRepo{byOwner: map[int64]*domainpet.Pet{1: pet}}, zap.NewNop())
		petSvc.SetCharacterRepository(memrepo.NewCharacters(ch))
		petSvc.SetGameDataManager(gd)
		petSvc.EnrichPet(context.Background(), pet)

		assertF2PetAligned(t, "pet_soul_and_guard", pet, func(t *testing.T, pet *domainpet.Pet, p *domaincombat.Participant, eff stats.EffectiveStats) {
			if got := pet.GetCombatStats()["attack"] - baseAtk; got != 1 {
				t.Errorf("attack delta = %d, want 1 (0.6 rounded once)", got)
			}
			assertClose(t, "participant CriticalPct", p.CriticalPct, 1.35)
			assertClose(t, "participant CritDmg", float64(p.CriticalDmg)+p.CriticalDmgFraction, 305.5)
			if eff.Get(stats.PropCritDmgBonus) != 1555 {
				t.Errorf("eff PropCritDmgBonus = %d, want 1555", eff.Get(stats.PropCritDmgBonus))
			}
		})
	})

	t.Run("pet_prs", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TablePrsTree, []models.PrsTreeTemplate{
			{ID: 1, Level: 1, NextID: 2, PT1: 4, PN1: 0.4, PT2: 13, PN2: 65, PT3: 14, PN3: 85},
			{ID: 2, Level: 2, NextID: 3, PT1: 4, PN1: 0.4},
		})
		states := []*domainfeature.CharacterFeatureState{
			{CharacterID: 1, FeatureKey: domainfeature.FeaturePRS, State: map[string]interface{}{"tid": "2"}},
		}
		sfSvc := appstatfeature.NewService(&f2FeatureRepo{states: states}, zap.NewNop())
		sfSvc.SetGameDataManager(gd)
		b := sfSvc.AggregatePetPRSBonuses(context.Background(), 1)

		base := &domainpet.Pet{ID: 51, CharacterID: 1, Level: 10, GrowRate: 1.0, Property: map[string]interface{}{}}
		base.RecalculateStats()
		pet := base.Clone()
		pet.SetEquipmentBonuses(b)
		pet.RecalculateStats()

		assertF2PetAligned(t, "pet_prs", pet, func(t *testing.T, pet *domainpet.Pet, p *domaincombat.Participant, eff stats.EffectiveStats) {
			if got := pet.GetCombatStats()["attack"] - base.GetCombatStats()["attack"]; got != 1 {
				t.Errorf("prs attack delta = %d, want 1 (0.4 + 0.4 = 0.8 -> 1)", got)
			}
			assertClose(t, "prs participant CriticalPct", p.CriticalPct, 0.65)
			assertClose(t, "prs participant PraDefPct", p.PraDefPct, 0.85)
			if eff.Get(stats.PropCritRate) != 7 || eff.Get(stats.PropDefy) != 9 {
				t.Errorf("prs eff crit=%d defy=%d want 7/9", eff.Get(stats.PropCritRate), eff.Get(stats.PropDefy))
			}
		})
	})

	t.Run("pet_deco_and_feature_aggregate", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableDecoRune, []models.DecoRuneTemplate{
			{ID: 1, Kind: 2, PropType: 8, PropNum: 6000},
			{ID: 2, Kind: 2, PropType: 9, PropNum: 6000},
			{ID: 3, Kind: 2, PropType: 13, PropNum: 3000},
			{ID: 4, Kind: 2, PropType: 14, PropNum: 2500},
			{ID: 5, Kind: 2, PropType: 71, PropNum: 50},
		})
		loadF2Table(t, gd, models.TablePetStone, []models.PetStoneTemplate{
			{ID: 10, PropType: 4, PropNum: 0.6},
			{ID: 11, PropType: 12, PropNum: 0.35},
			{ID: 12, PropType: 10, PropNum: 0.45},
		})
		states := []*domainfeature.CharacterFeatureState{
			{CharacterID: 1, FeatureKey: domainfeature.FeatureDecoHole, State: map[string]interface{}{"1": map[string]interface{}{"r2": 1, "r4": 2, "r6": 3, "r8": 4, "r10": 5}}},
			{CharacterID: 1, FeatureKey: domainfeature.FeaturePetStoneInlay, State: map[string]interface{}{"9001": map[string]interface{}{"1": float64(10), "2": float64(11), "3": float64(12)}}},
		}
		sfSvc := appstatfeature.NewService(&f2FeatureRepo{states: states}, zap.NewNop())
		sfSvc.SetGameDataManager(gd)

		base := &domainpet.Pet{ID: 52, CharacterID: 1, Level: 10, GrowRate: 1.0, Property: map[string]interface{}{"state": 1, "equ1": int64(9001)}}
		base.RecalculateStats()
		b := sfSvc.AggregateCharacterPetBonuses(context.Background(), 1, base)
		pet := base.Clone()
		pet.SetEquipmentBonuses(b)
		pet.RecalculateStats()

		assertF2PetAligned(t, "pet_deco_and_features", pet, func(t *testing.T, pet *domainpet.Pet, p *domaincombat.Participant, eff stats.EffectiveStats) {
			if got := pet.GetCombatStats()["attack"] - base.GetCombatStats()["attack"]; got != 1 {
				t.Errorf("attack delta = %d, want 1", got)
			}
			assertClose(t, "participant HitFraction", p.HitFraction, 0.6)
			assertClose(t, "participant DodgeFraction", p.DodgeFraction, 0.6)
			assertClose(t, "participant CriticalPct", p.CriticalPct, 0.3)
			assertClose(t, "participant PraDefPct", p.PraDefPct, 0.25)
			assertClose(t, "participant Combo", float64(p.Combo)+p.ComboFraction, 0.35)
			assertClose(t, "participant Counter", float64(p.Counter)+p.CounterFraction, 0.45)
			assertClose(t, "participant CritDmg", float64(p.CriticalDmg)+p.CriticalDmgFraction, 150.5)
		})
	})
}
