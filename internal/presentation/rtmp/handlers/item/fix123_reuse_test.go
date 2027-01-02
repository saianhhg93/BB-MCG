// FIX_123 handler reuse tests: consumed stacks (useItem, useMultiItem, gift boxes) and dropped/sold/traded/auctioned IDs
// cannot be reused before, during, or after cache flush on both Flash (rtmp) and H5 (ws).
package item

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appshop "mcgame-server/internal/application/shop"
	apptrade "mcgame-server/internal/application/trade"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fix123NoopQuests struct{ domainquest.Repository }

func (fix123NoopQuests) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

type fix123TradePets struct{ *memrepo.Pets }

func (p fix123TradePets) TransferOwner(context.Context, int64, int64, int64) (bool, error) {
	return false, nil
}

type fix123StrictItems struct {
	*memrepo.Items
	mu         sync.Mutex
	deleteHook func(id int64)
}

func (r *fix123StrictItems) Update(ctx context.Context, it *domainitem.Item) error {
	if r.Get(it.ID) == nil {
		return pkgerrors.ErrItemNotFound
	}
	return r.Items.Update(ctx, it)
}

func (r *fix123StrictItems) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	hook := r.deleteHook
	r.deleteHook = nil
	r.mu.Unlock()
	if hook != nil {
		hook(id)
	}
	if r.Get(id) == nil {
		return pkgerrors.ErrItemNotFound
	}
	return r.Items.Delete(ctx, id)
}

func (r *fix123StrictItems) MoveItem(ctx context.Context, id int64, slotType domainitem.SlotType, slotIndex int) error {
	if r.Get(id) == nil {
		return pkgerrors.ErrItemNotFound
	}
	return r.Items.MoveItem(ctx, id, slotType, slotIndex)
}

func (r *fix123StrictItems) UpdateStack(ctx context.Context, id int64, stack int) error {
	if r.Get(id) == nil {
		return pkgerrors.ErrItemNotFound
	}
	return r.Items.UpdateStack(ctx, id, stack)
}

type fix123ReuseEnv struct {
	h        *Handler
	ctx      *rtmp.RPCContext
	pc       *cache.PlayerCache
	mem      *fix123StrictItems
	charRepo *memrepo.Characters
	char     *domainchar.Character
	repo     *cache.CachedItemRepository
	granter  *fix118HandlerMHGranter
}

func newFIX123ReuseEnv(t *testing.T, protocol string, items ...*domainitem.Item) *fix123ReuseEnv {
	t.Helper()
	char := &domainchar.Character{ID: 1, Name: "P", Level: 100, BagSlots: 60}
	charRepo := memrepo.NewCharacters(char)
	mem := &fix123StrictItems{Items: memrepo.NewItems(items...)}
	pc := cache.NewPlayerCache(charRepo, mem, memrepo.NewSkills(1), memrepo.NewPets(), fix123NoopQuests{}, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	cachedItems := cache.NewCachedItemRepository(pc, mem)
	h, ctx := buildItemTestHandlerWithRepo(t, char, cachedItems)
	h.sendCallbackFn = nil
	ctx.Connection.SetTransport(&fix44Transport{kind: protocol})
	_ = h.gameData.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":5834,"name":"Ma Tâm (X) [Đỏ]","type":550,"use_type":1,"propl_num":1896,"price":100,"stack_max":99}`),
		json.RawMessage(`{"id":9010,"name":"Hộp Quà Test","kind":5,"type":508,"use_type":1,"price":100,"stack_max":99}`),
		json.RawMessage(`{"id":1001,"name":"Vật Phẩm Thưởng","kind":6,"type":501,"price":10,"stack_max":99}`),
	})
	_ = h.gameData.GetCache().LoadTable("TBL_CREATUREH_HEART", []json.RawMessage{
		json.RawMessage(`{"id":1896,"name":"X","type":6,"color":5}`),
	})
	_ = h.gameData.GetCache().LoadTable("TBL_ITEM_AWARD", []json.RawMessage{
		json.RawMessage(`{"id":1,"item_id":9010,"award_id":1001,"type":29,"count":1,"rate":100}`),
	})
	g := &fix118HandlerMHGranter{}
	h.itemService.SetMonsterHeartService(g)
	return &fix123ReuseEnv{
		h: h, ctx: ctx, pc: pc, mem: mem, charRepo: charRepo, char: char, repo: cachedItems, granter: g,
	}
}

