// Unit tests for Monster Heart hole unlocking, resolving, box upgrading, fusion, and combine recalculation.
package monsterheart

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mhFakeFeatureRepo struct {
	states map[int64]*domainfeature.CharacterFeatureState
}

func (r *mhFakeFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mhFakeFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *mhFakeFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if st, ok := r.states[charID]; ok {
		return []*domainfeature.CharacterFeatureState{st}, nil
	}
	return nil, nil
}
func (r *mhFakeFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.CharacterID] = st
	return nil
}
func (r *mhFakeFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mhFakeFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mhFakeFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *mhFakeFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type mhFakeCharRepo struct {
	char *domainchar.Character
}

func (r *mhFakeCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *r.char
	return &cp, nil
}
func (r *mhFakeCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mhFakeCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mhFakeCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *mhFakeCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *mhFakeCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.char = &cp
	return nil
}
func (r *mhFakeCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *mhFakeCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *mhFakeCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *mhFakeCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *mhFakeCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type mhFakeItemRepo struct {
	items map[int64]*domainitem.Item
}

func (r *mhFakeItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	return r.items[id], nil
}
func (r *mhFakeItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *mhFakeItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *mhFakeItemRepo) FindBySlot(context.Context, int64, domainitem.SlotType, int) (*domainitem.Item, error) {
	return nil, nil
}
func (r *mhFakeItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *mhFakeItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *mhFakeItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *mhFakeItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *mhFakeItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *mhFakeItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *mhFakeItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	if it, ok := r.items[id]; ok {
		it.StackCount = stack
	}
	return nil
}
func (r *mhFakeItemRepo) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 0, nil
}
func (r *mhFakeItemRepo) CountBySlotType(context.Context, int64, domainitem.SlotType) (int, error) {
	return len(r.items), nil
}

func loadMHTestGameData(t *testing.T) *gamedata.Manager {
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
	load("TBL_CREATUREH_POINT",
		`{"id":13,"goldnum":120,"item_id":16,"num":2,"quality":1}`,
	)
	load("TBL_CREATUREH_CONTAIN",
		`{"id":11,"exp":200,"gold_num":50,"num":10000}`,
	)
	load("TBL_CREATUREH_HEART",
		`{"id":1,"type":1,"color":0,"exp":50,"heart_talent":10000,"prop_type":9,"propnum":294}`,
		`{"id":2,"type":1,"color":1,"exp":100,"heart_talent":12000,"prop_type":9,"propnum":490}`,
		`{"id":7,"type":2,"color":1,"exp":100,"heart_talent":14000,"prop_type":8,"propnum":490}`,
	)
	load("TBL_CREATUREH_COMBINE",
		`{"id":11011,"pid_combine":"1|2","type_combine":"1|2","line_combine":"1","prop_type1":4,"p_num1":1000}`,
	)
	load("TBL_ITEM_TEMPLATE",
		`{"id":16,"name":"Diamond","color":1}`,
	)
	return mgr
}

func TestMonsterHeartUpgradeLifecycleAndCombines(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "mh", 50, 0)
	char.ID = 77
	char.Gold = 2000
	char.MonsterHeart = 200
	char.MhJingshi = 5

	featureRepo := &mhFakeFeatureRepo{states: map[int64]*domainfeature.CharacterFeatureState{}}
	charRepo := &mhFakeCharRepo{char: char}
	itemRepo := &mhFakeItemRepo{
		items: map[int64]*domainitem.Item{
			500: {
				ID:          500,
				CharacterID: 77,
				TemplateID:  monsterHeartDiamondTID,
				ItemType:    domainitem.ItemTypeMaterial,
				SlotType:    domainitem.SlotTypeBag,
				SlotIndex:   0,
				StackCount:  3,
			},
		},
	}

	svc := NewService(featureRepo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetItemService(appitem.NewService(itemRepo, zap.NewNop()))
	svc.SetGameDataManager(loadMHTestGameData(t))

	if _, err := svc.OpenHoleByGold(ctx, 77, 1, 3); err != nil {
		t.Fatalf("OpenHoleByGold error = %v", err)
	}
	if charRepo.char.Gold != 1880 {
		t.Fatalf("Gold after OpenHoleByGold = %d, want 1880", charRepo.char.Gold)
	}

	dRes, err := svc.OpenHoleByDiamond(ctx, 77, 1, 3, 500)
	if err != nil {
		t.Fatalf("OpenHoleByDiamond error = %v", err)
	}
	if len(dRes.Consumed) != 1 || itemRepo.items[500].StackCount != 1 {
		t.Fatalf("expected 2 diamonds consumed, rem=%d", itemRepo.items[500].StackCount)
	}

	if _, err := svc.AddHeartToBag(ctx, 77, 1, 1, 10); err != nil {
		t.Fatalf("AddHeartToBag(1) error = %v", err)
	}
	if _, err := svc.AddHeartToBag(ctx, 77, 2, 7, 1); err != nil {
		t.Fatalf("AddHeartToBag(7) error = %v", err)
	}

	if _, err := svc.SetSlot(ctx, 77, 1, 1, 1); err != nil {
		t.Fatalf("SetSlot(1) error = %v", err)
	}
	stAfterSet, err := svc.SetSlot(ctx, 77, 7, 2, 1)
	if err != nil {
		t.Fatalf("SetSlot(7) error = %v", err)
	}
	comb, ok := stAfterSet.HadActCombine[1][1101]
	if !ok || comb.Color != 1 || comb.Talent != 12000 {
		t.Fatalf("expected combine 1101 active with color=1, talent=12000, got %+v (ok=%v)", comb, ok)
	}

	stAfterRem, err := svc.RemoveSlot(ctx, 77, 2, 1)
	if err != nil {
		t.Fatalf("RemoveSlot error = %v", err)
	}
	if len(stAfterRem.HadActCombine[1]) != 0 {
		t.Fatalf("expected combines cleared after remove, got %+v", stAfterRem.HadActCombine[1])
	}

	boxRes, err := svc.UpgradeBox(ctx, 77, 1)
	if err != nil {
		t.Fatalf("UpgradeBox error = %v", err)
	}
	if boxRes.State.HeartBoxLev[1] != 2 || charRepo.char.MonsterHeart != 0 {
		t.Fatalf("boxLev=%d monsterHeart=%d, want 2 and 0", boxRes.State.HeartBoxLev[1], charRepo.char.MonsterHeart)
	}

	if _, err := svc.ResolveHeart(ctx, 77, 1, 2); err != nil {
		t.Fatalf("ResolveHeart error = %v", err)
	}
	if charRepo.char.MonsterHeart != 100 {
		t.Fatalf("MonsterHeart after resolve 2x50 = %d, want 100", charRepo.char.MonsterHeart)
	}

	upRes, err := svc.UpgradeHeartItem(ctx, 77, false, 1, 5, true, false)
	if err != nil {
		t.Fatalf("UpgradeHeartItem(batch=5+jingshi) error = %v", err)
	}
	if upRes.SuccessNum != 1 || charRepo.char.MhJingshi != 4 {
		t.Fatalf("SuccessNum=%d MhJingshi=%d, want 1 and 4 (100%% rate)", upRes.SuccessNum, charRepo.char.MhJingshi)
	}
}
