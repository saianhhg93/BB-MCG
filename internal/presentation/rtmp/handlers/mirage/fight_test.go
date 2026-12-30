// Monsters, chests, keys and charms on the floors.
package mirage

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	appmirage "mcgame-server/internal/application/mirage"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/gamedata/predef"
)

func listed(b *bench, mapID, channel int) map[string]interface{} {
	out := map[string]interface{}{}
	b.h.AddTo(out, mapID, channel)
	return out
}

func TestWhatStandsOnAFloor(t *testing.T) {
	b := newBench(t)
	b.now = clock(15, 29, 59)
	want(t, "empty before", len(b.h.Maze.Spawns(1)), 0)
	b.onFloor(1, 1)
	kinds := func(floor int) string {
		n := [3]int{}
		for id := range listed(b, domain.MapOf(floor), 2) {
			switch {
			case strings.HasPrefix(id, "9400"):
				n[0]++
			case strings.HasPrefix(id, "9401"):
				n[1]++
			default:
				n[2]++
			}
		}
		return fmt.Sprint(n)
	}
	want(t, "monsters, chests, envoys", kinds(1), "[5 2 2]")
	want(t, "top has its own envoy", kinds(20), "[5 2 0]")
	want(t, "other channel", len(listed(b, 538, 1)), 0)
	up := listed(b, 538, 2)["940201000"].(map[string]interface{})
	down := listed(b, 538, 2)["940201001"].(map[string]interface{})
	want(t, "envoys apart", fmt.Sprint(up["nid"], up["x"], down["nid"], down["x"]), "2066 900 2067 110")
	b.now = clock(15, 34, 59)
	b.h.Tick(context.Background())
	want(t, "no chests yet", kinds(1), "[5 0 2]")
	b.at(clock(15, 35, 0))
	first := fmt.Sprint(b.h.Maze.Spawns(1))
	b.at(clock(15, 44, 59))
	want(t, "same chests", fmt.Sprint(b.h.Maze.Spawns(1)), first)
	b.at(clock(15, 45, 0))
	want(t, "new chests", b.spies[1].count("onNpcOff[9401010"), 4)
	seen := map[int]bool{}
	for floor := 1; floor <= 20; floor++ {
		for _, sp := range b.h.Maze.Spawns(floor) {
			if appmirage.IsChest(sp.ID) {
				seen[sp.NPCID] = true
			}
		}
	}
	want(t, "kinds", len(seen) >= 3 && seen[domain.ChestNPC], true)
}

func TestWinsPay(t *testing.T) {
	b := newBench(t)
	b.group(1, 2)
	b.onFloor(1, 1, 2, 3)
	b.click(2, b.spawn(1, domain.ImpNPC))
	want(t, "leader only", b.spies[2].count(noteLeader), 1)
	id := b.spawn(1, domain.ImpNPC)
	b.click(1, id+1000)
	want(t, "other floor", b.spies[1].count("không còn ở đây"), 1)
	b.click(1, id)
	want(t, "enemies", fmt.Sprint(len(b.stages[0].enemies), b.stages[0].enemies[0].Level), "4 60")
	b.click(3, id)
	want(t, "taken", b.spies[3].count("Nhóm khác đang giao chiến"), 1)
	b.rolls = []int{49, 0, 69999}
	b.end(true)
	want(t, "loot", fmt.Sprint(b.items.Total(4620), b.items.Total(4617), b.items.Total(4618)), "1 1 0")
	want(t, "shown", b.spies[1].count(", 1 I4620, 1 I4617.")+b.spies[2].count("bạc khóa."), 2)
	exp, silver := predef.BasicGetExp[60], predef.BasicGetMoney[60]/2
	want(t, "exp for both", fmt.Sprint(b.exp(1), b.exp(2)), fmt.Sprint(exp, exp))
	want(t, "silver", b.chars.Get(2).MoneyBind, silver)
	b.click(3, id)
	want(t, "gone", b.spies[3].count("không còn ở đây"), 1)
	b.now = b.now.Add(time.Minute)
	b.click(3, id)
	want(t, "back after a minute", len(b.stages), 2)
	b.end(false, 3)
	want(t, "nothing for losing", b.exp(3), int64(0))
	b.do(3, upFunc)
	want(t, "no way up", b.mapOf(3), 538)
	b.at(b.now.Add(time.Second))
	want(t, "healed", b.chars.Get(3).CurrentHP, 100)
	b.items.FillBag(3, 9999, 400)
	b.rolls = []int{50, 70000}
	b.win(3, 1, domain.ImpNPC)
	want(t, "full bag", b.spies[3].count("1 I4618 (túi đầy nên bị mất)"), 1)
	b.TransportPlayer(6, 538, 0, 0)
	b.click(6, b.spawn(1, domain.ImpNPC))
	want(t, "outsider", b.spies[6].count(noteOutside), 1)
	b.noFight = errTest
	b.click(3, b.spawn(1, domain.ImpNPC))
	b.noFight = nil
	b.click(3, b.spawn(1, domain.ImpNPC))
	want(t, "released", len(b.stages), 4)
	b.now = clock(17, 0, 0)
	before := b.exp(3)
	b.end(true)
	want(t, "late", fmt.Sprint(b.exp(3)-before, b.spies[3].count("đã đóng cửa trước khi")), "0 1")
}