func TestFIX123_UseItemAndUseMultiItemNoDupeBeforeDuringAfterSave(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		ctx := context.Background()
		key1 := &domainitem.Item{ID: 700, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 3}
		env1 := newFIX123ReuseEnv(t, protocol, key1)
		for i := 0; i < 6; i++ {
			_, _ = env1.h.UseItem(env1.ctx, []interface{}{float64(1), float64(-1), float64(700)})
		}
		if env1.granter.count != 3 {
			t.Fatalf("%s UseItem before save gave %d hearts, want 3", protocol, env1.granter.count)
		}
		duringCalled := false
		env1.mem.deleteHook = func(int64) {
			duringCalled = true
			for i := 0; i < 3; i++ {
				_, _ = env1.h.UseItem(env1.ctx, []interface{}{float64(1), float64(-1), float64(700)})
			}
		}
		if err := env1.pc.SavePlayer(ctx, 1); err != nil {
			t.Fatal(err)
		}
		if !duringCalled {
			t.Fatalf("%s expected deleteHook during save", protocol)
		}
		if env1.granter.count != 3 {
			t.Fatalf("%s UseItem during save gave %d hearts, want 3", protocol, env1.granter.count)
		}
		for i := 0; i < 3; i++ {
			_, _ = env1.h.UseItem(env1.ctx, []interface{}{float64(1), float64(-1), float64(700)})
		}
		if env1.granter.count != 3 {
			t.Fatalf("%s UseItem after save gave %d hearts, want 3", protocol, env1.granter.count)
		}
		if err := env1.pc.SaveAndEvict(ctx, 1); err != nil {
			t.Fatalf("%s SaveAndEvict failed: %v", protocol, err)
		}

		key2 := &domainitem.Item{ID: 701, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 3}
		env2 := newFIX123ReuseEnv(t, protocol, key2)
		_, _ = env2.h.UseMultiItem(env2.ctx, []interface{}{float64(1), float64(-1), float64(701), float64(3)})
		_, _ = env2.h.UseMultiItem(env2.ctx, []interface{}{float64(1), float64(-1), float64(701), float64(1)})
		_, _ = env2.h.UseItem(env2.ctx, []interface{}{float64(1), float64(-1), float64(701)})
		if env2.granter.count != 3 {
			t.Fatalf("%s UseMultiItem before save gave %d hearts, want 3", protocol, env2.granter.count)
		}
		if err := env2.pc.SavePlayer(ctx, 1); err != nil {
			t.Fatal(err)
		}
		_, _ = env2.h.UseItem(env2.ctx, []interface{}{float64(1), float64(-1), float64(701)})
		if env2.granter.count != 3 {
			t.Fatalf("%s UseMultiItem after save gave %d hearts, want 3", protocol, env2.granter.count)
		}

		box := &domainitem.Item{ID: 702, CharacterID: 1, TemplateID: 9010, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 3}
		env3 := newFIX123ReuseEnv(t, protocol, box)
		_, _ = env3.h.UseMultiItem(env3.ctx, []interface{}{float64(1), float64(-1), float64(702), float64(3)})
		_, _ = env3.h.UseMultiItem(env3.ctx, []interface{}{float64(1), float64(-1), float64(702), float64(1)})
		_, _ = env3.h.UseItem(env3.ctx, []interface{}{float64(1), float64(-1), float64(702)})
		if total := cachedTemplateTotal(env3.repo, 1, 1001); total != 3 {
			t.Fatalf("%s gift box batch yielded %d rewards, want 3", protocol, total)
		}
		if err := env3.pc.SavePlayer(ctx, 1); err != nil {
			t.Fatal(err)
		}
		_, _ = env3.h.UseItem(env3.ctx, []interface{}{float64(1), float64(-1), float64(702)})
		if total := env3.mem.Total(1001); total != 3 {
			t.Fatalf("%s gift box after save yielded %d rewards, want 3", protocol, total)
		}
	})
}

func cachedTemplateTotal(repo *cache.CachedItemRepository, charID int64, templateID int) int {
	items, _ := repo.FindByCharacterID(context.Background(), charID)
	total := 0
	for _, it := range items {
		if it.TemplateID == templateID {
			total += it.StackCount
		}
	}
	return total
}

