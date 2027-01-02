// FIX_118 B2/B3 integration tests verifying character/pet fractional accumulation, sheet == Participant == Effective, and integer regression.
package combat

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/skill"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix118CharBonusStub struct {
	b domainchar.EquipmentStatBonuses
}

func (f fix118CharBonusStub) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	return f.b
}
func (f fix118CharBonusStub) GetBattleEquipmentInfo(context.Context, int64, int) (int64, int) {
	return 0, 0
}

type fix118FeatureRepoStub struct {
	states []*domainfeature.CharacterFeatureState
}

func (r fix118FeatureRepoStub) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r fix118FeatureRepoStub) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r fix118FeatureRepoStub) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r fix118FeatureRepoStub) UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error {
	return nil
}
func (r fix118FeatureRepoStub) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r fix118FeatureRepoStub) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r fix118FeatureRepoStub) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type fix118EmptyBattleRepo struct{}

func (fix118EmptyBattleRepo) GetByID(string) (*domaincombat.Battle, error)          { return nil, nil }
func (fix118EmptyBattleRepo) GetByParticipant(string) (*domaincombat.Battle, error) { return nil, nil }
func (fix118EmptyBattleRepo) Store(*domaincombat.Battle) error                      { return nil }
func (fix118EmptyBattleRepo) Remove(string) error                                   { return nil }
func (fix118EmptyBattleRepo) GetAllActive() []*domaincombat.Battle                  { return nil }

