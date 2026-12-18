// Unit tests for PSV (Pet Special View) activation and visibility toggling.
package pet

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type psvTestPetRepo struct {
	pets map[int64]*domainpet.Pet
}

func (r *psvTestPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	r.pets[p.ID] = p
	return nil
}
func (r *psvTestPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	return r.pets[id], nil
}
func (r *psvTestPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *psvTestPetRepo) FindFollowingPet(_ context.Context, _ int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *psvTestPetRepo) Delete(_ context.Context, id int64) error {
	delete(r.pets, id)
	return nil
}
func (r *psvTestPetRepo) Count(_ context.Context, charID int64) (int, error) {
	n := 0
	for _, p := range r.pets {
		if p.CharacterID == charID {
			n++
		}
	}
	return n, nil
}
func (r *psvTestPetRepo) UpdateFollowState(_ context.Context, _ int64, _ bool) error { return nil }
func (r *psvTestPetRepo) ClearFollowing(_ context.Context, _ int64) error           { return nil }

func TestActivateAndTogglePSV(t *testing.T) {
	ctx := context.Background()
	char := character.NewCharacter(uuid.New(), "psv_user", 1, 0)
	char.ID = 10
	charRepo := &petGuardCharacterRepo{characters: map[int64]*character.Character{10: char}}

	petObj := &domainpet.Pet{
		ID:          501,
		CharacterID: 10,
		TemplateID:  2277,
		Name:        "LightWing",
		Property:    map[string]interface{}{"state": int(domainpet.PetStateFollowing)},
	}
	petRepo := &psvTestPetRepo{pets: map[int64]*domainpet.Pet{501: petObj}}

	cards := &domainitem.Item{
		ID:          801,
		CharacterID: 10,
		TemplateID:  psvCardItemTID,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  7,
	}
	itemRepo := &petEquipmentItemRepo{items: map[int64]*domainitem.Item{801: cards}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())

	svc := NewService(petRepo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetItemRepository(itemRepo)
	svc.SetItemService(itemSvc)

	res, err := svc.ActivatePSV(ctx, 10, 501, 2277)
	if err != nil {
		t.Fatalf("ActivatePSV error: %v", err)
	}
	if !res.IsFollowing {
		t.Fatalf("expected IsFollowing = true")
	}
	if len(res.Consumed) != 1 || res.Consumed[0].Remaining != 2 {
		t.Fatalf("expected 5 cards consumed leaving 2, got %+v", res.Consumed)
	}
	if res.Pet.Property["isShowPSV"] != psvResCodeByTid[2277] {
		t.Fatalf("isShowPSV = %v, want %d", res.Pet.Property["isShowPSV"], psvResCodeByTid[2277])
	}
	sceneDTO := res.Pet.ToSceneDTO()
	if sceneDTO["isShowPSV"] != psvResCodeByTid[2277] {
		t.Fatalf("ToSceneDTO missing top-level isShowPSV: %v", sceneDTO["isShowPSV"])
	}

	hideRes, err := svc.ChangePSVVisible(ctx, 10, 501, 2277)
	if err != nil {
		t.Fatalf("ChangePSVVisible (hide) error: %v", err)
	}
	if hideRes.Pet.Property["isShowPSV"] != int64(-1) {
		t.Fatalf("expected hidden isShowPSV=-1, got %v", hideRes.Pet.Property["isShowPSV"])
	}

	showRes, err := svc.ChangePSVVisible(ctx, 10, 501, 2277)
	if err != nil {
		t.Fatalf("ChangePSVVisible (show) error: %v", err)
	}
	if showRes.Pet.Property["isShowPSV"] != psvResCodeByTid[2277] {
		t.Fatalf("expected shown isShowPSV=%d, got %v", psvResCodeByTid[2277], showRes.Pet.Property["isShowPSV"])
	}

	if _, err := svc.ActivatePSV(ctx, 10, 501, 2290); err == nil {
		t.Fatalf("expected petTid mismatch to be rejected")
	}

	for i, tid := range []int{2279, 2281, 2290} {
		pid := int64(502 + i)
		petRepo.pets[pid] = &domainpet.Pet{
			ID:          pid,
			CharacterID: 10,
			TemplateID:  tid,
			Name:        "ExtraPSV",
			Property:    map[string]interface{}{"state": int(domainpet.PetStateFollowing)},
		}
		itemRepo.items[int64(810+i)] = &domainitem.Item{
			ID:          int64(810 + i),
			CharacterID: 10,
			TemplateID:  psvCardItemTID,
			ItemType:    domainitem.ItemTypeMaterial,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   i + 1,
			StackCount:  psvCardReqNum,
		}
		if _, err := svc.ActivatePSV(ctx, 10, pid, tid); err != nil {
			t.Fatalf("ActivatePSV slot %d failed: %v", i+2, err)
		}
	}
	petRepo.pets[505] = &domainpet.Pet{
		ID:          505,
		CharacterID: 10,
		TemplateID:  2292,
		Name:        "OverCapPSV",
		Property:    map[string]interface{}{"state": int(domainpet.PetStateFollowing)},
	}
	itemRepo.items[820] = &domainitem.Item{
		ID:          820,
		CharacterID: 10,
		TemplateID:  psvCardItemTID,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   5,
		StackCount:  psvCardReqNum,
	}
	if _, err := svc.ActivatePSV(ctx, 10, 505, 2292); err == nil {
		t.Fatalf("expected ActivatePSV beyond psvMaxUnlock (%d) to fail", psvMaxUnlock)
	}
}
