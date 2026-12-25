// FIX_51: divine artifacts end to end on in-memory storage: real stone ids, prices of the client, refunds, and the stats a
// worn piece really gives.
package magicweapon

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type forge struct {
	t     *testing.T
	ctx   context.Context
	svc   *Service
	item  *appitem.Service
	items *memrepo.Items
	chars *memrepo.Characters
}

func newForge(t *testing.T, spirit int64, items ...*domainitem.Item) *forge {
	t.Helper()
	stages := make([]string, 0, 50)
	for level := 1; level <= 50; level++ {
		stages = append(stages, fmt.Sprintf(`{"id":%d,"tid":700,"level":%d,"item_num":%d,"spirit_num":1000,"rate":50,"prop_num1":%d,"prop_num2":%d}`,
			level, level, 1+level/10, 900+level*22, 90+level*11/5))
	}
	data := memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":700,"name":"Kiếm Thần","kind":8,"type":800,"position":15,"mainProp1":1,"mainPropNum1":1000,"mainProp2":11,"mainPropNum2":100,"artifactSkill":"4879|7-2|7-3|7-4","stackMax":1}`,
			`{"id":701,"name":"Đao Thần","kind":8,"type":800,"position":15,"mainProp1":1,"mainPropNum1":1000,"mainProp2":11,"mainPropNum2":100,"stackMax":1}`,
			`{"id":710,"name":"Ấn Phụ","kind":8,"type":801,"position":16,"color":2,"stackMax":1}`,
		},
		"TBL_ITEM_TEMPLATE": {
			`{"id":2330,"name":"Thâm Lam Tinh","kind":5,"stackMax":99}`, `{"id":2331,"name":"Thâm Hồng Tinh","kind":5,"stackMax":99}`,
			`{"id":2356,"name":"Hoán Thần Thạch","kind":5,"stackMax":99}`, `{"id":3228,"name":"Tinh Hồn Thạch","kind":5,"stackMax":99}`,
			`{"id":4758,"name":"Pha Lê Thần Giới","kind":5,"stackMax":99}`, `{"id":3740,"name":"Đá Tẩy Luyện","kind":5,"stackMax":999}`,
			`{"id":3849,"name":"Gói thần khí phụ","kind":5,"stackMax":99}`, `{"id":510,"name":"Túi Quà Thẻ Kim Cương","kind":5,"type":1,"stackMax":99}`,
		},
		"TBL_ARTIFACT": stages,
		"TBL_SKILL": {
			`{"id":9001,"name":"Cũ","level":4,"use_env":5}`, `{"id":9002,"name":"Mới","level":1,"use_env":5}`, `{"id":9003,"name":"Cao","level":2,"use_env":5}`,
		},
	})
	char := &domainchar.Character{ID: 1, Name: "Luyện", Level: 99, Gold: 100, SelectedGoldType: 4, Spirituality: strconv.FormatInt(spirit, 10)}
	f := &forge{t: t, ctx: context.Background(), items: memrepo.NewItems(items...), chars: memrepo.NewCharacters(char)}
	f.item = appitem.NewService(f.items, zap.NewNop())
	f.item.SetCharacterRepository(f.chars)
	f.item.SetGameDataManager(data)
	f.svc = NewService(f.item, data, zap.NewNop())
	return f
}

func (f *forge) spirit() int64 {
	points, _ := strconv.ParseInt(f.chars.Get(1).Spirituality, 10, 64)
	return points
}

func artifactOf(id int64, tid, level, hp, speed int) *domainitem.Item {
	return &domainitem.Item{ID: id, CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id),
		StackCount: 1, IsBound: true, StarLevel: level, ColorCode: 3,
		Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": hp, "mainProp2": 11, "mainPropNum2": speed, "upgradeNum": level}}
}

func stones(id int64, tid, count int) *domainitem.Item {
	return &domainitem.Item{ID: id, CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count}
}

