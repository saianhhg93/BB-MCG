// Unit tests for Phase 3 stat bonuses: Active Pet Handbook (active_pet) and Contract Pet (contract_pet).
package statfeature

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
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
		`{"id":101,"name":"Slime","prop_type":1,"prop_num":250,"percent_flag":0}`,
		`{"id":102,"name":"Dragon","prop_type":4,"prop_num":10,"percent_flag":1}`,
	)
	load("TBL_PET_CONTRACT",
		`{"id":3,"prop1":1,"prop_num1":5,"extra_num1":2,"prop2":7,"prop_num2":4,"extra_num2":1,"prop3":4,"prop_num3":6,"extra_num3":3,"prop4":5,"prop_num4":6,"extra_num4":3}`,
	)
	return mgr
}

func TestAggregateCharacterStatBonuses_Phase3ActiveAndContractPet(t *testing.T) {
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

	b7 := svc.AggregateCharacterStatBonuses(context.Background(), 7)
	if b7.Flat[domainchar.PropMaxHP] != 250 {
		t.Fatalf("Flat[PropMaxHP] = %d, want 250", b7.Flat[domainchar.PropMaxHP])
	}
	if b7.Percent[domainchar.PropAttack] != 16 {
		t.Fatalf("Percent[PropAttack] for class 1 = %d, want 16 (10 handbook + 6 contract)", b7.Percent[domainchar.PropAttack])
	}
	if b7.Percent[domainchar.PropMaxHP] != 5 {
		t.Fatalf("Percent[PropMaxHP] for class 1 = %d, want 5", b7.Percent[domainchar.PropMaxHP])
	}

	b8 := svc.AggregateCharacterStatBonuses(context.Background(), 8)
	if b8.Percent[domainchar.PropAttack] != 19 {
		t.Fatalf("Percent[PropAttack] for class 5 = %d, want 19 (10 handbook + 6 + 3 extra)", b8.Percent[domainchar.PropAttack])
	}
	if b8.Percent[domainchar.PropMaxHP] != 7 {
		t.Fatalf("Percent[PropMaxHP] for class 5 = %d, want 7 (5 + 2 extra)", b8.Percent[domainchar.PropMaxHP])
	}
}