func TestAbandonedFightsFreeTheMonster(t *testing.T) {
	b := newBench(t)
	b.onFloor(1, 1, 2)
	id := b.spawn(1, domain.ImpNPC)
	b.click(1, id)
	b.do(1, leaveYes)
	want(t, "no leaving in a fight", b.mapOf(1), 538)
	b.at(b.now.Add(time.Minute))
	b.click(2, id)
	want(t, "still fought", len(b.stages), 1)
	delete(b.active, 1)
	b.at(b.now.Add(time.Minute))
	b.click(2, id)
	want(t, "free again", len(b.stages), 2)
}

func TestHigherFloorsPayMore(t *testing.T) {
	b := newBench(t)
	b.onFloor(7, 1)
	b.rolls = []int{99, 0}
	b.win(1, 7, domain.GuardNPC)
	b.TransportPlayer(1, 551, 0, 0)
	b.rolls = []int{99, 0}
	b.win(1, 14, domain.EliteNPC)
	want(t, "keys", fmt.Sprint(b.items.Total(4618), b.items.Total(4619)), "1 1")
	want(t, "exp", b.exp(1), 5*predef.BasicGetExp[60])
	want(t, "silver", b.chars.Get(1).MoneyBind, predef.BasicGetMoney[60]+predef.BasicGetMoney[60]*150/100)
	want(t, "first of the floor", domain.FloorOf(b.stages[1].mapID), 14)
}