func TestFIX51_UpgradePriceLimitsAndGrowth(t *testing.T) {
	worn := artifactOf(10, 700, 0, 500, 50)
	worn.SlotType, worn.SlotIndex = domainitem.SlotTypeEquipped, domainmw.SlotPositionMain-1
	f := newForge(t, 1_192_000, worn)
	before := f.item.AggregateEquipmentStats(f.ctx, 1)
	for level := 1; level <= 2; level++ {
		if out, err := f.svc.Upgrade(f.ctx, 1, 10); err != nil || !out.Worn || out.Gear.StarLevel != level {
			t.Fatalf("level %d: %+v %v", level, out, err)
		}
	}
	after := f.item.AggregateEquipmentStats(f.ctx, 1)
	hp := domainchar.EquipmentPropToStat(1)
	if f.spirit() != 400_000 || before.Flat[hp] != 500 || after.Flat[hp] != 1450 {
		t.Fatalf("spirit %d, HP %d -> %d want 400000, 500 -> 1450", f.spirit(), before.Flat[hp], after.Flat[hp])
	}
	if got := f.items.Get(10); domainmw.PropInt(got, "mainPropNum1") != 500 {
		t.Fatalf("the base number was rewritten: %v", got.Properties)
	}
	if _, err := f.svc.Upgrade(f.ctx, 1, 10); err == nil || f.spirit() != 400_000 {
		t.Fatal("an unpaid level was given")
	}
	loose := artifactOf(11, 700, 0, 500, 50)
	loose.IsBound = false
	f = newForge(t, 1<<40, artifactOf(10, 700, 16, 500, 50), artifactOf(12, 700, 20, 500, 50), loose)
	for id, want := range map[int64]int{10: UpgradeRefused, 11: UpgradeUnbound, 12: UpgradeTopLevel} {
		if _, err := f.svc.Upgrade(f.ctx, 1, id); err == nil || UpgradeFailType(err) != want {
			t.Fatalf("item %d: %v want type %d", id, err, want)
		}
	}
}

func TestFIX51_RepairUsesTheRealStoneAndBrokenPiecesGiveNothing(t *testing.T) {
	worn := artifactOf(10, 700, 0, 500, 50)
	worn.SlotType, worn.SlotIndex = domainitem.SlotTypeEquipped, domainmw.SlotPositionMain-1
	empty, full := 0, 100
	worn.Durability, worn.MaxDurability = &empty, &full
	f := newForge(t, 0, worn, stones(20, domainmw.StoneRepair, 2), stones(21, 510, 5))
	hp := domainchar.EquipmentPropToStat(1)
	if got := f.item.AggregateEquipmentStats(f.ctx, 1).Flat[hp]; got != 0 {
		t.Fatalf("a broken piece gives %d HP", got)
	}
	if _, err := f.svc.Repair(f.ctx, 1, 10, 21); err == nil || f.items.Total(510) != 5 {
		t.Fatal("item 510 is a gift bag, not a repair stone")
	}
	out, err := f.svc.Repair(f.ctx, 1, 10, 20)
	if err != nil || out.StoneLeft != 1 || *f.items.Get(10).Durability != 100 {
		t.Fatalf("repair: %+v %v", out, err)
	}
	if got := f.item.AggregateEquipmentStats(f.ctx, 1).Flat[hp]; got != 500 {
		t.Fatalf("repaired piece gives %d HP", got)
	}
	if _, err = f.svc.Repair(f.ctx, 1, 10, 20); err == nil || f.items.Total(domainmw.StoneRepair) != 1 {
		t.Fatal("a full piece took a stone")
	}
}

func TestFIX51_TransferKeepsTheTargetAndRefundsOnFailure(t *testing.T) {
	build := func() *forge {
		return newForge(t, 100_000, artifactOf(10, 700, 2, 300, 30), artifactOf(11, 700, 0, 800, 80), artifactOf(12, 701, 0, 900, 90), stones(20, domainmw.StoneTrans, 1))
	}
	f := build()
	if _, err := f.svc.Transfer(f.ctx, 1, 10, 12, 20); err == nil {
		t.Fatal("another kind of artifact was accepted")
	}
	if _, err := f.svc.Transfer(f.ctx, 1, 11, 10, 20); err == nil {
		t.Fatal("a target with higher numbers was accepted")
	}
	if _, err := f.svc.Transfer(f.ctx, 1, 10, 11, 20); err != nil {
		t.Fatal(err)
	}
	target := f.items.Get(10)
	if f.items.Get(11) != nil || domainmw.PropInt(target, "mainPropNum1") != 800 || target.StarLevel != 2 || f.spirit() != 20_800 {
		t.Fatalf("target %+v spirit %d", target, f.spirit())
	}
	for step := 1; step <= 3; step++ {
		f = build()
		f.items.FailNext(step)
		if _, err := f.svc.Transfer(f.ctx, 1, 10, 11, 20); err == nil {
			t.Fatalf("write %d: no error", step)
		}
		if f.items.Get(11) == nil && len(f.pieces(700)) != 2 || f.spirit() != 100_000 || f.items.Total(domainmw.StoneTrans) != 1 {
			t.Fatalf("write %d: pieces %d spirit %d", step, len(f.pieces(700)), f.spirit())
		}
	}
}

