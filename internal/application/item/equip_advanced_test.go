// Unit tests for equipment Sublimation, Restrain, QiLing/ChongZhu, and Phase 2 stat aggregation.
package item

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func loadEquipAdvancedGameData(t *testing.T) *gamedata.Manager {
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
	load("TBL_EQUIPT_TEMPLATE",
		`{"id":500,"name":"Blade160","kind":1,"position":6,"req_level":160}`,
		`{"id":501,"name":"Armor60","kind":2,"position":1,"req_level":60}`,
	)
	load("TBL_SUBLIMATION",
		`{"id":1,"rate":100,"item_num1":2,"item_num2":1,"prop1":4,"prop_num1":150,"prop2":8,"prop_num2":25,"prop3":6,"prop_num3":200,"prop4":1,"prop_num4":500}`,
	)
	return mgr
}

func newEquipAdvTestService(t *testing.T, char *domainchar.Character, items []*domainitem.Item) (*Service, *bankTestCharRepo) {
	t.Helper()
	repo := newItemServiceTestRepo()
	for _, it := range items {
		_ = repo.Create(context.Background(), it)
	}
	charRepo := newBankTestCharRepo(char)
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(loadEquipAdvancedGameData(t))
	return svc, charRepo
}

func TestSublimeAndRestrainEquip(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "adv", 160, 0)
	char.ID = 10
	char.Gold = 500

	equip := &domainitem.Item{
		ID:          101,
		CharacterID: 10,
		TemplateID:  500,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
		IsBound:     true,
		ColorCode:   5,
		Properties:  map[string]interface{}{"q": 25, "quality": 25, "preNameType": 5},
	}
	dust := &domainitem.Item{
		ID:          102,
		CharacterID: 10,
		TemplateID:  SublimeDustTID,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   1,
		StackCount:  1,
	}
	rDust := &domainitem.Item{
		ID:          103,
		CharacterID: 10,
		TemplateID:  RestrainDustTID,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   2,
		StackCount:  2,
	}

	svc, charRepo := newEquipAdvTestService(t, char, []*domainitem.Item{equip, dust, rDust})

	confirmRes, err := svc.SublimeEquip(ctx, 10, equip.ID, dust.ID, false)
	if err != nil {
		t.Fatalf("SublimeEquip(autoBuy=false) error = %v", err)
	}
	if confirmRes.NeedConfirm != SublimeDustGoldPrice {
		t.Fatalf("NeedConfirm = %d, want %d", confirmRes.NeedConfirm, SublimeDustGoldPrice)
	}

	subRes, err := svc.SublimeEquip(ctx, 10, equip.ID, dust.ID, true)
	if err != nil {
		t.Fatalf("SublimeEquip(autoBuy=true) error = %v", err)
	}
	if subRes.GoldSpent != SublimeDustGoldPrice || charRepo.chars[10].Gold != 495 {
		t.Fatalf("GoldSpent=%d GoldAfter=%d, want 5 and 495", subRes.GoldSpent, charRepo.chars[10].Gold)
	}
	flagMap := parseFlagStringMap(subRes.FlagStr)
	if equipPropertyInt(flagMap, "sublimeId") != 1 || equipPropertyInt(flagMap, "sublimeElement") != 1 {
		t.Fatalf("unexpected flag after sublime: %s", subRes.FlagStr)
	}

	resRes, err := svc.RestrainEquip(ctx, 10, equip.ID, rDust.ID, 4, false)
	if err != nil {
		t.Fatalf("RestrainEquip error = %v", err)
	}
	if equipPropertyInt(parseFlagStringMap(resRes.FlagStr), "sublimeElement") != 4 {
		t.Fatalf("expected sublimeElement=4, got %s", resRes.FlagStr)
	}
}

func TestQiLingAndChongZhu_AndStatsAggregation(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
	char.ID = 20
	char.Gold = 500

	equip := &domainitem.Item{
		ID:          201,
		CharacterID: 20,
		TemplateID:  500,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   0,
		StackCount:  1,
		Properties:  map[string]interface{}{"flag": `{"sublimeId":1,"sublimeElement":2}`},
	}
	stones := &domainitem.Item{
		ID:          202,
		CharacterID: 20,
		TemplateID:  QiLingStoneTID,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  15,
	}

	svc, _ := newEquipAdvTestService(t, char, []*domainitem.Item{equip, stones})

	emptyProps, err := svc.GetQiLingProp(ctx, 20, equip.ID)
	if err != nil || emptyProps != nil {
		t.Fatalf("GetQiLingProp unprayed = (%v, %v), want (nil, nil)", emptyProps, err)
	}

	qlRes, err := svc.UpdateQiLingProp(ctx, 20, equip.ID, false)
	if err != nil {
		t.Fatalf("UpdateQiLingProp error = %v", err)
	}
	if len(qlRes.Props) != 3 {
		t.Fatalf("len(Props) = %d, want 3", len(qlRes.Props))
	}
	if st, _ := svc.GetItemByID(ctx, 20, stones.ID); st.StackCount != 11 {
		t.Fatalf("stones after QiLing = %d, want 11 (cost 4)", st.StackCount)
	}

	lockedSlot := qlRes.Props["0"].(map[string]interface{})
	czRes, err := svc.UpdateChongZhu(ctx, 20, equip.ID, [3]bool{true, false, false}, false)
	if err != nil {
		t.Fatalf("UpdateChongZhu error = %v", err)
	}
	gotLocked := czRes.Props["0"].(map[string]interface{})
	if equipPropertyInt(gotLocked, "t") != equipPropertyInt(lockedSlot, "t") {
		t.Fatalf("locked slot type changed: got %v, want %v", gotLocked["t"], lockedSlot["t"])
	}
	if st, _ := svc.GetItemByID(ctx, 20, stones.ID); st != nil {
		t.Fatalf("expected 11 stones consumed (6+5*1), still remaining %d", st.StackCount)
	}

	testEq := &domainitem.Item{
		TemplateID: 500,
		ItemType:   domainitem.ItemTypeEquipment,
		Properties: map[string]interface{}{
			"flag":  `{"sublimeId":1}`,
			"flag2": `{"0":{"t":4,"v":300,"max":600},"1":{"t":59,"v":0.04,"max":0.05}}`,
		},
	}
	bonuses := domainchar.NewEquipmentStatBonuses()
	svc.aggregateAdvancedEquipStats(testEq, &bonuses)
	if bonuses.Flat[domainchar.PropAttack] != 450 {
		t.Fatalf("Flat[PropAttack] = %d, want 450 (150 sublime + 300 qiling)", bonuses.Flat[domainchar.PropAttack])
	}
	if bonuses.Flat[domainchar.PropHit] != 25 {
		t.Fatalf("Flat[PropHit] = %d, want 25", bonuses.Flat[domainchar.PropHit])
	}
	if bonuses.Float[domainchar.PropFinalPhysReduce] != 4.0 {
		t.Fatalf("Float[PropFinalPhysReduce] = %v, want 4.0", bonuses.Float[domainchar.PropFinalPhysReduce])
	}
}
