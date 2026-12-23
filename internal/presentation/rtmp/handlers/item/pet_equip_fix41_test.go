// FIX_41: pet gear used from the bag must land on the pet for Flash (useItem target 2 / equipOn) and H5 (useItem target 1).
package item

import (
	"encoding/json"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap/zaptest"
)

func fix41PetGearHandler(t *testing.T, petLevel int, protocol string) (*Handler, *recoverPetTestRepo, *domainitem.Item, func(string, ...interface{}) interface{}) {
	t.Helper()
	char := &domainchar.Character{ID: 1, Name: "tester", Level: 60}
	gear := &domainitem.Item{ID: 301, CharacterID: 1, TemplateID: 5000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: 1}
	repo := newItemTestRepo(gear)
	handler, ctx := buildItemTestHandlerWithRepo(t, char, repo)
	ctx.Connection.SetProtocol(protocol)
	raw, _ := json.Marshal(models.EquiptTemplateTemplate{ID: 5000, Kind: 9, Position: 50, ReqLevel: 40, MainProp1: 4, MainPropNum1: 100})
	if err := handler.gameData.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{raw}); err != nil {
		t.Fatal(err)
	}
	pets := newRecoverPetTestRepo(&domainpet.Pet{ID: 55, CharacterID: 1, Level: petLevel, IsFollowing: true, Property: map[string]interface{}{}})
	service := apppet.NewService(pets, zaptest.NewLogger(t))
	service.SetItemRepository(repo)
	service.SetGameDataManager(handler.gameData)
	handler.SetPetService(service)
	call := func(method string, args ...interface{}) interface{} {
		t.Helper()
		run := handler.UseItem
		if method == "equipOn" {
			run = handler.EquipOn
		}
		resp, err := run(ctx, args)
		if err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		return resp
	}
	return handler, pets, gear, call
}

func TestFIX41_BagPetGearGoesToPet(t *testing.T) {
	cases := []struct {
		name, protocol, method string
		args                   []interface{}
	}{
		{"flash double click", "rtmpe", "useItem", []interface{}{float64(2), float64(55), float64(301)}},
		{"flash drag fallback", "rtmpe", "equipOn", []interface{}{float64(301)}},
		{"h5 without selected pet", "ws", "useItem", []interface{}{float64(1), float64(-1), float64(301)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler, pets, _, call := fix41PetGearHandler(t, 60, tc.protocol)
			if resp, _ := call(tc.method, tc.args...).(map[string]interface{}); resp["success"] != true {
				t.Fatalf("resp=%v", resp)
			}
			it, err := handler.itemService.GetItemByID(t.Context(), 1, 301)
			if err != nil || it.SlotType != domainitem.SlotTypePetEquipped || pets.pets[55].EquipmentItemID(1) != 301 {
				t.Fatalf("item=%+v pet equ1=%d err=%v", it, pets.pets[55].EquipmentItemID(1), err)
			}
		})
	}
}

func TestFIX41_RejectedPetGearStaysInBag(t *testing.T) {
	handler, _, _, call := fix41PetGearHandler(t, 10, "rtmpe")
	if resp, _ := call("useItem", float64(2), float64(55), float64(301)).(map[string]interface{}); resp["success"] != false {
		t.Fatalf("resp=%v", resp)
	}
	if _, err := handler.itemService.EquipItem(t.Context(), 1, 301, -1); !pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
		t.Fatalf("character must not wear pet gear, err=%v", err)
	}
	it, err := handler.itemService.GetItemByID(t.Context(), 1, 301)
	if err != nil || it.SlotType != domainitem.SlotTypeBag || it.SlotIndex != 3 {
		t.Fatalf("item moved: %+v err=%v", it, err)
	}
}
