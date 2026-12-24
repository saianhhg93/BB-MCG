// Regression tests for FIX_20.3 SkillGem "on" activation flag, bag slot metadata, rollback, and HasActiveGemSkill.
package skillgem

import (
	"context"
	"encoding/json"
	"errors"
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

type failingUpsertRepo struct {
	*sgFeatureRepo
	failSave bool
}

func (f *failingUpsertRepo) UpsertCharacterFeatureState(ctx context.Context, st *domainfeature.CharacterFeatureState) error {
	if f.failSave && st != nil && st.FeatureKey == domainfeature.FeatureSkillGems {
		return errors.New("db write error")
	}
	return f.sgFeatureRepo.UpsertCharacterFeatureState(ctx, st)
}

func TestSkillGem_OnFlag_Rollback_And_HasActiveGemSkill(t *testing.T) {
	ctx := context.Background()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_SKILL", `{"id":401,"name":"Fireball","level":5,"req_class":"|2|"}`)
	load("TBL_ITEM_TEMPLATE", `{"id":9102,"name":"Book","type":505,"skillId":401,"level":5,"stackMax":99}`)

	char := domainchar.NewCharacter(uuid.New(), "hero", 1, 0)
	char.ID = 40
	char.ClassID = 1
	char.BagSlotNum = 10

	dur := 100
	items := map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 40, TemplateID: 100, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 2, Durability: &dur},
		4: {ID: 4, CharacterID: 40, TemplateID: 9102, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 2},
	}

	baseFeat := &sgFeatureRepo{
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
					},
				},
			},
		},
	}
	featRepo := &failingUpsertRepo{sgFeatureRepo: baseFeat}
	charRepo := &sgCharRepo{char: char}
	itemRepo := &sgItemRepo{items: items}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(mgr)
	stoneSealSvc := appstoneseal.NewService(featRepo, charRepo, itemSvc, zap.NewNop())
	svc := NewService(featRepo, charRepo, itemSvc, stoneSealSvc, mgr, zap.NewNop())

	featRepo.failSave = true
	if _, _, err := svc.Set(ctx, 40, 3, 4, false); err == nil {
		t.Fatalf("expected save failure")
	}
	itAfterFail, _ := itemSvc.GetItemByID(ctx, 40, 4)
	if itAfterFail == nil || itAfterFail.StackCount != 2 {
		t.Fatalf("expected consumed book rolled back to stack 2, got %+v", itAfterFail)
	}

	featRepo.failSave = false
	res, ledger, err := svc.Set(ctx, 40, 3, 4, false)
	if err != nil {
		t.Fatalf("SetWithSlotUpdate failed: %v", err)
	}
	if stacks := ledger.Drain().Stacks; len(stacks) != 1 || stacks[0].Deleted || stacks[0].Item.StackCount != 1 || stacks[0].Item.CalculateSID() != 2102 {
		t.Fatalf("unexpected slot update: %+v", stacks)
	}
	gems := res["gems"].(map[string]interface{})
	slot3 := gems["3"].(map[string]interface{})
	if slot3["on"] != true {
		t.Fatalf("expected on=true on slot 3, got %v", slot3["on"])
	}

	has401, err := svc.HasActiveGemSkill(ctx, 40, 401)
	if err != nil || !has401 {
		t.Fatalf("expected HasActiveGemSkill(401) = true, got %v err=%v", has401, err)
	}

	items[1].Durability = new(int)
	hasAfterBroken, _ := svc.HasActiveGemSkill(ctx, 40, 401)
	if hasAfterBroken {
		t.Fatalf("expected HasActiveGemSkill(401) = false when equipped weapon durability is 0")
	}

	initRes, err := svc.Init(ctx, 40)
	if err != nil {
		t.Fatalf("Init error: %v", err)
	}
	initSlot3 := initRes["gems"].(map[string]interface{})["3"].(map[string]interface{})
	if initSlot3["on"] != false {
		t.Fatalf("expected Init on=false when weapon broken, got %v", initSlot3["on"])
	}
}