func TestChests(t *testing.T) {
	b := newBench(t)
	b.group(1, 2, 3)
	b.onFloor(1, 1, 2, 3, 4)
	find := func(npcID int) (floor, id int) {
		for floor := 1; floor <= 20; floor++ {
			for _, sp := range b.h.Maze.Spawns(floor) {
				if sp.NPCID == npcID {
					return floor, sp.ID
				}
			}
		}
		t.Fatal("no chest ", npcID)
		return 0, 0
	}
	put := func(floor int, ids ...int64) {
		for _, id := range ids {
			b.TransportPlayer(id, domain.MapOf(floor), 0, 0)
		}
	}
	floor, bronze := find(2076)
	put(floor, 1, 2, 3, 4)
	b.click(1, bronze)
	want(t, "no key", b.spies[1].count("không có chìa khóa"), 1)
	b.click(2, bronze)
	want(t, "leader only", b.spies[2].count(noteLeader), 1)
	past := map[string]interface{}{"t": b.now.UnixMilli()}
	b.give(1, 4617, 1, past)
	b.click(1, bronze)
	want(t, "expired key", b.spies[1].count("không có chìa khóa"), 2)
	b.give(1, 4619, 2, nil)
	b.give(1, 4618, 2, nil)
	b.items.FillBag(3, 9999, 400)
	b.click(1, bronze)
	want(t, "cheapest key", fmt.Sprint(b.items.Total(4617), b.items.Total(4618), b.items.Total(4619)), "1 1 2")
	want(t, "same for all", fmt.Sprint(b.items.Total(24), b.mail, b.ach), "2 [3:24x1 true] []")
	want(t, "mailed", b.spies[3].count("đã gửi qua thư"), 1)
	want(t, "taken away", listed(b, domain.MapOf(floor), 2)[fmt.Sprint(bronze)] == nil, true)
	b.click(1, bronze)
	want(t, "opened once", b.spies[1].count("không còn nữa"), 1)
	floor, gold := find(2078)
	b.click(1, gold)
	want(t, "other floor", b.items.Total(4619), 2)
	put(floor, 1, 2)
	b.items.FillBag(1, 9999, domainitem.DefaultBagSlots)
	b.rolls = []int{999}
	b.click(1, gold)
	want(t, "full bag keeps the key", fmt.Sprint(b.spies[1].count("Túi đồ đã đầy"), b.items.Total(4619)), "1 2")
	rows, _ := b.items.FindByCharacterID(context.Background(), 1)
	for _, it := range rows {
		if it.TemplateID == 9999 {
			_ = b.items.Delete(context.Background(), it.ID)
		}
	}
	b.rolls = []int{999}
	b.click(1, gold)
	want(t, "gold", fmt.Sprint(b.items.Total(4190), b.items.Total(4619), b.ach), "2 1 [1:6199+1 2:6199+1]")
	want(t, "rare", b.spies[6].count("P1 mở bảo rương trong Ảo Cảnh Tầm Bảo"), 1)
	floor, mystery := find(2079)
	put(floor, 1)
	b.items.FillBag(1, 9999, domainitem.DefaultBagSlots)
	b.click(1, mystery)
	want(t, "the last key makes room", fmt.Sprint(b.items.Total(4619), b.spies[1].count("nhận 5 I4190")), "0 1")
	put(4, 1)
	b.now = clock(15, 55, 0)
	floor, mystery = find(2079)
	put(floor, 4)
	b.give(4, 4618, 1, nil)
	b.click(4, mystery)
	want(t, "silver does not open it", b.spies[4].count("không có chìa khóa"), 1)
	b.give(4, 4619, 1, nil)
	b.give(4, 4617, 1, nil)
	b.items.FillBag(4, 9999, domainitem.DefaultBagSlots)
	b.click(4, mystery)
	want(t, "mystery", b.ach[3], "4:6200+1")
	floor, bronze = find(2076)
	put(floor, 4)
	b.now = clock(16, 5, 0)
	before := b.items.Total(24)
	b.click(4, bronze)
	want(t, "yesterday's chest", b.items.Total(24), before)
}

func TestStrengtheningCharms(t *testing.T) {
	b := newBench(t)
	b.group(1, 2)
	charm := b.give(1, 4620, 3, nil)
	handled, used := b.use(1, charm)
	want(t, "not outside", fmt.Sprint(handled, used), "true false")
	b.onFloor(1, 1, 2, 3)
	key := b.give(1, 4617, 1, nil)
	_, used = b.use(1, key)
	want(t, "key", fmt.Sprint(used, b.spies[1].count("Hãy nhấp vào bảo rương")), "false 1")
	other := b.give(1, 24, 1, nil)
	handled, _ = b.use(1, other)
	want(t, "other items", handled, false)
	mine := b.give(2, 4622, 1, nil)
	_, used = b.use(2, mine)
	want(t, "leader only", fmt.Sprint(used, b.spies[2].count(noteLeader)), "false 1")
	stale := b.give(3, 4622, 1, map[string]interface{}{"t": b.now.UnixMilli() - 1})
	_, used = b.use(3, stale)
	want(t, "expired", used, false)
	_, used = b.use(1, charm)
	want(t, "used", fmt.Sprint(used, b.items.Total(4620)), "true 2")
	ctx := context.Background()
	want(t, "both", fmt.Sprint(b.buffs.HasActiveBuff(ctx, 1, 2860), b.buffs.HasActiveBuff(ctx, 2, 2860), b.buffs.HasActiveBuff(ctx, 3, 2860)), "true true false")
	active, _ := b.buffs.ListActive(ctx, 1)
	want(t, "quarter of an hour", active[0].DurationTotal, 900)
	b.win(1, 1, domain.ImpNPC)
	want(t, "double", b.exp(2), 2*predef.BasicGetExp[60])
	b.use(1, b.give(1, 4622, 1, nil))
	b.use(1, b.give(1, 4623, 1, nil))
	want(t, "strength", fmt.Sprint(b.buffs.HasActiveBuff(ctx, 2, 2859), b.buffs.HasActiveBuff(ctx, 2, 2861)), "true true")
	b.do(2, leaveYes)
	left, _ := b.buffs.ListActive(ctx, 2)
	want(t, "taken off", fmt.Sprint(len(left), b.spies[2].count("delBuff")), "0 3")
	want(t, "others keep them", b.buffs.HasActiveBuff(ctx, 1, 2859), true)
	b.TransportPlayer(1, 536, 0, 0)
	_, used = b.use(1, charm)
	want(t, "not in the waiting room", used, false)
}

