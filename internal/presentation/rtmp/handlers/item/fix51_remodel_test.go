// FIX_51: all pages of the remodel tab, on Flash and H5, with worn gear: rules, price, refund and the stat push.
package item

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
)

func fix51Gear(quality, star int, props map[string]interface{}) *domainitem.Item {
	color := domainitem.EquipmentColorCodeFromQuality(quality)
	all := map[string]interface{}{"q": quality, "quality": quality, "preNameType": (quality-1)%5 + 1, "upgradeNum": star, "element": 2,
		"mainProp1": 4, "mainPropNum1": 100, "mainProp2": 1, "mainPropNum2": 200}
	for key, value := range props {
		all[key] = value
	}
	return &domainitem.Item{ID: 100, CharacterID: 1, TemplateID: 3000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
		SlotIndex: 5, StackCount: 1, IsBound: true, ColorCode: color, StarLevel: star, Properties: all}
}

func TestFIX51_RemodelPagesRefreshWornGear(t *testing.T) {
	sure := []interface{}{float64(1)}
	single := func(id float64) []interface{} { return []interface{}{float64(100), id, false} }
	recipe := map[string]interface{}{"e": float64(100)}
	for slot, ref := range fix51Refs("flag") {
		recipe["i"+slot] = ref
	}
	pages := []struct {
		name  string
		price int64
		run   func(*fix51Bench) (interface{}, error)
		apply func(*fix51Bench) (interface{}, error)
	}{
		{"name", 10000, func(b *fix51Bench) (interface{}, error) { return b.h.ChangeName(b.ctx, single(13)) }, nil},
		{"element", 30000, func(b *fix51Bench) (interface{}, error) { return b.h.ChangeElement(b.ctx, single(11)) }, func(b *fix51Bench) (interface{}, error) { return b.h.SureChangeElement(b.ctx, sure) }},
		{"bind", 30000, func(b *fix51Bench) (interface{}, error) { return b.h.ChangeBind(b.ctx, single(12)) }, func(b *fix51Bench) (interface{}, error) { return b.h.SureChangeBind(b.ctx, sure) }},
		{"soul", 50000, func(b *fix51Bench) (interface{}, error) {
			return b.h.ChangeSoul(b.ctx, []interface{}{float64(100), float64(14), float64(1)})
		}, func(b *fix51Bench) (interface{}, error) { return b.h.SureChangeSoul(b.ctx, sure) }},
		{"prefix", 49000, func(b *fix51Bench) (interface{}, error) { return b.h.ChangePrefix(b.ctx, []interface{}{recipe}) }, func(b *fix51Bench) (interface{}, error) { return b.h.SureChangePrefix(b.ctx, sure) }},
		{"level", 64000, func(b *fix51Bench) (interface{}, error) { return b.h.ChangeLevel(b.ctx, []interface{}{recipe}) }, nil},
	}
	for _, kind := range []string{"rtmp", "ws"} {
		for _, page := range pages {
			build := func(bound bool) *fix51Bench {
				gear := fix51Gear(20, 3, map[string]interface{}{"activeProp": 1, "activePropNum": 2, "t1": 60})
				gear.IsBound = bound
				return newFix51Bench(t, kind, append(fix51Mats(3, 4), gear, fix51Mat(14, 1660, 3, 0))...)
			}
			if page.name != "prefix" {
				loose := build(false)
				if out := loose.reply(page.run(loose)); out["f"] != false || loose.char.Money != 1_000_000 || loose.items.Total(41)+loose.items.Total(42)+loose.items.Total(43) != 9 {
					t.Fatalf("%s/%s: unbound gear %v money %d", kind, page.name, out, loose.char.Money)
				}
			}
			b := build(true)
			if out := b.reply(page.run(b)); out["f"] != true {
				t.Fatalf("%s/%s: %v", kind, page.name, out)
			}
			if paid := 1_000_000 - b.char.Money; paid != page.price {
				t.Fatalf("%s/%s: paid %d want %d", kind, page.name, paid, page.price)
			}
			if page.apply != nil {
				if out := b.reply(page.apply(b)); out["f"] == false || out["f"] == "false" {
					t.Fatalf("%s/%s: confirm %v", kind, page.name, out)
				}
				if out := b.reply(page.apply(b)); out["f"] != false && out["f"] != "false" {
					t.Fatalf("%s/%s: one payment was applied twice: %v", kind, page.name, out)
				}
			}
			if b.wire.count("onAddCharactorSlot") == 0 || b.wire.count("onEquipActiveList") == 0 {
				t.Fatalf("%s/%s: worn gear not refreshed: %v", kind, page.name, b.wire.sent)
			}
			after := b.items.Get(100)
			if craftDisplayInt(after.Properties["t1"]) != 60 || !after.IsEquipped() {
				t.Fatalf("%s/%s: gem or place lost: %+v", kind, page.name, after)
			}
			wantStar := map[string]int{"prefix": 2}[page.name]
			if wantStar == 0 {
				wantStar = 3
			}
			if after.StarLevel != wantStar {
				t.Fatalf("%s/%s: star %d want %d", kind, page.name, after.StarLevel, wantStar)
			}
			if page.name == "level" && after.TemplateID != 3001 {
				t.Fatalf("level: template %d", after.TemplateID)
			}
		}
	}
}

