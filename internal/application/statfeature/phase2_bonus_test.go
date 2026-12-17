// Unit tests for Phase 2 character stat bonus aggregation (monster_heart, stone_seal, stars).
package statfeature

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type phase2TestItemRepo struct {
	equipped []*domainitem.Item
}

func (r *phase2TestItemRepo) FindByID(context.Context, int64) (*domainitem.Item, error) { return nil, nil }
func (r *phase2TestItemRepo) FindByCharacterID(context.Context, int64) ([]*domainitem.Item, error) {
	return r.equipped, nil
}
func (r *phase2TestItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return r.equipped, nil
}
func (r *phase2TestItemRepo) FindByCharacterAndSlotType(context.Context, int64, domainitem.SlotType) ([]*domainitem.Item, error) {
	return r.equipped, nil
}
func (r *phase2TestItemRepo) FindBySlot(context.Context, int64, domainitem.SlotType, int) (*domainitem.Item, error) {
	return nil, nil
}
func (r *phase2TestItemRepo) Create(context.Context, *domainitem.Item) error { return nil }
func (r *phase2TestItemRepo) Update(context.Context, *domainitem.Item) error               { return nil }
func (r *phase2TestItemRepo) Delete(context.Context, int64) error                          { return nil }
func (r *phase2TestItemRepo) DeleteByCharacterID(context.Context, int64) error             { return nil }
func (r *phase2TestItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *phase2TestItemRepo) UpdateStack(context.Context, int64, int) error { return nil }
func (r *phase2TestItemRepo) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 0, nil
}
func (r *phase2TestItemRepo) CountBySlotType(context.Context, int64, domainitem.SlotType) (int, error) {
	return 0, nil
}

func loadPhase2StatFeatureGameData(t *testing.T) *gamedata.Manager {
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
	load("TBL_CREATUREH_CONTAIN", `{"id":12,"num":12000,"exp":100,"gold_num":100}`)
	load("TBL_CREATUREH_HEART",
		`{"id":1,"prop_type":4,"propnum":100000,"color":0,"type":1,"heart_talent":10000}`,
		`{"id":2,"prop_type":59,"propnum":250,"color":1,"type":2,"heart_talent":10000}`,
	)
	load("TBL_CREATUREH_COMBINE", `{"id":11011,"prop_type1":4,"p_num1":50000,"prop_type2":59,"p_num2":200,"prop_type3":-1,"p_num3":-1}`)
	load("TBL_STARS_TEMPLATE", `{"id":8801,"type":1,"level":3,"add_prop":"hp","add_value":250}`)
	load("TBL_ITEM_TEMPLATE",
		`{"id":900,"name":"GemHP","prop_type":1,"color":4}`,
		`{"id":61,"name":"SealDef","prop_type":6,"color":4}`,
	)
	return mgr
}

func TestAggregateCharacterStatBonuses_Phase2Systems(t *testing.T) {
	mgr := loadPhase2StatFeatureGameData(t)
	repo := &testRepository{
		characterState: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeatureMonsterHeart,
				State: map[string]interface{}{
					"data": map[string]interface{}{
						"heartBoxLev": map[string]interface{}{"1": float64(2)},
						"hadActHole": map[string]interface{}{
							"1": map[string]interface{}{"1": float64(1), "2": float64(2)},
						},
						"hadActCombine": map[string]interface{}{
							"1": map[string]interface{}{
								"1101": map[string]interface{}{"color": float64(1), "talent": float64(15000)},
							},
						},
					},
				},
			},
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeatureStoneSeal,
				State: map[string]interface{}{
					"stone": map[string]interface{}{
						"1": map[string]interface{}{
							"lvl":  float64(5),
							"data": map[string]interface{}{"s1": float64(61)},
						},
					},
				},
			},
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeatureStars,
				State: map[string]interface{}{
					"1": map[string]interface{}{"tid": float64(8801), "level": float64(3), "addition": float64(1.2)},
				},
			},
		},
	}

	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetItemRepository(&phase2TestItemRepo{
		equipped: []*domainitem.Item{
			{
				SlotType:   domainitem.SlotTypeEquipped,
				SlotIndex:  0,
				Properties: map[string]interface{}{"t1": float64(900)},
			},
		},
	})

	bonuses := svc.AggregateCharacterStatBonuses(context.Background(), 7)

	wantSealAtk := int(math.Round(math.Floor(((stoneSealConfExtraProperty[1][6].V*10*stoneSealSuccinctConf[5])/10000.0)*100) / 100))
	wantAtk := 12 + int(math.Round((1.5*1.2*50000)/10000.0)) + wantSealAtk
	if bonuses.Flat[domainchar.PropAttack] != wantAtk {
		t.Fatalf("Flat[PropAttack] = %d, want %d", bonuses.Flat[domainchar.PropAttack], wantAtk)
	}
	if bonuses.Flat[domainchar.PropMaxHP] != 300 {
		t.Fatalf("Flat[PropMaxHP] = %d, want 300 (250 * 1.2 stars bonus)", bonuses.Flat[domainchar.PropMaxHP])
	}
	wantReduce := 3.0 + math.Ceil(1.5*1.2*200)/100.0
	if math.Abs(bonuses.Float[domainchar.PropFinalPhysReduce]-wantReduce) > 1e-6 {
		t.Fatalf("Float[PropFinalPhysReduce] = %v, want %v", bonuses.Float[domainchar.PropFinalPhysReduce], wantReduce)
	}
	if wantSealAtk <= 0 {
		t.Fatalf("expected wantSealAtk > 0, got %d", wantSealAtk)
	}
}
