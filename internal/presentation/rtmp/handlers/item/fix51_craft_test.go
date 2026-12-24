// FIX_51: make, material and gem tabs. A refused or failed step costs nothing, a paid step gives exactly one result.
package item

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
)

type fix51Wire struct {
	mu   sync.Mutex
	kind string
	sent map[string]int
}

func (w *fix51Wire) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sent[method]++
	return nil
}
func (w *fix51Wire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *fix51Wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix51Wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix51Wire) Kind() string                                          { return w.kind }
func (w *fix51Wire) Close() error                                          { return nil }
func (w *fix51Wire) count(method string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sent[method]
}

type fix51Bench struct {
	t     *testing.T
	h     *Handler
	ctx   *infrartmp.RPCContext
	char  *domainchar.Character
	items *memrepo.Items
	wire  *fix51Wire
}

func newFix51Bench(t *testing.T, kind string, items ...*domainitem.Item) *fix51Bench {
	t.Helper()
	char := &domainchar.Character{ID: 1, Name: "Thợ Rèn", Level: 120, Money: 1_000_000, SelectedMoneyType: 2, Gold: 1000, SelectedGoldType: 4}
	repo := memrepo.NewItems(items...)
	h, ctx := buildItemTestHandlerWithRepo(t, char, repo)
	var gear, goods []json.RawMessage
	add := func(rows *[]json.RawMessage, row interface{}) {
		raw, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		*rows = append(*rows, raw)
	}
	sword := models.EquiptTemplateTemplate{ID: 3000, Name: "Kiếm", Kind: 1, Position: 6, ReqLevel: 70, Makable: 1, StackMax: 1, HoleNum: 10, NextEquTid: 3001,
		RequireItem1: 41, RequireNum1: 2, RequireItem2: 42, RequireNum2: 2, RequireItem3: 43, RequireNum3: 2,
		MainProp1: 4, MainPropNum1: 100, MainProp2: 1, MainPropNum2: 200, Prop1: 8, PropNum1: 10, Prop2: 13, PropNum2: 10, BindPropNum: 20, ActivePropNum: 6}
	next := sword
	next.ID, next.ReqLevel, next.NextEquTid, next.MainPropNum1 = 3001, 80, 0, 200
	event := sword
	event.ID, event.Makable = 3002, 0
	add(&gear, sword)
	add(&gear, next)
	add(&gear, event)
	for id := int64(41); id <= 43; id++ {
		add(&goods, models.ItemTemplateTemplate{ID: id, Name: "Vải", Kind: 6, Type: 1, StackMax: 99})
	}
	add(&goods, models.ItemTemplateTemplate{ID: 50, Name: "Đá sao", Kind: 5, Type: 504, StackMax: 99})
	add(&goods, models.ItemTemplateTemplate{ID: 60, Name: "Ngọc 1", Kind: 5, Type: 503, Gold: 50, NextJewelTid: 61, StackMax: 99})
	add(&goods, models.ItemTemplateTemplate{ID: 61, Name: "Ngọc 2", Kind: 5, Type: 503, Gold: 100, Color: 1, StackMax: 99})
	add(&goods, models.ItemTemplateTemplate{ID: 1660, Name: "Đá hồn", Kind: 5, Type: 1, StackMax: 99})
	if err := h.gameData.GetCache().LoadTable(models.TableEquiptTemplate, gear); err != nil {
		t.Fatal(err)
	}
	if err := h.gameData.GetCache().LoadTable(models.TableItemTemplate, goods); err != nil {
		t.Fatal(err)
	}
	wire := &fix51Wire{kind: kind, sent: map[string]int{}}
	ctx.Connection.SetTransport(wire)
	return &fix51Bench{t: t, h: h, ctx: ctx, char: char, items: repo, wire: wire}
}

func fixedCraftRoll(t *testing.T, value float64) {
	t.Helper()
	old := craftRoll
	craftRoll = func() float64 { return value }
	t.Cleanup(func() { craftRoll = old })
}

func fix51Mat(id int64, tid, count, color int) *domainitem.Item {
	return &domainitem.Item{ID: id, CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag,
		SlotIndex: int(id), StackCount: count, ColorCode: color, Properties: map[string]interface{}{}}
}

func fix51Mats(count, color int) []*domainitem.Item {
	return []*domainitem.Item{fix51Mat(11, 41, count, color), fix51Mat(12, 42, count, color), fix51Mat(13, 43, count, color)}
}

func fix51Refs(flag string) map[string]interface{} {
	refs := map[string]interface{}{}
	for slot, id := range map[string]float64{"1": 11, "2": 12, "3": 13} {
		refs[slot] = map[string]interface{}{"idx": id, flag: false}
	}
	return refs
}

func (b *fix51Bench) reply(raw interface{}, err error) map[string]interface{} {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
	out, _ := raw.(map[string]interface{})
	return out
}

func (b *fix51Bench) crafted(templateID int) []*domainitem.Item {
	all, _ := b.items.FindByCharacterID(context.Background(), 1)
	var out []*domainitem.Item
	for _, it := range all {
		if it.TemplateID == templateID {
			out = append(out, it)
		}
	}
	return out
}