func (f *forge) pieces(templateID int) []*domainitem.Item {
	all, _ := f.items.FindByCharacterID(f.ctx, 1)
	var out []*domainitem.Item
	for _, it := range all {
		if it.TemplateID == templateID {
			out = append(out, it)
		}
	}
	return out
}

func TestFIX51_StageIsPaidStepByStep(t *testing.T) {
	f := newForge(t, 10_000, artifactOf(10, 700, 20, 900, 90), artifactOf(11, 700, 20, 880, 90), artifactOf(12, 700, 19, 900, 90), stones(20, domainmw.StoneStageEight, 9))
	for _, id := range []int64{11, 12} {
		if _, err := f.svc.Stage(f.ctx, 1, id, 20); err == nil || f.spirit() != 10_000 {
			t.Fatalf("piece %d does not qualify", id)
		}
	}
	f.svc.SetRoll(func() float64 { return 0.52 })
	res, err := f.svc.Stage(f.ctx, 1, 10, 20)
	if err != nil || res.Success || res.FlagStr != `{"stageAdd":5}` || f.spirit() != 9_000 || res.StoneLeft != 8 {
		t.Fatalf("failed step: %+v %v spirit %d", res, err, f.spirit())
	}
	res, err = f.svc.Stage(f.ctx, 1, 10, 20)
	if err != nil || !res.Success || domainmw.PropInt(res.Gear, "mainPropNum1") != 922 || res.FlagStr != `{"stageAdd":0}` {
		t.Fatalf("second step: %+v %v", res, err)
	}
	if tier := domainmw.Tier(2000, 1000); tier != 8 || domainmw.Tier(922, 1000) != 7 {
		t.Fatalf("tier %d", tier)
	}
}

func TestFIX51_ResetPropAndSkill(t *testing.T) {
	gear := artifactOf(10, 700, 5, 310, 31)
	gear.Properties["t2"] = 9001
	f := newForge(t, 80_000, gear, stones(20, domainmw.StoneProp, 10), stones(21, domainmw.StoneSkill, 1))
	f.svc.SetRoll(func() float64 { return 0.999 })
	if hp, speed, err := f.svc.ResetPropMax(f.ctx, 1, 10); err != nil || hp != 900 || speed != 90 {
		t.Fatalf("max %d %d %v", hp, speed, err)
	}
	preview, out, err := f.svc.ResetProp(f.ctx, 1, 10, 20)
	if err != nil || preview.NewHP != 900 || out.StoneLeft != 5 || f.spirit() != 40_000 || domainmw.PropInt(f.items.Get(10), "mainPropNum1") != 310 {
		t.Fatalf("preview %+v %v spirit %d", preview, err, f.spirit())
	}
	if _, _, err = f.svc.ApplyReset(f.ctx, 1); err != nil || domainmw.PropInt(f.items.Get(10), "mainPropNum1") != 900 {
		t.Fatalf("apply %v", err)
	}
	if again, _, _ := f.svc.ApplyReset(f.ctx, 1); again != nil {
		t.Fatal("one roll was applied twice")
	}
	if _, _, err = f.svc.ResetSkill(f.ctx, 1, 10, 21, 3); err == nil || f.items.Total(domainmw.StoneSkill) != 1 {
		t.Fatal("an empty position was reset")
	}
	if id, _, err := f.svc.ResetSkill(f.ctx, 1, 10, 21, 2); err != nil || id != 4836 {
		t.Fatalf("new skill %d %v, want the last one of the first pool", id, err)
	}
}

