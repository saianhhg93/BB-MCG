// FIX_49 regression test: a normal dye only offers colours that were published. Wings with a single colour keep the
// player's dye feathers and say why.
package wing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFix49_NormalDyeOffersOnlyPublishedColours(t *testing.T) {
	for base, dyes := range map[int64]bool{
		2070380200001: true, 2070390001001: true, 2070390002001: true, 2070390003001: true, 2070390004001: true,
		2070390005003: false, 2070390033003: false, 2070390061003: false, 2070390062003: false, 2070390063003: false,
	} {
		data := gamedata.NewManager(nil, zap.NewNop())
		row := fmt.Sprintf(`{"id":1675,"name":"Wing","kind":13,"position":22,"res_code":%d}`, base)
		if err := data.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{json.RawMessage(row)}); err != nil {
			t.Fatal(err)
		}
		feathers := &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: wingDyeNormalTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, StackCount: 5}
		repo := &wingTestItemRepo{nextID: 9, items: map[int64]*domainitem.Item{
			1: {ID: 1, CharacterID: 1, TemplateID: 1675, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 21, ColorCode: 4},
			2: feathers,
		}}
		items := appitem.NewService(repo, zap.NewNop())
		items.SetGameDataManager(data)
		picks, _, err := NewService(repo, nil, items, data, zap.NewNop()).ChangeWingColor(context.Background(), 1, 1)
		if !dyes {
			if !errors.Is(err, ErrWingNoDye) || picks != nil || feathers.StackCount != 5 || repo.items[2] == nil {
				t.Fatalf("wing %d: picks %v err %v feathers %d", base, picks, err, feathers.StackCount)
			}
			continue
		}
		if err != nil || len(picks) != 2 {
			t.Fatalf("wing %d: picks %v err %v", base, picks, err)
		}
		for _, pick := range picks {
			if !domainitem.WingLookExists(pick.Res) {
				t.Fatalf("wing %d offers %d, which has no model", base, pick.Res)
			}
		}
	}
}
