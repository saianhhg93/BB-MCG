// FIX_43 regression tests of the package RPCs. Every flow runs once as Flash (RTMP) and once as H5 (WebSocket),
// with the award rows of the committed seed.
package item

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/giftseed"
)

const fix43BoxItemID = 900

type fix43Call struct {
	method string
	args   []interface{}
}

type fix43Bench struct {
	t       *testing.T
	mu      sync.Mutex
	calls   []fix43Call
	handler *Handler
	ctx     *rtmp.RPCContext
	char    *domainchar.Character
	repo    *itemTestRepo
	pets    *itemGiftTestPetService
}

func forFlashAndH5(t *testing.T, run func(t *testing.T, protocol string)) {
	t.Helper()
	for name, protocol := range map[string]string{"Flash": "rtmp", "H5": "ws"} {
		t.Run(name, func(t *testing.T) { run(t, protocol) })
	}
}

func newFix43Bench(t *testing.T, protocol string, gold int64, stack int, box models.ItemTemplateTemplate, rows []models.ItemAwardTemplate) *fix43Bench {
	t.Helper()
	b := &fix43Bench{t: t, char: &domainchar.Character{ID: 1, Name: "tester", Level: 100, Gold: gold, BagSlots: 60}, pets: &itemGiftTestPetService{}}
	b.repo = newItemTestRepo(&domainitem.Item{
		ID: fix43BoxItemID, CharacterID: 1, TemplateID: int(box.ID), ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: stack,
	})
	b.handler, b.ctx = buildItemTestHandlerWithRepo(t, b.char, b.repo)
	b.ctx.Connection.GetSession().Protocol = protocol
	if got := b.ctx.Connection.IsWebSocket(); got != (protocol == "ws") {
		t.Fatalf("protocol %s: IsWebSocket = %v", protocol, got)
	}
	b.handler.itemService.SetPetService(b.pets)
	b.handler.sendCallbackFn = func(_ *rtmp.Connection, method string, args ...interface{}) error {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.calls = append(b.calls, fix43Call{method: method, args: args})
		return nil
	}
	box.UseType, box.StackMax = 1, 99
	b.load(models.TableItemTemplate, box)
	for _, row := range rows {
		b.load(models.TableItemAward, row)
		if id := int64(row.AwardID); row.Type == 29 && b.handler.gameData.GetItem(int(id)) == nil {
			b.load(models.TableItemTemplate, models.ItemTemplateTemplate{ID: id, Name: "Vật phẩm " + strconv.FormatInt(id, 10), Type: 508, UseType: 4, StackMax: 99})
		}
	}
	return b
}

func (b *fix43Bench) load(table string, row interface{}) {
	b.t.Helper()
	raw, err := json.Marshal(row)
	if err != nil {
		b.t.Fatalf("marshal %s: %v", table, err)
	}
	if err := b.handler.gameData.GetCache().LoadTable(table, []json.RawMessage{raw}); err != nil {
		b.t.Fatalf("load %s: %v", table, err)
	}
}

func (b *fix43Bench) use() map[string]interface{} {
	b.t.Helper()
	resp, err := b.handler.UseItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID)})
	if err != nil {
		b.t.Fatalf("UseItem: %v", err)
	}
	result, _ := resp.(map[string]interface{})
	return result
}

func (b *fix43Bench) pick(line int) interface{} {
	b.t.Helper()
	resp, err := b.handler.SelMultiItemByIdx(b.ctx, []interface{}{float64(fix43BoxItemID), float64(line)})
	if err != nil {
		b.t.Fatalf("SelMultiItemByIdx: %v", err)
	}
	return resp
}

func (b *fix43Bench) last(method string) []interface{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.calls) - 1; i >= 0; i-- {
		if b.calls[i].method == method {
			return b.calls[i].args
		}
	}
	return nil
}

