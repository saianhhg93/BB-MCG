// Review probe: reuse of a fully consumed item before the cache is flushed.
package item

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type dupeQuests struct{ domainquest.Repository }

func (dupeQuests) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

func TestProbeConsumedKeyReuse(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "P", Level: 100, BagSlots: 60}
	key := &domainitem.Item{ID: 700, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 3}
	mem := memrepo.NewItems(key)
	pc := cache.NewPlayerCache(memrepo.NewCharacters(char), mem, memrepo.NewSkills(1), memrepo.NewPets(), dupeQuests{}, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	h, ctx := buildItemTestHandlerWithRepo(t, char, cache.NewCachedItemRepository(pc, mem))
	h.sendCallbackFn = nil
	ctx.Connection.SetTransport(&fix44Transport{kind: "ws"})
	_ = h.gameData.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{json.RawMessage(`{"id":5834,"name":"Ma Tâm (X) [Đỏ]","type":550,"use_type":1,"propl_num":1896}`)})
	_ = h.gameData.GetCache().LoadTable("TBL_CREATUREH_HEART", []json.RawMessage{json.RawMessage(`{"id":1896,"name":"X","type":6,"color":5}`)})
	g := &fix118HandlerMHGranter{}
	h.itemService.SetMonsterHeartService(g)
	for i := 0; i < 10; i++ {
		_, _ = h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(700)})
	}
	t.Logf("3 keys gave %d hearts", g.count)
	if g.count != 3 {
		t.Errorf("DUPLICATION")
	}
}