func TestFix118B_CharacterSheetEqualsParticipantEqualsEffective(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	rawMystre, err := json.Marshal([]models.MystreTemplate{
		{ID: 901, Kind: 1, Per: 1, PropType: 4, PropNum: 10},
		{ID: 902, Kind: 1, Per: 1, PropType: 1, PropNum: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(rawMystre, &rows); err != nil {
		t.Fatal(err)
	}
	if err := gd.GetCache().LoadTable(models.TableMystre, rows); err != nil {
		t.Fatalf("load mystre: %v", err)
	}

	sfSvc := appstatfeature.NewService(fix118FeatureRepoStub{
		states: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 1,
				FeatureKey:  domainfeature.FeatureMysteryTreasure,
				State: map[string]interface{}{
					"mysBook": map[string]interface{}{
						"1": map[string]interface{}{"901": 1, "902": 1},
					},
				},
			},
			{
				CharacterID: 1,
				FeatureKey:  domainfeature.FeaturePraBuff,
				State:       map[string]interface{}{"peoAttack": 3},
			},
		},
	}, zap.NewNop())
	sfSvc.SetGameDataManager(gd)

	b := sfSvc.AggregateCharacterStatBonuses(context.Background(), 1)
	if b.Percent[domainchar.PropAttack] != 10 || b.Percent[domainchar.PropMaxHP] != 20 {
		t.Fatalf("mys_rune_bonus per=1 mapped wrong: Percent=%v", b.Percent)
	}
	if b.Percent[4] != 0 || b.Percent[1] != 0 {
		t.Fatalf("mys_rune_bonus per=1 leaked raw prop IDs: Percent=%v", b.Percent)
	}
	if math.Abs(b.PercentFloat[domainchar.PropAttack]-0.36) > 1e-6 {
		t.Fatalf("prabuff peoAttack lv3 frac = %v, want 0.36", b.PercentFloat[domainchar.PropAttack])
	}

	for i := 0; i < 5; i++ {
		b.AddFlatFloat(domainchar.PropCombo, 0.25)
		b.AddFlatFloat(domainchar.PropCounter, 0.35)
		b.AddFloat(domainchar.PropCriticalDamage, 0.15)
		b.AddFlatFloat(domainchar.PropAttack, 0.4)
	}

	char := &domainchar.Character{
		ID: 1, Name: "Tester", Level: 50, Strength: 40, Stamina: 40, Agility: 20, Intelligence: 20, Spirit: 20,
		CriticalDmg: 150,
	}
	char.RecalculateStats()
	char.CurrentHP = char.MaxHP
	baseAttack := char.Attack

	view := domainchar.BuildViewPropertiesWithEquipment(char, b)
	applied := char.Clone()
	applied.ApplyEquipmentBonuses(b)
	eff := applied.Effective()

	if math.Abs(applied.FinalCombo-1.25) > 1e-6 || math.Abs(applied.FinalCounter-1.75) > 1e-6 || math.Abs(applied.FinalCriticalDamage-0.75) > 1e-6 {
		t.Fatalf("sheet decimals lost: combo=%v counter=%v critDmg=%v", applied.FinalCombo, applied.FinalCounter, applied.FinalCriticalDamage)
	}
	if view["finalCombo"] != applied.FinalCombo || view["finalCounter"] != applied.FinalCounter || view["finalCriticalDamage"] != applied.FinalCriticalDamage {
		t.Fatalf("view props mismatch: combo=%v counter=%v critDmg=%v", view["finalCombo"], view["finalCounter"], view["finalCriticalDamage"])
	}
	wantAtk := int(math.Round(float64(baseAttack+2) * (1.0 + 10.36/100.0)))
	if applied.Attack != wantAtk {
		t.Fatalf("attack = %d, want %d (base=%d + 2.0 flat, +10.36%%)", applied.Attack, wantAtk, baseAttack)
	}
	if eff.Get(stats.PropCombo) != 13 || eff.Get(stats.PropCounter) != 18 || eff.Get(stats.PropCritDmgBonus) != 8 {
		t.Fatalf("effective rounded mismatch: combo=%d counter=%d critDmg=%d", eff.Get(stats.PropCombo), eff.Get(stats.PropCounter), eff.Get(stats.PropCritDmgBonus))
	}

	combatSvc := NewService(fix118EmptyBattleRepo{}, nil, nil, memrepo.NewCharacters(char), nil, mapPetRepo{}, zap.NewNop())
	combatSvc.SetEquipmentStatsProvider(fix118CharBonusStub{b: b})

	battle, err := combatSvc.StartPVEBattleWithTemplate(context.Background(), 1, 1, 0, NPCTemplateData{ID: 1, Name: "Dummy", Level: 1, Life: 1000}, true)
	if err != nil {
		t.Fatalf("StartPVEBattleWithTemplate failed: %v", err)
	}
	p := battle.GetParticipant("1")
	if p == nil {
		t.Fatal("missing player participant")
	}
	if math.Abs((float64(p.Combo)+p.ComboFraction)-applied.FinalCombo) > 1e-6 {
		t.Fatalf("participant combo %d+%v != sheet %v", p.Combo, p.ComboFraction, applied.FinalCombo)
	}
	if math.Abs((float64(p.Counter)+p.CounterFraction)-applied.FinalCounter) > 1e-6 {
		t.Fatalf("participant counter %d+%v != sheet %v", p.Counter, p.CounterFraction, applied.FinalCounter)
	}
	if math.Abs((float64(p.CriticalDmg)+p.CriticalDmgFraction)-(150.0+applied.FinalCriticalDamage)) > 1e-6 {
		t.Fatalf("participant critDmg %d+%v != %v", p.CriticalDmg, p.CriticalDmgFraction, 150.0+applied.FinalCriticalDamage)
	}
}

func TestFix118B_PetParticipantFractionalAndCritOver150(t *testing.T) {
	b := domainpet.NewEquipmentStatBonuses()
	for i := 0; i < 5; i++ {
		b.AddFlatFloat(4, 0.4)
		b.AddFeatureFloat(12, 0.25)
		b.AddFeatureFloat(10, 0.35)
	}
	b.AddFeatureFloat(71, 160.5)

	base := &domainpet.Pet{ID: 1, CharacterID: 1, Level: 10, GrowRate: 1.0, Property: map[string]interface{}{}}
	base.RecalculateStats()
	pet := base.Clone()
	pet.SetEquipmentBonuses(b)
	pet.RecalculateStats()

	if pet.GetCombatStats()["attack"]-base.GetCombatStats()["attack"] != 2 {
		t.Fatalf("pet attack delta = %d, want 2 from 5 x 0.4", pet.GetCombatStats()["attack"]-base.GetCombatStats()["attack"])
	}
	eff := pet.Effective()
	if eff.Get(stats.PropCritDmgBonus) != 1605 || eff.Get(stats.PropCombo) != 13 || eff.Get(stats.PropCounter) != 18 {
		t.Fatalf("pet Effective mismatch: critDmg=%d combo=%d counter=%d", eff.Get(stats.PropCritDmgBonus), eff.Get(stats.PropCombo), eff.Get(stats.PropCounter))
	}

	svc := NewService(fix118EmptyBattleRepo{}, nil, nil, nil, nil, mapPetRepo{}, zap.NewNop())
	p := svc.buildPetParticipantFromPet(context.Background(), pet, 1, 15)
	if math.Abs((float64(p.Combo)+p.ComboFraction)-1.25) > 1e-6 {
		t.Fatalf("pet participant combo %d+%v != 1.25", p.Combo, p.ComboFraction)
	}
	if math.Abs((float64(p.Counter)+p.CounterFraction)-1.75) > 1e-6 {
		t.Fatalf("pet participant counter %d+%v != 1.75", p.Counter, p.CounterFraction)
	}
	if math.Abs((float64(p.CriticalDmg)+p.CriticalDmgFraction)-310.5) > 1e-6 {
		t.Fatalf("pet participant critDmg %d+%v != 310.5 (150 + 160.5)", p.CriticalDmg, p.CriticalDmgFraction)
	}
}

func TestFix118B_CombatCritMultiplierFractionsAndHighBonus(t *testing.T) {
	defender := &domaincombat.Participant{Level: 50, MaxHP: 100000, CurrentHP: 100000}
	sk := &skill.SkillTemplate{ID: 1, SkillType: skill.SkillTypePhysical, TargetType: skill.TargetTypeSingle, Multiplier: 1.0}
	baseAttacker := &domaincombat.Participant{
		Level: 50, Attack: 1000, Critical: 100, CriticalPct: 100,
		CriticalDmg: 150, CriticalDmgFraction: 0,
	}
	highAttacker := &domaincombat.Participant{
		Level: 50, Attack: 1000, Critical: 100, CriticalPct: 100,
		CriticalDmg: 150 + 160, CriticalDmgFraction: 0.5,
	}
	baseSum, baseN := 0, 0
	highSum, highN := 0, 0
	for baseN < 400 || highN < 400 {
		if baseN < 400 {
			if r := domaincombat.CalculateDamage(baseAttacker, defender, sk); r.IsCritical {
				baseSum += r.Damage
				baseN++
			}
		}
		if highN < 400 {
			if r := domaincombat.CalculateDamage(highAttacker, defender, sk); r.IsCritical {
				highSum += r.Damage
				highN++
			}
		}
	}
	ratio := (float64(highSum) / float64(highN)) / (float64(baseSum) / float64(baseN))
	wantRatio := 2.605
	if math.Abs(ratio-wantRatio) > 0.08 {
		t.Fatalf("crit dmg ratio for bonus 160.5 = %.3f, want ~%.3f", ratio, wantRatio)
	}
}

func TestFix118B_IntegerOnlyCharacterDTOTypePreserved(t *testing.T) {
	ch := &domainchar.Character{Level: 10, Strength: 10, Stamina: 10, CriticalDmg: 150}
	ch.RecalculateStats()
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFlat(domainchar.PropCombo, 5)
	b.AddFlat(domainchar.PropCounter, 3)
	ch.ApplyEquipmentBonuses(b)
	dto := ch.ToDTO()
	if v, ok := dto["finalCombo"].(int); !ok || v != 5 {
		t.Fatalf("finalCombo DTO = %#v, want int(5)", dto["finalCombo"])
	}
	if v, ok := dto["finalCounter"].(int); !ok || v != 3 {
		t.Fatalf("finalCounter DTO = %#v, want int(3)", dto["finalCounter"])
	}
}