func (b *fix43Bench) panel() []interface{} {
	b.t.Helper()
	args := b.last("itemMultitoSel")
	if len(args) != 2 {
		b.t.Fatalf("itemMultitoSel args = %#v", args)
	}
	data := args[0].(map[string]interface{})
	if data["packGetNum"] != 1 || args[1] != float64(fix43BoxItemID) {
		b.t.Fatalf("panel header = %#v / %#v", data["packGetNum"], args[1])
	}
	return data["packItemList"].([]interface{})
}

func (b *fix43Bench) boxLeft() int {
	if it := b.repo.items[fix43BoxItemID]; it != nil {
		return it.StackCount
	}
	return 0
}

func (b *fix43Bench) received() map[int]int {
	got := make(map[int]int)
	for id, it := range b.repo.items {
		if id != fix43BoxItemID {
			got[it.TemplateID] += it.StackCount
		}
	}
	return got
}

func rareFeatherBox() models.ItemTemplateTemplate {
	return models.ItemTemplateTemplate{ID: 6672, Name: "Túi Lông Vũ Hiếm Tự Chọn Cấp 5【Trả Phí Và Giới Hạn", Type: 550, Description: "Cần dùng 2550 Vàng để mở, giá gốc 3000 Vàng"}
}

func TestFix43_OrangeWingPanel(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: 3846, Name: "Túi Quà Cánh Cam", Type: 550}, giftseed.Rows(t, giftseed.FairyWings, 3846))
		for id := int64(1676); id <= 1678; id++ {
			b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{ID: id, Name: fmt.Sprintf("Cánh %d", id), Kind: 13, Type: 1300, T: -1})
		}
		b.use()
		lines := b.panel()
		if len(lines) != 3 {
			t.Fatalf("panel has %d lines, want 3", len(lines))
		}
		for i, raw := range lines {
			line := raw.(map[string]interface{})
			if line["ti"] != 19 || line["ii"] != 1676+i || line["q"] != 16 {
				t.Fatalf("line %d = %#v", i, line)
			}
		}
		if got := b.pick(1); got != 0 {
			t.Fatalf("pick = %v, want 0", got)
		}
		if got := b.received(); len(got) != 1 || got[1677] != 1 || b.boxLeft() != 0 {
			t.Fatalf("received %v, boxes left %d", got, b.boxLeft())
		}
		for id, it := range b.repo.items {
			if id != fix43BoxItemID && (it.Properties["color"] != "4" || it.Properties["q"] != nil) {
				t.Fatalf("wing colour %v quality %v, want orange 4 without a quality range", it.Properties["color"], it.Properties["q"])
			}
		}
	})
}

func TestFix43_NestedFeatherBoxChildOpensPanel(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		parent := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: 5036, Name: "Túi Quà Đặc Quyền Lông Vũ Cấp 4", Type: 550}, giftseed.Rows(t, giftseed.AutoMatch, 5036))
		parent.use()
		if got := parent.received(); len(got) != 1 || got[3428] != 1 || parent.boxLeft() != 0 {
			t.Fatalf("parent gave %v", got)
		}
		child := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: 3428, Name: "Túi Quà Lông Vũ Cấp 4", Type: 550}, giftseed.Rows(t, giftseed.AutoMatch, 3428))
		child.use()
		want := child.panel()[2].(map[string]interface{})["ii"].(int)
		if got := child.pick(2); got != 0 {
			t.Fatalf("pick = %v", got)
		}
		if got := child.received(); len(got) != 1 || got[want] != 1 {
			t.Fatalf("child gave %v, want feather %d", got, want)
		}
	})
}