func TestFIX51_RemodelGivesEverythingBackWhenSavingFails(t *testing.T) {
	recipe := map[string]interface{}{"e": float64(100)}
	for slot, ref := range fix51Refs("flag") {
		recipe["i"+slot] = ref
	}
	for step := 1; step <= 4; step++ {
		b := newFix51Bench(t, "ws", append(fix51Mats(3, 4), fix51Gear(20, 3, nil))...)
		b.items.FailNext(step)
		out := b.reply(b.h.ChangeLevel(b.ctx, []interface{}{recipe}))
		left := b.items.Total(41) + b.items.Total(42) + b.items.Total(43)
		if out["f"] != false || left != 9 || b.char.Money != 1_000_000 || b.items.Get(100).TemplateID != 3000 {
			t.Fatalf("failure at write %d: %v materials %d money %d", step, out, left, b.char.Money)
		}
	}
}

func TestFIX51_HoleGemAndRemoval(t *testing.T) {
	gem := fix51Mat(12, 60, 1, 0)
	gem.IsBound = true
	b := newFix51Bench(t, "ws", fix51Gear(20, 0, nil), fix51Mat(11, 50, 4, 0), gem)
	b.h.gameData.GetItem(50).Type = 600
	for hole := 1; hole <= 3; hole++ {
		out := b.reply(b.h.HoleDig(b.ctx, []interface{}{float64(11), float64(100)}))
		if want := hole <= 2; out["flag"] != want {
			t.Fatalf("hole %d: %v", hole, out)
		}
	}
	if b.items.Total(50) != 2 {
		t.Fatalf("diamonds left %d, the refused hole must be free", b.items.Total(50))
	}
	placed, err := b.h.JewelSet(b.ctx, []interface{}{float64(100), map[string]interface{}{"1": map[string]interface{}{"idx": float64(12), "tempBagFlag": false}}})
	if err != nil || placed != 1 || b.items.Total(60) != 0 {
		t.Fatalf("set: %v %v", placed, err)
	}
	removed, err := b.h.JewelDel(b.ctx, []interface{}{float64(100), float64(1)})
	if err != nil || removed != true || b.items.Total(60) != 1 || b.char.Gold != 990 {
		t.Fatalf("remove: %v %v gold %d", removed, err, b.char.Gold)
	}
	if removed, _ = b.h.JewelDel(b.ctx, []interface{}{float64(100), float64(1)}); removed != false || b.items.Total(60) != 1 || b.char.Gold != 990 {
		t.Fatal("an empty hole gave a gem")
	}
}

func TestFIX51_StarRateFollowsTheLabelAndBindsWithBoundStone(t *testing.T) {
	for star, want := range map[int]int{0: 100, 2: 90, 7: 30, 9: 30, 10: 0} {
		if got := starSuccessRate(starSuccessRates, star, 5); got != want {
			t.Fatalf("rate at %d stars %d want %d", star, got, want)
		}
	}
	fixedCraftRoll(t, 0)
	stone := fix51Mat(11, 50, 12, 0)
	stone.IsBound = true
	gear := fix51Gear(20, 0, nil)
	gear.IsBound = false
	b := newFix51Bench(t, "rtmp", gear, stone)
	out := b.reply(b.h.StarAll(b.ctx, []interface{}{float64(5), float64(100), float64(10), float64(11)}))
	if after := b.items.Get(100); out["starNum"] != 2 || after.StarLevel != 2 || !after.IsBound || b.items.Total(50) != 2 {
		t.Fatalf("star all: %v %+v", out, after)
	}
	fixedCraftRoll(t, 0.999)
	b = newFix51Bench(t, "ws", fix51Gear(20, 8, nil), fix51Mat(11, 50, 5, 0))
	if out = b.reply(b.h.StarOne(b.ctx, []interface{}{float64(5), float64(100), float64(11)})); out["flag"] != false || b.items.Get(100).StarLevel != 0 {
		t.Fatalf("failure at 8 stars: %v", out)
	}
}

func TestFIX51_ResolveGivesTheTierOfThePreview(t *testing.T) {
	for quality, want := range map[int]int{8: 0, 13: 1, 18: 2, 20: 3, 23: 3} {
		gear := fix51Gear(quality, 0, nil)
		gear.SlotType, gear.SlotIndex = domainitem.SlotTypeBag, 30
		b := newFix51Bench(t, "ws", gear)
		if raw, err := b.h.EquResolve(b.ctx, []interface{}{float64(100), testItemSecondaryPassMD5}); err != nil || raw != true {
			t.Fatalf("quality %d: %v %v", quality, raw, err)
		}
		for tid := 41; tid <= 43; tid++ {
			got := b.crafted(tid)
			if len(got) != 1 || got[0].StackCount != 2 || got[0].ColorCode != want || !got[0].IsBound {
				t.Fatalf("quality %d material %d: %+v want colour %d", quality, tid, got, want)
			}
		}
		if raw, _ := b.h.EquResolve(b.ctx, []interface{}{float64(100), testItemSecondaryPassMD5}); raw != nil {
			t.Fatal("a piece was resolved twice")
		}
	}
	worn := newFix51Bench(t, "ws", fix51Gear(20, 0, nil))
	if raw, _ := worn.h.EquResolve(worn.ctx, []interface{}{float64(100), testItemSecondaryPassMD5}); raw != nil || worn.items.Get(100) == nil {
		t.Fatal("worn gear was resolved")
	}
}