func TestJumpCharm(t *testing.T) {
	b := newBench(t)
	b.group(1, 2)
	b.onFloor(15, 1, 2)
	charm := b.give(1, 4624, 4, nil)
	b.rolls = []int{0}
	b.use(1, charm)
	want(t, "abyss", fmt.Sprint(b.mapOf(1), b.mapOf(2), b.ach), "538 538 [1:6197+1 2:6197+1]")
	b.win(1, 1, domain.ImpNPC)
	b.rolls = []int{0}
	b.use(1, charm)
	b.do(1, upFunc)
	want(t, "a jump forgets the win", b.mapOf(1), 538)
	b.ach = b.ach[:2]
	b.rolls = []int{11}
	b.use(1, charm)
	want(t, "heaven", fmt.Sprint(b.mapOf(1), b.ach[2:]), "549 [1:6198+1 2:6198+1]")
	b.do(1, upFunc)
	want(t, "must win there", b.mapOf(1), 549)
	b.rolls = []int{5}
	b.use(1, charm)
	want(t, "between", fmt.Sprint(b.mapOf(1), len(b.ach), b.items.Total(4624)), "543 4 0")
}

func TestLureCharm(t *testing.T) {
	b := newBench(t)
	b.group(2, 3)
	b.onFloor(1, 1, 2, 3)
	b.onFloor(2, 4)
	charm := b.give(1, 4621, 5, nil)
	name := func(target int64) string { return fmt.Sprintf("%s%d_%d", lurePrefix, charm, target) }
	b.use(1, charm)
	want(t, "targets", fmt.Sprint(b.spies[1].count("Nhóm của P2 (2 người)"), b.spies[1].count("Nhóm của P3"), b.spies[1].count("Nhóm của P4"), b.items.Total(4621)), "1 0 0 5")
	b.do(1, name(1), name(4), name(99), lurePrefix, lurePrefix+"0_2")
	b.do(1, fmt.Sprintf("%s%d_2", lurePrefix, b.give(1, 4617, 1, nil)))
	b.do(2, name(1))
	want(t, "refused", fmt.Sprint(len(b.stages), b.items.Total(4621)), "0 5")
	b.noFight = errTest
	b.do(1, name(2))
	want(t, "given back", b.items.Total(4621), 5)
	b.noFight = nil
	b.do(1, name(2))
	want(t, "ambushed", fmt.Sprint(b.stages[0].roster, b.items.Total(4621), b.spies[3].count("P1 dùng Dẫn Ma Phù")), "[2 3] 4 1")
	b.do(1, name(2))
	want(t, "busy", len(b.stages), 1)
	b.end(true)
	want(t, "pays without loot", fmt.Sprint(b.exp(3) > 0, b.items.Total(4617)+b.items.Total(4618)), "true 1")
	b.do(1, name(2))
	want(t, "protected", len(b.stages), 1)
	b.use(1, charm)
	want(t, "nobody left", b.spies[1].count("Không có nhóm nào khác"), 1)
	b.now = b.now.Add(time.Minute)
	b.do(1, name(2))
	want(t, "again", len(b.stages), 2)
	b.end(false, 2, 3)
	b.do(2, upFunc)
	want(t, "the first win still counts", b.mapOf(2), 539)
	b.edit(1, func(c *domainchar.Character) { c.Level = 61 })
}
