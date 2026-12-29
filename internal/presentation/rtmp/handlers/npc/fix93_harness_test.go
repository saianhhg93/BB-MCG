// FIX_93 harness: real handlers on database rows of Thế Giới Số, with a chosen answer of Tiểu Q and a daily counter.
package npc_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/pkg/gametime"
)

const (
	rollGift  = 0
	rollFight = 50
	rollBless = 75
	rollPrank = 90
)

type digitalTrip struct {
	*dungeonTrip
	now     time.Time
	roll    int
	limiter *memMatDaoDailyLimiter
	daily   map[int64][]string
}

func newDigitalTrip(t *testing.T, ids ...int64) *digitalTrip {
	t.Helper()
	h := newDTHarness(t, ids, dungeonrun.DigitalExitMap)
	raw, err := os.ReadFile("testdata/fix93_gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	for name, rows := range tables {
		if err := h.gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
	for _, id := range ids {
		c := h.charRepo.chars[id]
		c.Level, c.BagSlots, c.MaxHP, c.CurrentHP = 155, 60, 10000, 5000
	}
	h.itemSvc.SetGameDataManager(h.gd)
	h.itemSvc.SetCharacterRepository(h.charRepo)
	d := &digitalTrip{
		dungeonTrip: &dungeonTrip{dtHarness: h, ids: ids}, now: gametime.Now(),
		limiter: newMemMatDaoDailyLimiter(), daily: map[int64][]string{},
	}
	h.runSvc.SetClock(func() time.Time { return d.now })
	h.runSvc.SetRoll(func(int) int { return d.roll })
	h.runSvc.SetDailyTaskRecorder(func(_ context.Context, id int64, task string) error {
		d.daily[id] = append(d.daily[id], task)
		return nil
	})
	h.npcH.SetDailyUseLimiter(d.limiter)
	h.npcH.SetVitalsChanger(func(ctx context.Context, id int64, change func(petID int64, hp, maxHP int) int) error {
		return h.combatH.ChangeVitals(ctx, id, change)
	})
	return d
}

func enterDigital(t *testing.T, ids ...int64) *digitalTrip {
	t.Helper()
	d := newDigitalTrip(t, ids...)
	d.tickets()
	d.open(1, "Đơn giản")
	d.at(dungeonrun.DigitalForestMap, ids...)
	return d
}

func (d *digitalTrip) tickets() {
	for _, id := range d.ids {
		d.give(id, dungeonrun.DigitalTicketID, 1)
	}
}

func (d *digitalTrip) open(cid int64, level string) {
	d.t.Helper()
	d.click(cid, dungeonrun.DigitalDoorNPCID)
	d.pick(cid, "Vào phụ bản")
	if _, options := d.menu(cid); len(options) == 4 {
		d.pick(cid, level)
	}
}

func (d *digitalTrip) progress(npcID int) int {
	run, ok := d.runSvc.ActiveRunForChar(d.ids[0])
	if !ok {
		d.t.Fatal("run is gone")
	}
	return run.Progress.Wins[npcID]
}

func (d *digitalTrip) shards() {
	d.t.Helper()
	d.roll = rollGift
	for i := range dungeonrun.DigitalShards {
		copies := d.standing(1, dungeonrun.DigitalTinyQNPCID)
		if len(copies) != dungeonrun.M46ShardStanding {
			d.t.Fatalf("%d Tiểu Q after %d shards", len(copies), i)
		}
		d.click(d.ids[i%len(d.ids)], copies[i%len(copies)].ID)
	}
}

func (d *digitalTrip) gears() {
	d.t.Helper()
	for i := range dungeonrun.DigitalGears {
		copies := d.standing(1, dungeonrun.DigitalGearNPCID)
		d.click(d.ids[i%len(d.ids)], copies[i%len(copies)].ID)
	}
}

func (d *digitalTrip) toIsland() {
	d.t.Helper()
	d.shards()
	d.beat(dungeonrun.DigitalSteelNPCID, dungeonrun.DigitalDragonNPCID)
	d.gate(dungeonrun.DigitalForestGateNPCID, dungeonrun.DigitalTruthMap)
	for _, gate := range []int{2434, 2421, dungeonrun.DigitalLightGateNPCID} {
		d.click(1, gate)
	}
	d.at(dungeonrun.DigitalIslandMap, d.ids...)
}

func (d *digitalTrip) place(cid int64) dungeonrun.Point {
	ch, err := d.charSvc.GetByID(context.Background(), cid)
	if err != nil {
		d.t.Fatal(err)
	}
	return dungeonrun.Point{X: ch.PosX, Y: ch.PosY}
}

func (d *digitalTrip) hp(cid int64) int {
	ch, err := d.charSvc.GetByID(context.Background(), cid)
	if err != nil {
		d.t.Fatal(err)
	}
	return ch.CurrentHP
}

func (d *digitalTrip) setHP(cid int64, pct int) int {
	d.t.Helper()
	d.charRepo.chars[cid].Stamina = 500
	full := *d.charRepo.chars[cid]
	full.RecalculateStats()
	if full.MaxHP < 100 {
		d.t.Fatalf("maximum health is only %d", full.MaxHP)
	}
	d.charRepo.chars[cid].CurrentHP = full.MaxHP * pct / 100
	return full.MaxHP
}

func (d *digitalTrip) setAFK(cid int64, afk bool) {
	d.t.Helper()
	g, err := d.groupRepo.FindByMember(context.Background(), cid)
	if err != nil || g == nil {
		d.t.Fatal("no group")
	}
	i := slices.IndexFunc(g.Members, func(m domaingroup.Member) bool { return m.CharID == cid })
	g.Members[i].AFK = afk
	if err := d.groupRepo.Update(context.Background(), g); err != nil {
		d.t.Fatal(err)
	}
}

func (d *digitalTrip) gone(ids ...int64) {
	d.t.Helper()
	for _, id := range ids {
		if _, ok := d.runSvc.ActiveRunForChar(id); ok {
			d.t.Fatalf("player %d is still in the run", id)
		}
	}
	d.at(dungeonrun.DigitalExitMap, ids...)
}
