// Tests for FIX_116 Part C online expiry sweep: delete even when bag full, flyer off, in-battle defer, once-only.
package item

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sweepCharRepo struct {
	c *domainchar.Character
}

func (r *sweepCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c.Clone(), nil
}
func (r *sweepCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *sweepCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *sweepCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *sweepCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *sweepCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c.Clone()
	return nil
}
func (r *sweepCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *sweepCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *sweepCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *sweepCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *sweepCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 0, false, nil
}
func (r *sweepCharRepo) SetMaxVigor(context.Context, int64, int) error { return nil }
func (r *sweepCharRepo) FindInactiveBefore(context.Context, interface{}) ([]*domainchar.Character, error) {
	return nil, nil
}

func TestFix116ExpirySweepFlyerBattleAndFullBag(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	itemRepo := memrepo.NewItems()
	char := domainchar.NewCharacter(uuid.New(), "FlyHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	charRepo := &sweepCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":9014,"name":"Phi Kiếm Hết Hạn","kind":10,"position":14,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}

	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetNowFunc(func() time.Time { return now })

	itemRepo.FillBag(1, 500, 30)
	flyer := domainitem.NewItem(1, 9014, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 13)
	flyer.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := itemRepo.Create(context.Background(), flyer); err != nil {
		t.Fatal(err)
	}

	h := NewHandler(itemSvc, nil, charSvc, nil, gd, zap.NewNop())
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	conn.SetFlying(true)

	inBattle := true
	sweeper := NewExpirySweeper(nil, h, zap.NewNop())
	sweeper.SetInBattleCheck(func(int64) bool { return inBattle })

	sweeper.SweepCharacter(context.Background(), conn, 1)
	if itemRepo.Get(flyer.ID) == nil {
		t.Fatalf("item must not be deleted while in battle")
	}
	if !conn.IsFlying() {
		t.Fatalf("expected flying flag still true before battle ends")
	}

	inBattle = false
	sweeper.SweepCharacter(context.Background(), conn, 1)
	if itemRepo.Get(flyer.ID) != nil {
		t.Fatalf("expired flyer should be deleted even when bag is full")
	}
	if conn.IsFlying() {
		t.Fatalf("expected flying flag cleared after flyer expires")
	}
}
