// FIX_35 unit tests for Pet Guard 1-based lvData, exact PET_GUARD_MAX_PROP formula, and combat Effective() parity.
package pet

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func loadPetGuardTestGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	var rows []json.RawMessage
	makeRow := func(id int64, sid, lev int, p1, p2, p3, p4 int, v1, v2, v3, v4 float64, num, gold int) {
		b, _ := json.Marshal(models.PetGuardTemplate{
			ID: id, Sid: float64(sid), Lev: float64(lev),
			Prop1: float64(p1), PropVal1: v1,
			Prop2: float64(p2), PropVal2: v2,
			Prop3: float64(p3), PropVal3: v3,
			Prop4: float64(p4), PropVal4: v4,
			Num: float64(num), Gold: float64(gold),
		})
		rows = append(rows, b)
	}
	makeRow(1, 1, 1, 6, 7, 59, 60, 0, 0, 0, 0, 120, 120)
	makeRow(30, 1, 30, 6, 7, 59, 60, 298850000, 298850000, 600, 600, 0, 0)
	makeRow(31, 2, 1, 1, 11, 31, 61, 0, 0, 0, 0, 355, 355)
	makeRow(60, 2, 30, 1, 11, 31, 61, 426850000, 64000000, 107000, 43000, 0, 0)
	makeRow(61, 3, 1, 4, 5, 62, 63, 0, 0, 0, 0, 262, 262)
	makeRow(90, 3, 30, 4, 5, 62, 63, 106850000, 85530000, 600, 600, 0, 0)
	makeRow(91, 4, 1, 71, 14, 72, 13, 0, 0, 0, 0, 497, 497)
	makeRow(120, 4, 30, 71, 14, 72, 13, 2700, 43000, 127000, 107000, 0, 0)
	if err := gd.GetCache().LoadTable(models.TablePetGuard, rows); err != nil {
		t.Fatalf("LoadTable pet_guard: %v", err)
	}
	return gd
}

func TestPetGuard_LegacyZeroLvDataNormalizesToOneBased(t *testing.T) {
	c := &character.Character{
		ID: 1,
		PetGuardData: map[string]interface{}{
			"lvData":  map[string]interface{}{"0": 0, "1": 0, "2": 0, "3": 0, "4": 0},
			"petData": map[string]interface{}{},
		},
	}
	payload := NormalizePetGuardPayload(c)
	lvData := payload["lvData"].(map[string]interface{})
	for _, k := range []string{"0", "1", "2", "3", "4"} {
		if lvData[k] != 1 {
			t.Fatalf("lvData[%s] = %v, want 1", k, lvData[k])
		}
	}
}

func TestPetGuard_ExactMaxPropFormulaAndCombatEffective(t *testing.T) {
	ctx := context.Background()
	gd := loadPetGuardTestGameData(t)

	petData := map[string]interface{}{
		"0":  int64(100),
		"1":  int64(101),
		"11": int64(111), "12": int64(112), "13": int64(113), "14": int64(114), "15": int64(115),
		"4":  int64(104),
		"41": int64(141), "42": int64(142), "43": int64(143), "44": int64(144), "45": int64(145),
	}
	char := &character.Character{
		ID: 5,
		PetGuardData: map[string]interface{}{
			"lvData":  map[string]interface{}{"0": 5, "1": 30, "2": 1, "3": 1, "4": 30},
			"petData": petData,
		},
	}

	makeOrangePet := func(id int64) *domainpet.Pet {
		return &domainpet.Pet{
			ID:          id,
			CharacterID: 5,
			TemplateID:  1,
			Name:        "OrangeGuard",
			Level:       60,
			GrowRate:    2.6,
			Life:        10000,
			Property:    map[string]interface{}{},
			CreatureData: map[string]interface{}{
				"classIds": "10",
				"useLv":    "50",
			},
		}
	}
	pets := map[int64]*domainpet.Pet{
		100: makeOrangePet(100),
		101: makeOrangePet(101),
		111: makeOrangePet(111), 112: makeOrangePet(112), 113: makeOrangePet(113), 114: makeOrangePet(114), 115: makeOrangePet(115),
		104: makeOrangePet(104),
		141: makeOrangePet(141), 142: makeOrangePet(142), 143: makeOrangePet(143), 144: makeOrangePet(144), 145: makeOrangePet(145),
	}

	charRepo := &petGuardCharacterRepo{characters: map[int64]*character.Character{5: char}}
	petRepo := &petGuardPetRepo{pets: pets}
	svc := NewService(petRepo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(gd)

	p0 := pets[100]
	svc.EnrichPet(ctx, p0)
	if got := p0.Property["finalDefence"].(int); got < 58836 {
		t.Fatalf("slot 0 finalDefence = %d, want >= 58836 (max guard grid 1)", got)
	}
	if got := p0.Property["finalReduceHurt1"].(float64); math.Abs(got-11.8125) > 0.001 {
		t.Fatalf("slot 0 finalReduceHurt1 = %v, want 11.8125", got)
	}
	if got := p0.Property["finalCriticalDamage"].(float64); math.Abs(got-53.15625) > 0.001 {
		t.Fatalf("slot 0 finalCriticalDamage = %v, want ~53.15625", got)
	}
	if got := p0.Property["finalDefy"].(float64); math.Abs(got-8.465625) > 0.001 {
		t.Fatalf("slot 0 finalDefy = %v, want ~8.465625", got)
	}
	es := p0.Effective()
	if got := es.Get(stats.PropDefy); got < 84 || got > 85 {
		t.Fatalf("Effective PropDefy = %d, want ~85 (8.4656*10)", got)
	}
	if got := es.Get(stats.PropCritDmgBonus); got < 531 || got > 532 {
		t.Fatalf("Effective PropCritDmgBonus = %d, want ~532 (53.15625*10)", got)
	}

	p1 := pets[101]
	svc.EnrichPet(ctx, p1)
	if got := p1.Property["finalReduceHurt1"].(float64); math.Abs(got-9.0) > 0.001 {
		t.Fatalf("slot 1 finalReduceHurt1 = %v, want 9.0 (6%% * 1.5)", got)
	}

	p11 := pets[111]
	svc.EnrichPet(ctx, p11)
	if got := p11.Property["finalReduceHurt1"]; got != 0 {
		t.Fatalf("inner slot 11 must not receive guard stats, got %v", got)
	}
}