func TestFix43_CentaurBoxGivesPet(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: 4190, Name: "Túi Quà Hắc Nhân Mã", Type: 550, Description: "Chứa 1 Hắc Nhân Mã phẩm chất 1.5"}, giftseed.Rows(t, giftseed.AutoMatch, 4190))
		b.pets.pets = []*domainpet.Pet{{ID: 7, CharacterID: 1, TemplateID: 1672, Name: "Hắc Nhân Mã", Property: map[string]interface{}{"state": 3}}}
		if result := b.use(); result["success"] != true {
			t.Fatalf("result = %#v", result)
		}
		if len(b.pets.templateIDs) != 1 || b.pets.templateIDs[0] != 1672 || b.boxLeft() != 0 {
			t.Fatalf("pets %v, boxes left %d", b.pets.templateIDs, b.boxLeft())
		}
	})
}

func TestFix43_PaidPanelRefusesPoorPlayer(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 2549, 1, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		if result := b.use(); result["success"] != false {
			t.Fatalf("result = %#v", result)
		}
		if b.last("itemMultitoSel") != nil || b.last("onMinusMoney") != nil || b.pick(0) != -1 {
			t.Fatalf("a player without enough gold must not reach the panel")
		}
		if b.char.Gold != 2549 || b.boxLeft() != 1 || len(b.received()) != 0 {
			t.Fatalf("gold %d, boxes %d, items %v", b.char.Gold, b.boxLeft(), b.received())
		}
	})
}

func TestFix43_PaidPanelChargesExactlyOnPick(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 10000, 1, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		b.use()
		lines := b.panel()
		if b.char.Gold != 10000 || b.last("onMinusMoney") != nil {
			t.Fatalf("opening the panel charged the player, gold %d", b.char.Gold)
		}
		want := lines[3].(map[string]interface{})["ii"].(int)
		if got := b.pick(3); got != 0 {
			t.Fatalf("pick = %v, want 0", got)
		}
		if b.char.Gold != 7450 {
			t.Fatalf("gold = %d, want 7450", b.char.Gold)
		}
		if got := b.received(); len(got) != 1 || got[want] != 1 || b.boxLeft() != 0 {
			t.Fatalf("received %v, want feather %d", got, want)
		}
		minus := b.last("onMinusMoney")
		if len(minus) != 4 || minus[1] != "gold" || minus[2] != float64(2550) || minus[3] != float64(7450) {
			t.Fatalf("onMinusMoney = %#v", minus)
		}
	})
}

func TestFix43_PaidPanelCancelIsFree(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 10000, 1, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		b.use()
		if b.pick(999) != -1 || b.pick(-1) != -1 {
			t.Fatal("an unknown line must be refused")
		}
		if b.char.Gold != 10000 || b.boxLeft() != 1 || len(b.received()) != 0 {
			t.Fatalf("cancel cost something: gold %d, boxes %d", b.char.Gold, b.boxLeft())
		}
	})
}

func TestFix43_PaidPanelKeepsGoldWhenBagIsFull(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 10000, 2, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		b.use()
		for slot := 1; slot < 400; slot++ {
			id := int64(10000 + slot)
			b.repo.items[id] = &domainitem.Item{ID: id, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1}
		}
		if got := b.pick(0); got != -1 {
			t.Fatalf("pick with a full bag = %v, want -1", got)
		}
		if b.char.Gold != 10000 || b.boxLeft() != 2 {
			t.Fatalf("full bag cost gold %d, boxes %d", b.char.Gold, b.boxLeft())
		}
	})
}

func TestFix43_PaidPanelConcurrentPicksChargeOnce(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 10000, 1, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		b.use()
		const workers = 12
		results := make([]interface{}, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				results[i], _ = b.handler.SelMultiItemByIdx(b.ctx, []interface{}{float64(fix43BoxItemID), float64(i % 4)})
			}(i)
		}
		wg.Wait()
		wins := 0
		for _, r := range results {
			if r == 0 {
				wins++
			}
		}
		if wins != 1 || b.char.Gold != 7450 || len(b.received()) != 1 {
			t.Fatalf("wins %d, gold %d, items %v", wins, b.char.Gold, b.received())
		}
	})
}

