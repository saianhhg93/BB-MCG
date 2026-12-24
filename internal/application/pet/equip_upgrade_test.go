// Unit tests for Phase 3 pet slots, equipment upgrading/sublimation, element switching, contract, and PPVE icon.
package pet

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainelement "mcgame-server/internal/domain/element"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type p3FeatureRepo struct {
	states []*domainfeature.CharacterFeatureState
}

func (r *p3FeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return &domainfeature.CharacterProgression{}, nil
}
func (r *p3FeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *p3FeatureRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r *p3FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	for i, existing := range r.states {
		if existing != nil && existing.FeatureKey == st.FeatureKey && existing.CharacterID == st.CharacterID {
			r.states[i] = st
			return nil
		}
	}
	r.states = append(r.states, st)
	return nil
}
func (r *p3FeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *p3FeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *p3FeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *p3FeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func loadPhase3PetGameData(t *testing.T) *gamedata.Manager {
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
		`{"id":6001,"name":"Claw1","kind":9,"position":50,"color":0,"reqLevel":40,"bindPropNum":5,"nextEquTid":6002,"mainProp1":4,"mainPropNum1":100,"mainProp2":1,"mainPropNum2":200}`,
		`{"id":6002,"name":"Claw2","kind":9,"position":50,"color":3,"reqLevel":40,"bindPropNum":5,"nextEquTid":0,"mainProp1":4,"mainPropNum1":150,"mainProp2":1,"mainPropNum2":300}`,
	)
	load("TBL_SUBLIMATION_PET",
		`{"id":1,"rate":100,"item_num1":2,"item_num2":1,"prop1":4,"prop_num1":80,"prop2":8,"prop_num2":10,"prop3":6,"prop_num3":60,"prop4":1,"prop_num4":100}`,
	)
	load("TBL_PET_CONTRACT",
		`{"id":1,"req_exp":100,"req_num":1}`,
	)
	load("TBL_CARVE",
		`{"id":1101,"lev":1,"part":1,"costkp":50,"p":4,"pv":20,"icon":1101}`,
	)
	return mgr
}

