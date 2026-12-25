// Unit tests for Skill Gems catalog loading, unlock gating, cross-class socketing, and removal.
package skillgem

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sgFeatureRepo struct {
	states []*domainfeature.CharacterFeatureState
}

func (r *sgFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return &domainfeature.CharacterProgression{}, nil
}
func (r *sgFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *sgFeatureRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r *sgFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	for i, ex := range r.states {
		if ex != nil && ex.FeatureKey == st.FeatureKey && ex.CharacterID == st.CharacterID {
			r.states[i] = st
			return nil
		}
	}
	r.states = append(r.states, st)
	return nil
}
func (r *sgFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *sgFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *sgFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *sgFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type sgCharRepo struct {
	char *domainchar.Character
}

func (r *sgCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *sgCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *sgCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *sgCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *sgCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *sgCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *sgCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *sgCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *sgCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *sgCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *sgCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type sgItemRepo struct {
	items map[int64]*domainitem.Item
}

func (r *sgItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	return r.items[id], nil
}
func (r *sgItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *sgItemRepo) FindEquipped(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(context.Background(), charID, domainitem.SlotTypeEquipped)
}
func (r *sgItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID && it.SlotType == st {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *sgItemRepo) FindBySlot(_ context.Context, _ int64, _ domainitem.SlotType, _ int) (*domainitem.Item, error) {
	return nil, nil
}
func (r *sgItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *sgItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *sgItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *sgItemRepo) DeleteByCharacterID(context.Context, int64) error                { return nil }
func (r *sgItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error { return nil }
func (r *sgItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	r.items[id].StackCount = stack
	return nil
}
func (r *sgItemRepo) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 5, nil
}
func (r *sgItemRepo) CountBySlotType(context.Context, int64, domainitem.SlotType) (int, error) {
	return 0, nil
}

func TestSkillGemInitSetRemove(t *testing.T) {
	ctx := context.Background()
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
	load("TBL_SKILL",
		`{"id":301,"name":"Slash","level":5,"req_class":"|1|"}`,
		`{"id":401,"name":"Fireball","level":5,"req_class":"|2|"}`,
	)
	load("TBL_ITEM_TEMPLATE",
		`{"id":9101,"name":"Sách Kỹ Năng - Slash","type":505,"skillId":301,"level":5}`,
		`{"id":9102,"name":"Sách Kỹ Năng - Fireball","type":505,"skillId":401,"level":5,"stackMax":99}`,
	)

	char := domainchar.NewCharacter(uuid.New(), "sg_hero", 1, 0)
	char.ID = 40
	char.ClassID = 1

	dur := 100
	items := map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 40, TemplateID: 100, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 2, Durability: &dur},
		2: {ID: 2, CharacterID: 40, TemplateID: 101, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 6, Durability: &dur},
		3: {ID: 3, CharacterID: 40, TemplateID: 9101, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1},
		4: {ID: 4, CharacterID: 40, TemplateID: 9102, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 2},
	}

	featRepo := &sgFeatureRepo{
		states: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 40,
				FeatureKey:  domainfeature.FeatureStoneSeal,
				State: map[string]interface{}{
					"stone": map[string]interface{}{
						"3": map[string]interface{}{
							"lvl": float64(5),
							"data": map[string]interface{}{
								"s1": 1, "s2": 1, "s3": 1, "s4": 1, "s5": 1,
								"s6": 1, "s7": 1, "s8": 1, "s9": 1, "s10": 1,
							},
						},
						"7": map[string]interface{}{
							"lvl":  float64(4),
							"data": map[string]interface{}{"s1": 1},
						},
					},
				},
			},
		},
	}

	itemRepo := &sgItemRepo{items: items}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(mgr)
	stoneSvc := appstoneseal.NewService(featRepo, &sgCharRepo{char: char}, itemSvc, zap.NewNop())
	svc := NewService(featRepo, &sgCharRepo{char: char}, itemSvc, stoneSvc, mgr, zap.NewNop())

	initRes, err := svc.Init(ctx, 40)
	if err != nil {
		t.Fatalf("Init err=%v", err)
	}
	books, ok := initRes["books"].([]BookEntry)
	if !ok || len(books) != 2 {
		t.Fatalf("Init books = %#v, want 2 BookEntry items", initRes["books"])
	}

	ownFail, _, err := svc.Set(ctx, 40, 3, 3, false)
	if err != nil || ownFail["flag"] != false || ownFail["type"] != 5 {
		t.Fatalf("expected own class book rejected with type=5, got %+v err=%v", ownFail, err)
	}

	lockFail, _, err := svc.Set(ctx, 40, 7, 4, false)
	if err != nil || lockFail["flag"] != false || lockFail["type"] != 2 {
		t.Fatalf("expected locked slot 7 rejected with type=2, got %+v err=%v", lockFail, err)
	}

	setOK, _, err := svc.Set(ctx, 40, 3, 4, false)
	if err != nil || setOK["flag"] != true || setOK["data"] == nil {
		t.Fatalf("expected Set success with non-nil data, got %+v err=%v", setOK, err)
	}
	gemsMap := setOK["gems"].(map[string]interface{})
	if gemsMap["3"] == nil {
		t.Fatalf("expected slot 3 gem saved in %+v", gemsMap)
	}

	remOK, _, err := svc.Remove(ctx, 40, 3)
	if err != nil || remOK["flag"] != true || remOK["data"] == nil {
		t.Fatalf("expected Remove success with non-nil data, got %+v err=%v", remOK, err)
	}
	if items[4].StackCount != 2 {
		t.Fatalf("the book did not come back: %+v", items[4])
	}
	if len(remOK["gems"].(map[string]interface{})) != 0 {
		t.Fatalf("expected gems empty after Remove, got %+v", remOK["gems"])
	}
}
