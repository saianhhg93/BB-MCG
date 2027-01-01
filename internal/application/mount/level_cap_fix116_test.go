// Red-first test for FIX_116 Part D: mount level must clamp at highest real TBL_MOUNT row (19) and never consume items at max.
package mount

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix116MountLevelCapAndLegacyClamp(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableMount, []json.RawMessage{
		json.RawMessage(`{"id":1,"type":1,"level":0,"exp":100,"life_basic":155}`),
		json.RawMessage(`{"id":19,"type":1,"level":18,"exp":74540,"life_basic":50089}`),
		json.RawMessage(`{"id":20,"type":1,"level":19,"exp":90000,"life_basic":57547}`),
		json.RawMessage(`{"id":33,"type":2,"level":12,"exp":20,"mount_lev_limit":40,"dress_id":17,"life_per":100}`),
	}); err != nil {
		t.Fatalf("load mount: %v", err)
	}

	featRepo := &fakeFeatureRepo{
		states: map[int64]map[string]*domainfeature.CharacterFeatureState{
			1: {
				domainfeature.FeatureMount: {
					CharacterID: 1,
					FeatureKey:  domainfeature.FeatureMount,
					State: map[string]any{
						"lv":   20,
						"exp":  90000,
						"upLv": 12,
					},
				},
			},
		},
	}
	itemRepo := memrepo.NewItems()
	food := domainitem.NewItem(1, mountLevItemTID, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	food.StackCount = 10
	if err := itemRepo.Create(context.Background(), food); err != nil {
		t.Fatal(err)
	}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)

	svc := NewService(featRepo, nil, gd, zap.NewNop())
	svc.SetItemService(itemSvc)

	if got := svc.computeLevel(90000, 12); got != 19 {
		t.Fatalf("computeLevel(90000, 12) = %d, want 19", got)
	}

	loaded, err := svc.loadState(context.Background(), 1)
	if err != nil {
		t.Fatalf("loadState err: %v", err)
	}
	if loaded.Lv != 19 {
		t.Fatalf("loaded legacy Lv = %d, want 19", loaded.Lv)
	}

	if _, err := svc.AddMountExp(context.Background(), 1, 1); !errors.Is(err, ErrMaxLevel) {
		t.Fatalf("AddMountExp err = %v, want ErrMaxLevel", err)
	}
	if got := itemRepo.Get(food.ID).StackCount; got != 10 {
		t.Fatalf("food count = %d, want 10 (must not consume at max level)", got)
	}
}