func TestFIX51_ResolvePieceAndPacks(t *testing.T) {
	f := newForge(t, 0, artifactOf(10, 700, 2, 300, 30), stones(20, 3849, 4), stones(21, 510, 4))
	f.svc.SetRoll(func() float64 { return 0.9 })
	if _, err := f.svc.Resolve(f.ctx, 1, 10, false); err != nil || f.spirit() != 316_800 || f.items.Total(domainmw.StoneRepair) != 1 {
		t.Fatalf("piece: %v spirit %d", err, f.spirit())
	}
	if res, err := f.svc.Resolve(f.ctx, 1, 20, true); err != nil || res.Count != 4 || f.items.Total(domainmw.StoneRepair) != 5 || f.items.Total(3849) != 0 {
		t.Fatalf("packs: %+v %v", res, err)
	}
	if _, err := f.svc.Resolve(f.ctx, 1, 21, true); err == nil || f.items.Total(510) != 4 {
		t.Fatal("another item was resolved as a pack")
	}
}

func TestFIX51_RefineKeepsLockedLinesAndCountsInStats(t *testing.T) {
	sub := artifactOf(10, 710, 0, 0, 0)
	sub.Properties = map[string]interface{}{"flag": `{"succ0":{"propType":1,"propVal":1500},"succ1":{"propType":4,"propVal":400}}`}
	sub.SlotType, sub.SlotIndex = domainitem.SlotTypeEquipped, domainmw.SlotPositionSub1-1
	f := newForge(t, 0, sub, stones(20, domainmw.StoneSuccinct, 2))
	keep := [3]bool{true, false, true}
	if _, err := f.svc.Refine(f.ctx, 1, 10, keep, false, false); err == nil || f.items.Total(domainmw.StoneSuccinct) != 2 {
		t.Fatal("two open lines and one lock cost three stones")
	}
	if _, err := f.svc.Refine(f.ctx, 1, 10, keep, true, true); err == nil {
		t.Fatal("ten rounds without VIP")
	}
	f.svc.SetRoll(func() float64 { return 0 })
	res, err := f.svc.Refine(f.ctx, 1, 10, keep, true, false)
	if err != nil || f.chars.Get(1).Gold != 95 || res.Rounds[0].Succ0.PropVal != 1500 || res.Rounds[0].Succ1.PropType != 1 || res.Rounds[0].Succ2 != nil {
		t.Fatalf("round %+v %v gold %d", res.Rounds, err, f.chars.Get(1).Gold)
	}
	if _, _, err = f.svc.ConfirmRefine(f.ctx, 1, true, 0); err != nil {
		t.Fatal(err)
	}
	if got := f.item.AggregateEquipmentStats(f.ctx, 1).Flat[domainchar.EquipmentPropToStat(1)]; got != 2700 {
		t.Fatalf("refined lines give %d HP want 2700", got)
	}
	if line, _, err := f.svc.OpenLine(f.ctx, 1, 10, 2); err != nil || line == nil || f.chars.Get(1).Gold != 75 {
		t.Fatalf("third line %+v %v", line, err)
	}
	if _, _, err = f.svc.OpenLine(f.ctx, 1, 10, 2); err == nil || f.chars.Get(1).Gold != 75 {
		t.Fatal("an open line was sold again")
	}
}

func TestFIX51_VipRefineCostsTenRounds(t *testing.T) {
	sub := artifactOf(10, 710, 0, 0, 0)
	sub.Properties = map[string]interface{}{"flag": `{"succ0":{"propType":1,"propVal":1500}}`}
	f := newForge(t, 0, sub, stones(20, domainmw.StoneSuccinct, 15))
	char := f.chars.Get(1)
	until := time.Now().Add(time.Hour)
	char.VIPType, char.VIPExpiresAt = 1, &until
	if err := f.chars.Update(f.ctx, char); err != nil {
		t.Fatal(err)
	}
	res, err := f.svc.Refine(f.ctx, 1, 10, [3]bool{false, true, true}, false, true)
	if err != nil || len(res.Rounds) != 10 || f.items.Total(domainmw.StoneSuccinct) != 5 {
		t.Fatalf("rounds %d %v stones %d", len(res.Rounds), err, f.items.Total(domainmw.StoneSuccinct))
	}
	want := res.Rounds[7].Succ0.PropVal
	if flag, _, err := f.svc.ConfirmRefine(f.ctx, 1, true, 7); err != nil || flag.Succ0.PropVal != want {
		t.Fatalf("picked round %+v %v", flag, err)
	}
}
