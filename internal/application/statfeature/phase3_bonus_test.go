// Unit tests for Active Pet Handbook (active_pet) and Contract Pet (contract_pet) applying to Pet only.
package statfeature

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type phase3CharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *phase3CharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *phase3CharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *phase3CharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *phase3CharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *phase3CharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *phase3CharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *phase3CharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *phase3CharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *phase3CharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *phase3CharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *phase3CharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func loadPhase3StatFeatureGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	cache := mgr.GetCache()
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := cache.LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_CREATURE_HANDBOOK",
		`{"id":101,"name":"Slime","class_id":1,"prop_type":1,"prop_num":250,"percent_flag":0}`,
		`{"id":102,"name":"Dragon","class_id":2,"prop_type":4,"prop_num":10,"percent_flag":1}`,
	)
	load("TBL_PET_CONTRACT",
		`{"id":1,"prop1":1,"prop_num1":0.27,"extra_num1":0.13,"prop2":11,"prop_num2":0.13,"extra_num2":0.07,"prop3":4,"prop_num3":0.13,"extra_num3":0.07,"prop4":5,"prop_num4":0.13,"extra_num4":0.07}`,
		`{"id":3,"prop1":1,"prop_num1":5,"extra_num1":2,"prop2":11,"prop_num2":4,"extra_num2":1,"prop3":4,"prop_num3":6,"extra_num3":3,"prop4":5,"prop_num4":6,"extra_num4":3}`,
	)
	return mgr
}

func TestAggregateCharacterPetBonuses_ActiveAndContractPetOnly(t *testing.T) {
	mgr := loadPhase3StatFeatureGameData(t)
	repo := &testRepository{
		characterState: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeatureActivePet,
				State: map[string]interface{}{
					"101": map[string]interface{}{"actived": float64(1)},
					"102": map[string]interface{}{"actived": true},
					"103": map[string]interface{}{"actived": false},
				},
			},
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeatureContractPet,
				State: map[string]interface{}{
					"hp":      float64(3),
					"speed":   float64(3),
					"physics": float64(3),
					"magic":   float64(3),
				},
			},
		},
	}

	cNon5 := domainchar.NewCharacter(uuid.New(), "warrior", 1, 0)
	cNon5.ID = 7
	cNon5.ClassID = 1
	cClass5 := domainchar.NewCharacter(uuid.New(), "tamer", 1, 0)
	cClass5.ID = 8
	cClass5.ClassID = 5

	charRepo := &phase3CharRepo{chars: map[int64]*domainchar.Character{7: cNon5, 8: cClass5}}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetCharacterRepository(charRepo)

	charBonuses := svc.AggregateCharacterStatBonuses(context.Background(), 7)
	if charBonuses.Flat[domainchar.PropMaxHP] != 0 || charBonuses.Percent[domainchar.PropAttack] != 0 {
		t.Fatalf("active_pet/contract_pet must NOT boost character stats, got %+v", charBonuses)
	}

	unevolvedPet := &domainpet.Pet{ID: 1, CharacterID: 7, EvolutionLv: 0, Property: map[string]interface{}{}}
	bUnevolved := svc.AggregateCharacterPetBonuses(context.Background(), 7, unevolvedPet)
	if bUnevolved.Flat[1] != 250 {
		t.Fatalf("handbook Flat[1] = %d, want 250", bUnevolved.Flat[1])
	}
	if bUnevolved.Flat[11] != 480 {
		t.Fatalf("series 1+2 completion Flat[11] = %d, want 480", bUnevolved.Flat[11])
	}
	if bUnevolved.PercentFloat[1] != 0 {
		t.Fatalf("unevolved pet must not receive contract_pet HP%%, got %v", bUnevolved.PercentFloat[1])
	}

	evolvedPet := &domainpet.Pet{ID: 2, CharacterID: 7, EvolutionLv: 1, Property: map[string]interface{}{}}
	b7 := svc.AggregateCharacterPetBonuses(context.Background(), 7, evolvedPet)
	if math.Abs(b7.PercentFloat[4]-16.0) > 1e-6 {
		t.Fatalf("PercentFloat[4] for class 1 = %v, want 16 (10 handbook + 6 contract)", b7.PercentFloat[4])
	}
	if math.Abs(b7.PercentFloat[1]-5.0) > 1e-6 {
		t.Fatalf("PercentFloat[1] for class 1 = %v, want 5", b7.PercentFloat[1])
	}

	b8 := svc.AggregateCharacterPetBonuses(context.Background(), 8, evolvedPet)
	if math.Abs(b8.PercentFloat[4]-19.0) > 1e-6 {
		t.Fatalf("PercentFloat[4] for class 5 = %v, want 19 (10 handbook + 6 + 3 extra)", b8.PercentFloat[4])
	}
	if math.Abs(b8.PercentFloat[1]-7.0) > 1e-6 {
		t.Fatalf("PercentFloat[1] for class 5 = %v, want 7 (5 + 2 extra)", b8.PercentFloat[1])
	}
}