func TestFIX123_DroppedSoldTradedItemCannotBeReused(t *testing.T) {
	ctx := context.Background()

	dropEnv := newFIX123ReuseEnv(t, "ws",
		&domainitem.Item{ID: 801, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2},
	)
	if _, err := dropEnv.h.itemService.DropItem(ctx, 1, 801); err != nil {
		t.Fatal(err)
	}
	_, _ = dropEnv.h.UseItem(dropEnv.ctx, []interface{}{float64(1), float64(-1), float64(801)})
	if dropEnv.granter.count != 0 {
		t.Fatalf("dropped/auctioned item was reusable: count=%d", dropEnv.granter.count)
	}
	if err := dropEnv.pc.SaveAndEvict(ctx, 1); err != nil {
		t.Fatalf("drop SaveAndEvict failed: %v", err)
	}

	sellEnv := newFIX123ReuseEnv(t, "ws",
		&domainitem.Item{ID: 802, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2},
	)
	shopSvc := appshop.NewService()
	shopSvc.SetCharacterRepository(sellEnv.charRepo)
	shopSvc.SetGameDataManager(sellEnv.h.gameData)
	shopSvc.SetItemService(sellEnv.h.itemService)
	if _, err := shopSvc.SellItem(ctx, 1, 802); err != nil {
		t.Fatal(err)
	}
	_, _ = sellEnv.h.UseItem(sellEnv.ctx, []interface{}{float64(1), float64(-1), float64(802)})
	if sellEnv.granter.count != 0 {
		t.Fatalf("sold item was reusable: count=%d", sellEnv.granter.count)
	}
	if err := sellEnv.pc.SaveAndEvict(ctx, 1); err != nil {
		t.Fatalf("sell SaveAndEvict failed: %v", err)
	}

	c1 := &domainchar.Character{ID: 1, Name: "A", Level: 100, BagSlots: 60}
	c2 := &domainchar.Character{ID: 2, Name: "B", Level: 100, BagSlots: 60}
	tradeChars := memrepo.NewCharacters(c1, c2)
	tradeMem := &fix123StrictItems{Items: memrepo.NewItems(&domainitem.Item{
		ID: 803, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2,
	})}
	pc := cache.NewPlayerCache(tradeChars, tradeMem, memrepo.NewSkills(1), memrepo.NewPets(), fix123NoopQuests{}, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := pc.LoadPlayer(ctx, 2); err != nil {
		t.Fatal(err)
	}
	cachedItems := cache.NewCachedItemRepository(pc, tradeMem)
	h, rctx := buildItemTestHandlerWithRepo(t, c1, cachedItems)
	h.sendCallbackFn = nil
	rctx.Connection.SetTransport(&fix44Transport{kind: "ws"})
	_ = h.gameData.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":5834,"name":"Ma Tâm (X) [Đỏ]","type":550,"use_type":1,"propl_num":1896,"price":100,"stack_max":99}`),
	})
	_ = h.gameData.GetCache().LoadTable("TBL_CREATUREH_HEART", []json.RawMessage{
		json.RawMessage(`{"id":1896,"name":"X","type":6,"color":5}`),
	})
	g := &fix118HandlerMHGranter{}
	h.itemService.SetMonsterHeartService(g)

	tradeSvc := apptrade.NewService(tradeChars, cachedItems, fix123TradePets{memrepo.NewPets()}, zap.NewNop())
	if _, err := tradeSvc.StartTrade(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := tradeSvc.LockTrade(ctx, 1, &apptrade.LockInput{ItemIDs: map[int]int64{1: 803}}); err != nil {
		t.Fatal(err)
	}
	if _, err := tradeSvc.LockTrade(ctx, 2, &apptrade.LockInput{}); err != nil {
		t.Fatal(err)
	}
	if _, err := tradeSvc.ConfirmTrade(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := tradeSvc.ConfirmTrade(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if got, err := cachedItems.FindByID(ctx, 803); got != nil || !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("traded original item 803 still accessible: got=%+v err=%v", got, err)
	}
	_, _ = h.UseItem(rctx, []interface{}{float64(1), float64(-1), float64(803)})
	if g.count != 0 {
		t.Fatalf("traded old item ID was reusable: count=%d", g.count)
	}
	if err := pc.SaveAndEvict(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := pc.SaveAndEvict(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if total := tradeMem.Total(5834); total != 2 {
		t.Fatalf("total template 5834 after trade = %d, want 2", total)
	}
}