func TestPhase3PetOperations(t *testing.T) {
	ctx := context.Background()
	char := character.NewCharacter(uuid.New(), "pet_master", 1, 0)
	char.ID = 20
	char.GoldBind = 150
	char.Gold = 500
	char.Money = 500000
	char.PetMaxNum = 179
	charRepo := &petGuardCharacterRepo{characters: map[int64]*character.Character{20: char}}

	p := &domainpet.Pet{
		ID:          700,
		CharacterID: 20,
		TemplateID:  2277,
		Level:       10,
		Property:    map[string]interface{}{"equ1": int64(9001)},
	}
	petRepo := &psvTestPetRepo{pets: map[int64]*domainpet.Pet{700: p}}

	items := map[int64]*domainitem.Item{
		9001: {ID: 9001, CharacterID: 20, TemplateID: 6001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypePetEquipped, SlotIndex: 0, ColorCode: 0, IsBound: true, Properties: map[string]interface{}{"mainProp1": 4, "mainPropNum1": 100, "mainProp2": 1, "mainPropNum2": 200}},
		9002: {ID: 9002, CharacterID: 20, TemplateID: petEquLevelUpItemTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 10},
		9003: {ID: 9003, CharacterID: 20, TemplateID: petEquModColorLowTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 15},
		9004: {ID: 9004, CharacterID: 20, TemplateID: petEquModBindItemTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 15},
		9005: {ID: 9005, CharacterID: 20, TemplateID: petEquModPreItemTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: 20},
		9006: {ID: 9006, CharacterID: 20, TemplateID: appitem.SublimeDustTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 4, StackCount: 5},
		9007: {ID: 9007, CharacterID: 20, TemplateID: appitem.RestrainDustTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 5, StackCount: 3},
	}
	itemRepo := &petEquipmentItemRepo{items: items}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	today := time.Now().Format("2006-01-02")
	featRepo := &p3FeatureRepo{
		states: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 20,
				FeatureKey:  domainfeature.FeaturePetPVE,
				State: map[string]interface{}{
					"ppvefloor":    20,
					"kp":           100,
					"freeTime":     3,
					"lastResetDay": today,
					"lastDailyDay": today,
					"p":            map[string]interface{}{},
				},
			},
		},
	}
	mgr := loadPhase3PetGameData(t)

	svc := NewService(petRepo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetItemRepository(itemRepo)
	svc.SetItemService(itemSvc)
	svc.SetGameDataManager(mgr)
	svc.SetStatFeatureRepository(featRepo)

	slotRes, err := svc.OpenPetSlots(ctx, 20, 1)
	if err != nil || slotRes.NewSlots != 180 {
		t.Fatalf("OpenPetSlots got %+v err=%v", slotRes, err)
	}
	if _, err := svc.OpenPetSlots(ctx, 20, 1); err == nil {
		t.Fatalf("expected OpenPetSlots at cap 180 to fail")
	}

	lvRes, _, err := svc.PetEquLevelUp(ctx, 20, 9001, 9002)
	if err != nil || lvRes["flag"] != true {
		t.Fatalf("PetEquLevelUp failed: %+v, err=%v", lvRes, err)
	}
	colRes, _, err := svc.PetEquModColor(ctx, 20, 9001, 9003)
	if err != nil || colRes["num"] != 1 {
		t.Fatalf("PetEquModColor expected num=1 spent delta, got %+v err=%v", colRes, err)
	}
	items[9001].ColorCode = 4
	if _, _, err := svc.PetEquModBind(ctx, 20, 9001, 9004); err != nil {
		t.Fatalf("PetEquModBind err=%v", err)
	}
	if sureBind, _, err := svc.SurePetEquModBind(ctx, 20, 1); err != nil || sureBind["f"] != "sure" {
		t.Fatalf("SurePetEquModBind got %+v, err=%v", sureBind, err)
	}
	if _, _, err := svc.PetEquModPre(ctx, 20, 9001, 9005); err != nil {
		t.Fatalf("PetEquModPre err=%v", err)
	}
	if surePre, _, err := svc.SurePetEquModPre(ctx, 20, 1); err != nil || surePre["f"] != "sure" {
		t.Fatalf("SurePetEquModPre got %+v, err=%v", surePre, err)
	}

	subRes, err := svc.SublimePetEquip(ctx, 20, 9001, 9006, false)
	if err != nil || subRes.FlagStr == "" {
		t.Fatalf("SublimePetEquip err=%v res=%+v", err, subRes)
	}
	restRes, err := svc.RestrainPetEquip(ctx, 20, 9001, 9007, 4, false)
	if err != nil || restRes.FlagStr == "" {
		t.Fatalf("RestrainPetEquip err=%v res=%+v", err, restRes)
	}
	svc.syncPetEquipmentBonuses(ctx, p)
	if p.EquipmentBonuses().Flat[4] < 180 {
		t.Fatalf("expected syncPetEquipmentBonuses Flat[4] >= 180 (base + sublimation), got %d", p.EquipmentBonuses().Flat[4])
	}

	elemRes, err := svc.ElementPet(ctx, 20, 700, domainelement.ClientElementFire)
	if err != nil || elemRes.Element != domainelement.ClientElementFire {
		t.Fatalf("ElementPet got %+v err=%v", elemRes, err)
	}
	contractRes, err := svc.EnsureBuyContractPet(ctx, 20, 1)
	if err != nil || contractRes.NewLvl != 0 || contractRes.NewExp < 20 || contractRes.NewExp > 60 {
		t.Fatalf("EnsureBuyContractPet got %+v err=%v", contractRes, err)
	}

	ppveSvc := NewPPVEService(featRepo, charRepo, zap.NewNop())
	ppveSvc.SetGameData(mgr)
	iconState, err := ppveSvc.LevelUpPetIcon(ctx, 20, 0, 0)
	if err != nil || iconState.KP != 50 {
		t.Fatalf("LevelUpPetIcon got state=%+v err=%v", iconState, err)
	}
}