func TestFIX51_MakeSignsPaysAndRefusesForgedTemplates(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		b := newFix51Bench(t, kind, fix51Mats(3, 3)...)
		if out := b.reply(b.h.NewMake(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3002)})); out["flag"] != false || b.items.Total(41) != 3 {
			t.Fatalf("%s: a piece that is not in the craft list was made: %v", kind, out)
		}
		if out := b.reply(b.h.GetMakeColor(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3000)})); out["canMake"] != true {
			t.Fatalf("%s: preview %v", kind, out)
		}
		if out := b.reply(b.h.NewMake(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3000)})); out["flag"] != true {
			t.Fatalf("%s: make %v", kind, out)
		}
		made := b.crafted(3000)
		if len(made) != 1 || made[0].Properties["maker"] != "Thợ Rèn" || made[0].ColorCode <= 0 || b.items.Total(41) != 1 {
			t.Fatalf("%s: made %+v, left %d", kind, made, b.items.Total(41))
		}
		if b.wire.count("onAddCharactorSlot") == 0 {
			t.Fatalf("%s: the new piece was not shown: %v", kind, b.wire.sent)
		}
		if out := b.reply(b.h.NewMake(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3000)})); out["flag"] != false || b.items.Total(41) != 1 {
			t.Fatalf("%s: one material short must cost nothing: %v", kind, out)
		}
	}
}

func TestFIX51_MakeReturnsMaterialsWhenBagIsFullOrStorageFails(t *testing.T) {
	b := newFix51Bench(t, "ws", fix51Mats(3, 3)...)
	b.items.FillBag(1, 50, 400)
	if out := b.reply(b.h.NewMake(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3000)})); out["flag"] != false {
		t.Fatalf("full bag: %v", out)
	}
	if len(b.crafted(3000)) != 0 || b.items.Total(41) != 3 || b.items.Total(43) != 3 {
		t.Fatal("full bag took materials")
	}
	for step := 1; step <= 5; step++ {
		b = newFix51Bench(t, "ws", fix51Mats(3, 3)...)
		b.items.FailNext(step)
		out := b.reply(b.h.NewMake(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3000)}))
		made, left := len(b.crafted(3000)), b.items.Total(41)+b.items.Total(42)+b.items.Total(43)
		if out["flag"] == true && (made != 1 || left != 3) || out["flag"] != true && (made != 0 || left != 9) {
			t.Fatalf("storage failure at write %d: reply %v, made %d, materials %d", step, out, made, left)
		}
	}
}

func TestFIX51_MakeInParallelNeverDuplicates(t *testing.T) {
	b := newFix51Bench(t, "ws", fix51Mats(4, 3)...)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = b.h.NewMake(b.ctx, []interface{}{fix51Refs("tempBagFlag"), float64(3000)})
		}()
	}
	wg.Wait()
	if made := len(b.crafted(3000)); made != 2 || b.items.Total(41) != 0 {
		t.Fatalf("made %d from materials for 2, left %d", made, b.items.Total(41))
	}
}

func TestFIX51_CombineMaterialsAndGems(t *testing.T) {
	b := newFix51Bench(t, "rtmp", fix51Mat(11, 41, 11, 1), fix51Mat(12, 60, 7, 0), fix51Mat(13, 61, 5, 0), fix51Mat(14, 42, 5, 5))
	fixedCraftRoll(t, 0)
	out := b.reply(b.h.MaterialMixAll(b.ctx, []interface{}{float64(5), float64(11), false}))
	if out["flag"] != true || out["finalNum"] != float64(2) || out["num"] != float64(1) {
		t.Fatalf("mix all: %v", out)
	}
	made := 0
	for _, it := range b.crafted(41) {
		if it.ColorCode == 2 {
			made += it.StackCount
		}
	}
	if made != 2 {
		t.Fatalf("next grade count %d", made)
	}
	if out = b.reply(b.h.JewelUpdateOne(b.ctx, []interface{}{float64(5), float64(12), false})); out["flag"] != true || b.items.Total(61) != 6 || b.items.Total(60) != 2 {
		t.Fatalf("gem: %v", out)
	}
	if out = b.reply(b.h.JewelUpdateOne(b.ctx, []interface{}{float64(5), float64(13), false})); out["flag"] != false || b.items.Total(61) != 6 {
		t.Fatalf("top gem must be refused: %v", out)
	}
	if out = b.reply(b.h.MaterialMixOne(b.ctx, []interface{}{float64(5), float64(14), false})); out["flag"] != false || b.items.Total(42) != 5 {
		t.Fatalf("top material must be refused: %v", out)
	}
	fixedCraftRoll(t, 0.999)
	b = newFix51Bench(t, "ws", fix51Mat(11, 41, 4, 1))
	if out = b.reply(b.h.MaterialMixOne(b.ctx, []interface{}{float64(4), float64(11), false})); out["flag"] != false || b.items.Total(41) != 0 {
		t.Fatalf("a failed mix uses the materials: %v", out)
	}
}
