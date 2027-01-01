// FIX_69: every orange Lv1 rune reaches the battle participant with its decimals, for the character and for the pet.
package combat

import (
	"context"
	"fmt"
	"math"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix69Sheet map[int]float64

func fix69SheetOf(p *domaincombat.Participant) fix69Sheet {
	return fix69Sheet{
		1: float64(p.MaxHP), 4: float64(p.Attack), 5: float64(p.MagicAttack), 6: float64(p.Defense), 7: float64(p.MagicDefense),
		11: float64(p.Speed), 8: float64(p.Hit) + p.HitFraction, 9: float64(p.Dodge) + p.DodgeFraction, 13: p.CriticalPct,
		31: p.ResiCriticalPct, 14: p.PraDefPct, 61: p.ResiDefyPct, 32: p.DebuffAccuracyPct, 58: p.DebuffResistPct,
		62: p.EnhPhyHurtPct, 59: p.FinalCutPhyPct, 63: p.EnhMagicHurtPct, 60: p.FinalCutMagPct, 34: p.RebornPct,
		-14: p.PraMagDefPct, -15: float64(p.ReduceHurt1) + p.Reduce1Fraction, -16: float64(p.ReduceHurt2) + p.Reduce2Fraction,
	}
}

func TestFIX69_EveryRuneReachesTheParticipant(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	data := memrepo.DecoGameData(t)
	features := memrepo.NewStatFeatures()
	bonuses := appstatfeature.NewService(features, log)
	bonuses.SetGameDataManager(data)
	items := appitem.NewService(memrepo.NewItems(), log)
	items.SetCharacterBonusProvider(bonuses)
	pets := memrepo.NewPets(&domainpet.Pet{ID: 1, CharacterID: 1, Level: 50, GrowRate: 1, Life: 10000, CurrentHP: 100, Property: map[string]interface{}{"state": 1}})
	provider := apppet.NewService(pets, log)
	provider.SetGameDataManager(data)
	provider.SetFeatureBonusProvider(bonuses)
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 50, CurrentHP: 100})
	svc := NewService(nil, nil, nil, chars, nil, pets, log)
	svc.SetEquipmentStatsProvider(items)
	svc.SetBattlePetProvider(provider)

	sheets := func(runes map[string]interface{}) (fix69Sheet, fix69Sheet) {
		t.Helper()
		if err := features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: 1, FeatureKey: domainfeature.FeatureDecoHole,
			State: map[string]interface{}{"positions": map[string]interface{}{"2": runes}},
		}); err != nil {
			t.Fatal(err)
		}
		char, err := svc.buildPlayerParticipant(ctx, 1, 10)
		if err != nil {
			t.Fatal(err)
		}
		pet, err := svc.getBattlePet(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return fix69SheetOf(char), fix69SheetOf(svc.buildPetParticipantFromPet(context.Background(), pet, 1, 15))
	}
	baseChar, basePet := sheets(map[string]interface{}{})
	expect := func(t *testing.T, name string, got, base fix69Sheet, prop int, by float64) {
		t.Helper()
		for key := range base {
			want := 0.0
			if key == prop || key == -prop && prop == 14 {
				want = by
			}
			if diff := got[key] - base[key]; math.Abs(diff-want) > 1e-6 {
				t.Errorf("%s: prop %d moved by %v, want %v", name, key, diff, want)
			}
		}
	}
	lv1 := map[int]float64{1: 1500, 4: 375, 5: 300, 6: 1200, 7: 1200, 11: 150, 8: 0.6, 9: 0.6, 13: 0.3, 31: 0.3, 14: 0.25, 61: 0.25,
		32: 0.3, 58: 0.3, 62: 0.5, 59: 0.5, 63: 0.5, 60: 0.5, 34: 0.5}
	for i, prop := range []int{1, 4, 5, 6, 7, 11, 8, 9, 13, 31, 14, 61, 32, 58, 62, 59, 63, 60, 34} {
		t.Run(fmt.Sprintf("prop %d", prop), func(t *testing.T) {
			char, pet := sheets(map[string]interface{}{"r1": 31 + 40*i})
			expect(t, "character rune on character", char, baseChar, prop, lv1[prop])
			expect(t, "character rune on pet", pet, basePet, prop, 0)
			char, pet = sheets(map[string]interface{}{"r2": 791 + 40*i})
			expect(t, "pet rune on character", char, baseChar, prop, 0)
			expect(t, "pet rune on pet", pet, basePet, prop, lv1[prop])
		})
	}
	full := map[string]interface{}{}
	for hole := 2; hole <= 16; hole += 2 {
		full[fmt.Sprintf("r%d", hole)] = 1311
	}
	char, pet := sheets(full)
	expect(t, "eight pet runes on character", char, baseChar, 58, 0)
	expect(t, "eight pet runes on pet", pet, basePet, 58, 2.4)
}
