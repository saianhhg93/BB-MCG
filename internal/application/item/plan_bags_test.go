// The ranking bags of Ảo Cảnh Tầm Bảo give every row of their plan and nothing of the random box rows stored for them.
package item

import (
	"context"
	"fmt"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix98_RankingBags(t *testing.T) {
	tables := map[string][]string{
		models.TableItemTemplate: {`{"id":4612,"name":"Tui","type":509,"stack_max":1}`, `{"id":4616,"name":"Tui 5","type":509,"stack_max":1}`, `{"id":4591,"name":"Da","type":601,"stack_max":99}`, `{"id":4626,"name":"Hop","type":601,"stack_max":99}`, `{"id":7,"name":"Rac","type":601,"stack_max":99}`},
		models.TablePlan: {`{"id":2,"b":1,"ii":4626,"n":1,"r":1,"st":"3-1450","t":3,"ti":29}`, `{"id":1,"b":1,"ii":4591,"n":3,"r":1,"st":"3-1450","t":3,"ti":29}`, `{"id":3,"b":1,"ii":7,"n":1,"r":1,"st":"3-1451","t":3,"ti":29}`},
		"TBL_ITEM_AWARD": {`{"id":1,"item_id":4612,"award_id":7,"type":29,"count":1,"rate":1}`, `{"id":2,"item_id":4616,"award_id":7,"type":29,"count":1,"rate":1}`},
	}
	gd := memrepo.GameData(t, tables)
	char := &domainchar.Character{ID: 1, Level: 60}
	items := memrepo.NewItems()
	svc := NewService(items, zap.NewNop())
	svc.SetCharacterRepository(memrepo.NewCharacters(char))
	svc.SetGameDataManager(gd)
	h := &awardEffectHandler{gameData: gd, itemService: svc}
	if _, err := h.Apply(context.Background(), &UseContext{}, char, nil, gd.GetItem(4612)); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(items.Total(4591), items.Total(4626), items.Total(7)); got != "3 1 0" {
		t.Fatal(got)
	}
	if err := svc.CheckPackageCapacity(context.Background(), char, gd.GetItem(4612)); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Apply(context.Background(), &UseContext{}, char, nil, gd.GetItem(4616)); err != nil || items.Total(7) != 1 {
		t.Fatal("without a plan the old rows stay: ", err)
	}
}
