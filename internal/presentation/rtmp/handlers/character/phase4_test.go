// Unit tests for Phase 4 character RPCs: changeNameFree, changeColor, npcScriptSend, submitAddict, onlineReport.
package character

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type p4CharPetRepo struct {
	pets map[int64]*domainpet.Pet
}

func (r *p4CharPetRepo) Save(_ context.Context, p *domainpet.Pet) error { r.pets[p.ID] = p; return nil }
func (r *p4CharPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	return r.pets[id], nil
}
func (r *p4CharPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (r *p4CharPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *p4CharPetRepo) Delete(context.Context, int64) error { return nil }
func (r *p4CharPetRepo) Count(context.Context, int64) (int, error) { return 0, nil }
func (r *p4CharPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (r *p4CharPetRepo) ClearFollowing(context.Context, int64) error           { return nil }

type p4CharItemRepo struct {
	items map[int64]*domainitem.Item
}

func (r *p4CharItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	return r.items[id], nil
}
func (r *p4CharItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *p4CharItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *p4CharItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *p4CharItemRepo) FindBySlot(context.Context, int64, domainitem.SlotType, int) (*domainitem.Item, error) {
	return nil, nil
}
func (r *p4CharItemRepo) Create(context.Context, *domainitem.Item) error { return nil }
func (r *p4CharItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *p4CharItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *p4CharItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *p4CharItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *p4CharItemRepo) UpdateStack(context.Context, int64, int) error { return nil }
func (r *p4CharItemRepo) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 0, nil
}
func (r *p4CharItemRepo) CountBySlotType(context.Context, int64, domainitem.SlotType) (int, error) {
	return 0, nil
}

func TestPhase4CharacterActions(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "Hero☆1", 1, 0)
	c.ID, c.MoneyBind = 1, 500000
	charRepo := &detailTestCharacterRepo{chars: map[int64]*domainchar.Character{1: c}}
	charSvc := appchar.NewService(charRepo, zap.NewNop())

	itemRepo := &p4CharItemRepo{items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 1, TemplateID: dyeCharItemTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, StackCount: 3},
		2: {ID: 2, CharacterID: 1, TemplateID: dyePetItemTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, StackCount: 3},
	}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	petObj := &domainpet.Pet{
		ID:          50,
		CharacterID: 1,
		Property:    map[string]interface{}{"binded": 1, "state": int(domainpet.PetStateFollowing)},
	}
	petRepo := &p4CharPetRepo{pets: map[int64]*domainpet.Pet{50: petObj}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())

	var reportKind string
	h := NewHandler(charSvc, zap.NewNop())
	h.SetCharacterRepository(charRepo)
	h.SetItemService(itemSvc)
	h.SetPetService(petSvc)
	h.SetPhase4ReportFunc(func(_ int64, kind string, _ json.RawMessage) { reportKind = kind })

	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}

	_, _ = h.ChangeNameFree(ctx, []interface{}{"CleanHero"})
	if c.Name != "CleanHero" {
		t.Fatalf("expected rename to CleanHero, got %q", c.Name)
	}
	_, _ = h.ChangeColor(ctx, []interface{}{map[string]interface{}{"colorCode": float64(42), "isPet": false, "id": float64(0)}})
	if c.MoneyBind != 400000 {
		t.Fatalf("expected 100k silver spent for char color, got MoneyBind=%d", c.MoneyBind)
	}
	_, _ = h.ChangeColor(ctx, []interface{}{map[string]interface{}{"colorCode": float64(77), "isPet": true, "id": float64(50)}})
	if petObj.Property["color"] != 77 {
		t.Fatalf("expected pet color 77 saved, got %v", petObj.Property["color"])
	}
	addictRes, _ := h.SubmitAddict(ctx, []interface{}{map[string]interface{}{"user_name": "Test"}})
	if reportKind != "addict" || len(addictRes.([]interface{})) != 0 {
		t.Fatalf("SubmitAddict unexpected result: kind=%q res=%#v", reportKind, addictRes)
	}
	_, _ = h.OnlineReport(ctx, nil)
	if c.TotalOnline != 600 {
		t.Fatalf("expected TotalOnline=600 after OnlineReport, got %d", c.TotalOnline)
	}
}