func TestFix43_PaidFixedPackageAsksThenCharges(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		box := models.ItemTemplateTemplate{ID: 5861, Name: "Tinh Hồn Linh Giáp (8)【Tốn Phí】", Type: 550, Description: "Cần dùng 768 Vàng để mở"}
		b := newFix43Bench(t, protocol, 1000, 2, box, giftseed.Rows(t, giftseed.AutoMatch, 5861))
		b.use()
		ask := b.last("usePackageByMoney")
		if len(ask) != 3 || ask[0] != "gold" || ask[1] != float64(768) || b.char.Gold != 1000 || b.boxLeft() != 2 {
			t.Fatalf("confirm = %#v, gold %d", ask, b.char.Gold)
		}
		if ok, err := b.handler.OnUsePackageByMoney(b.ctx, []interface{}{ask[2]}); err != nil || ok != true {
			t.Fatalf("OnUsePackageByMoney = %v, %v", ok, err)
		}
		if got := b.received(); got[2335] != 8 || b.char.Gold != 232 || b.boxLeft() != 1 {
			t.Fatalf("items %v, gold %d, boxes %d", got, b.char.Gold, b.boxLeft())
		}
		if ok, _ := b.handler.OnUsePackageByMoney(b.ctx, []interface{}{ask[2]}); ok != false || b.char.Gold != 232 || b.boxLeft() != 1 {
			t.Fatalf("second opening without gold: %v, gold %d", ok, b.char.Gold)
		}
	})
}

func TestFix43_MoneyRPCRefusesFreeAndChoiceBoxes(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		choice := newFix43Bench(t, protocol, 10000, 1, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		free := newFix43Bench(t, protocol, 10000, 1, models.ItemTemplateTemplate{ID: 194, Name: "Túi Quà Tết", Type: 550}, giftseed.Rows(t, giftseed.AutoMatch, 194))
		for _, b := range []*fix43Bench{choice, free} {
			sid := float64(b.repo.items[fix43BoxItemID].CalculateSID())
			if ok, _ := b.handler.OnUsePackageByMoney(b.ctx, []interface{}{sid}); ok != false || b.char.Gold != 10000 || b.boxLeft() != 1 {
				t.Fatalf("accepted: %v, gold %d, boxes %d", ok, b.char.Gold, b.boxLeft())
			}
		}
	})
}

func TestFix43_BatchOpeningDeliversEveryReward(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 0, 5, models.ItemTemplateTemplate{ID: 5036, Name: "Túi Quà Đặc Quyền Lông Vũ Cấp 4", Type: 550}, giftseed.Rows(t, giftseed.AutoMatch, 5036))
		resp, err := b.handler.UseMultiItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(4)})
		if err != nil {
			t.Fatalf("UseMultiItem: %v", err)
		}
		if result := resp.(map[string]interface{}); result["count"] != 4 || b.received()[3428] != 4 || b.boxLeft() != 1 {
			t.Fatalf("result %#v, items %v, boxes %d", result, b.received(), b.boxLeft())
		}
		paid := newFix43Bench(t, protocol, 99999, 5, rareFeatherBox(), giftseed.Rows(t, giftseed.AutoMatch, 6672))
		if _, err := paid.handler.UseMultiItem(paid.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(4)}); err != nil {
			t.Fatalf("UseMultiItem: %v", err)
		}
		if paid.char.Gold != 99999 || paid.boxLeft() != 5 || len(paid.received()) != 0 {
			t.Fatalf("paid boxes must be opened one at a time")
		}
	})
}

func TestFix43_OrdinaryConsumableKeepsItsOwnPath(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 500, 3, models.ItemTemplateTemplate{ID: 1001, Name: "Bình máu", Type: 501, Kind: 1}, nil)
		b.use()
		if b.last("itemMultitoSel") != nil || b.last("usePackageByMoney") != nil || b.char.Gold != 500 {
			t.Fatalf("an ordinary item was handled as a gift box")
		}
	})
}
