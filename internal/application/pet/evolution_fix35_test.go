// FIX_35 unit tests for Pet Evolution (handbook target + x1.2 aptitudes), Feather, and Contract Pet training.
package pet

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestEvolutionFeatherAndContract_FIX35(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	hbRaw, _ := json.Marshal(models.CreatureHandbookTemplate{ID: 1, RelateID: 19, EvolutionID: 1407, ClassID: 5})
	_ = gd.GetCache().LoadTable(models.TableCreatureHandbook, []json.RawMessage{hbRaw})
	creRaw, _ := json.Marshal(models.CreatureTemplate{
		ID: 1407, Name: "Thien Su Tien Hoa", AttStrength: 10, AttStamina: 10,
		AptStrength: 1000, AptAgility: 1000, AptStamina: 1000, AptIntelligence: 1000, AptEnergy: 1000,
		GrowBase: 1.5,
	})
	_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{creRaw})
	conRaw1, _ := json.Marshal(models.PetContractTemplate{
		ID: 1, ReqExp: 60, ReqNum: 1,
		Prop1: 1, PropNum1: 0.27, ExtraNum1: 0.13,
		Prop2: 11, PropNum2: 0.13, ExtraNum2: 0.07,
		Prop3: 4, PropNum3: 0.13, ExtraNum3: 0.07,
		Prop4: 5, PropNum4: 0.13, ExtraNum4: 0.07,
	})
	conRaw2, _ := json.Marshal(models.PetContractTemplate{
		ID: 2, ReqExp: 110, ReqNum: 1,
		Prop1: 1, PropNum1: 0.54, ExtraNum1: 0.26,
		Prop2: 11, PropNum2: 0.26, ExtraNum2: 0.14,
		Prop3: 4, PropNum3: 0.26, ExtraNum3: 0.14,
		Prop4: 5, PropNum4: 0.26, ExtraNum4: 0.14,
	})
	_ = gd.GetCache().LoadTable(models.TablePetContract, []json.RawMessage{conRaw1, conRaw2})

	char := &character.Character{ID: 33, ClassID: 5, Gold: 500, NpPoint: 5000}
	charRepo := &petGuardCharacterRepo{characters: map[int64]*character.Character{33: char}}
	p := &domainpet.Pet{
		ID: 300, CharacterID: 33, TemplateID: 19, Name: "Angel", Level: 50,
		AptStrength: 1000, AptAgility: 1000, AptStamina: 1000, AptIntelligence: 1000, AptEnergy: 1000,
		GrowRate: 1.5, Life: 10000, Property: map[string]interface{}{"binded": 1},
	}
	petRepo := &petGuardPetRepo{pets: map[int64]*domainpet.Pet{300: p}}
	itemRepo := &petEquipmentItemRepo{items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 33, TemplateID: contractStoneTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1},
	}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	featRepo := &p3FeatureRepo{}

	svc := NewService(petRepo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetItemRepository(itemRepo)
	svc.SetItemService(itemSvc)
	svc.SetStatFeatureRepository(featRepo)
	svc.SetGameDataManager(gd)
	svc.SetFusionRollFunc(func(int) int { return 0 })
	_ = featRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: 33, FeatureKey: domainfeature.FeatureActivePet,
		State: map[string]interface{}{"1": map[string]interface{}{"activedNum": 1500, "actived": true}},
	})

	evoRes, err := svc.EvolvePetWithHandbook(ctx, 33, 300)
	if err != nil {
		t.Fatalf("EvolvePetWithHandbook err=%v", err)
	}
	if evoRes.TID != 1407 || evoRes.Pet.AptStrength != 1200 {
		t.Fatalf("expected TID=1407 and AptStrength=1200, got tid=%d apt=%d", evoRes.TID, evoRes.Pet.AptStrength)
	}
	baseHP := evoRes.Pet.MaxHP

	for i := 0; i < 4; i++ {
		if _, err := svc.FeatherPet(ctx, 33, 300, false); err != nil {
			t.Fatalf("FeatherPet step %d err=%v", i+1, err)
		}
	}
	afterFeather, _ := svc.GetPetDetail(ctx, 33, 300)
	if afterFeather.MaxHP <= baseHP {
		t.Fatalf("expected feather stage 4 to raise MaxHP above %d, got %d", baseHP, afterFeather.MaxHP)
	}
	dto := afterFeather.ToDTO()["data"].(map[string]interface{})
	prop := dto["property"].(map[string]interface{})
	if prop["aptStaminaEvolution"].(int) <= 0 {
		t.Fatalf("expected aptStaminaEvolution > 0 in DTO, got %v", prop["aptStaminaEvolution"])
	}

	cRes, err := svc.TrainContractPet(ctx, 33, 1, false, 1)
	if err != nil || cRes.NewLvl != 1 || cRes.NeedConfirmGold != 0 {
		t.Fatalf("expected TrainContractPet using stone to hit lv1, got %+v err=%v", cRes, err)
	}

	cNeedConfirm, err := svc.TrainContractPet(ctx, 33, 1, false, 1)
	if err != nil || cNeedConfirm.NeedConfirmGold != contractStoneGold {
		t.Fatalf("expected NeedConfirmGold=%d when out of stones, got %+v err=%v", contractStoneGold, cNeedConfirm, err)
	}

	cGold, err := svc.TrainContractPet(ctx, 33, 1, true, 1)
	if err != nil || cGold.GoldSpent != contractStoneGold {
		t.Fatalf("expected gold auto-buy spending %d, got %+v err=%v", contractStoneGold, cGold, err)
	}

	foundContract := false
	for _, st := range featRepo.states {
		if st.FeatureKey == domainfeature.FeatureContractPet {
			foundContract = true
		}
	}
	if !foundContract {
		t.Fatalf("expected FeatureContractPet state persisted")
	}
}
