// FIX_102 R1 missing rule tests M7-M11 plus N1/N2 message assertions.
package npc_test

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appzombielair "mcgame-server/internal/application/zombielair"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap/zaptest"
)

type r1FailCreateItemRepo struct {
	*dtMemItemRepo
	failCreate bool
}

func (r *r1FailCreateItemRepo) Create(ctx context.Context, it *domainitem.Item) error {
	if r.failCreate {
		return errors.New("item create failed")
	}
	return r.dtMemItemRepo.Create(ctx, it)
}

func TestFix102R1_M7_Level49TicketErrorRefundAndBoundTicket(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	ft.charRepo.chars[1].Level = 49
	ticket := domainitem.NewItem(1, 3902, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	ticket.StackCount = 1
	ticket.Properties = map[string]interface{}{"t": strconv.FormatInt(ft.now.Add(24*time.Hour).UnixMilli(), 10)}
	if err := ft.itemRepo.Create(context.Background(), ticket); err != nil {
		t.Fatal(err)
	}
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_ticket"})
	if used, _ := ft.daily.GetDailyUse(context.Background(), 1, appzombielair.DailyTicketCounterKey, gametime.StartOfDay(ft.now)); used != 0 {
		t.Fatalf("level 49 must not consume daily quota, got %d", used)
	}
	if ft.countItem(1, 3902) != 1 {
		t.Fatalf("level 49 must not receive ticket, got %d", ft.countItem(1, 3902))
	}
	ft.spies[1].mu.Lock()
	ft.spies[1].msgs = nil
	ft.spies[1].mu.Unlock()
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_enter"})
	if _, _, ok := ft.svc.RunOf(1); ok {
		t.Fatal("level 49 must not enter lair")
	}
	if !strings.Contains(strings.Join(ft.said(1), " "), "Cần đạt cấp 50") {
		t.Fatalf("level 49 enter must refuse with level message, got %v", ft.said(1))
	}
	if ft.countItem(1, 3902) != 1 {
		t.Fatalf("level 49 refused enter must keep ticket intact, got %d", ft.countItem(1, 3902))
	}

	ft.charRepo.chars[1].Level = 50
	itemRepo := &r1FailCreateItemRepo{dtMemItemRepo: ft.itemRepo, failCreate: true}
	logger := zaptest.NewLogger(t)
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetCharacterRepository(ft.chars)
	itemSvc.SetGameDataManager(ft.gd)
	charSvc := appchar.NewService(ft.chars, logger)
	svc := appzombielair.NewService(appzombielair.Deps{
		Runs: ft.runSvc, Chars: charSvc, Items: itemSvc, Daily: ft.daily, Data: ft.gd,
		Cfg: appzombielair.DefaultConfig(), NowFn: func() time.Time { return ft.now }, Logger: logger,
	})
	if _, err := svc.ClaimDailyTicket(context.Background(), 1); err == nil {
		t.Fatal("expected ticket grant error")
	}
	if used, _ := ft.daily.GetDailyUse(context.Background(), 1, appzombielair.DailyTicketCounterKey, gametime.StartOfDay(ft.now)); used != 0 {
		t.Fatalf("failed ticket grant must refund daily quota, got %d", used)
	}
	itemRepo.failCreate = false
	if _, err := svc.ClaimDailyTicket(context.Background(), 1); err != nil {
		t.Fatalf("ClaimDailyTicket retry failed: %v", err)
	}
	items, _ := itemSvc.GetAllItems(context.Background(), 1)
	foundBound := false
	for _, it := range items {
		if it != nil && it.TemplateID == 3902 && it.IsBound {
			foundBound = true
		}
	}
	if !foundBound {
		t.Fatal("granted daily ticket 3902 must be bound")
	}
}

func TestFix102R1_M8_Floor3FifthRequiresRoomForCoinAndGift291SameMsg(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	for floor := 1; floor <= 2; floor++ {
		l := ft.startFloor(1)
		for range 5 {
			z := ft.findZombie(l, true)
			ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
			_, l, _ = ft.svc.RunOf(1)
		}
		_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_next"})
	}
	l := ft.startFloor(1)
	for range 4 {
		z := ft.findZombie(l, true)
		ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
		_, l, _ = ft.svc.RunOf(1)
	}
	if _, err := ft.svc.TakeCoins(context.Background(), 1, ft.countItem(1, 3901)); err != nil {
		t.Fatal(err)
	}
	ft.charRepo.chars[1].BagSlots = 0
	for ft.bagHasRoom(1) {
		ft.give(1, 3902, 1)
	}
	bagItems, _ := ft.itemSvc.GetInventory(context.Background(), 1)
	if len(bagItems) == 0 {
		t.Fatal("expected full bag")
	}
	_ = ft.itemRepo.Delete(context.Background(), bagItems[0].ID)
	right := ft.findZombie(l, true)
	wrong := ft.findZombie(l, false)
	ft.spies[1].mu.Lock()
	ft.spies[1].msgs = nil
	ft.spies[1].mu.Unlock()
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, right.Slot))})
	rightMsg := ft.said(1)
	ft.spies[1].mu.Lock()
	ft.spies[1].msgs = nil
	ft.spies[1].mu.Unlock()
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, wrong.Slot))})
	wrongMsg := ft.said(1)
	if len(rightMsg) == 0 || !reflect.DeepEqual(rightMsg, wrongMsg) {
		t.Fatalf("floor 3 5th bag check must block both with same message: right=%v wrong=%v", rightMsg, wrongMsg)
	}
	if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil {
		t.Fatal("battle must not start with only 1 slot left on 5th zombie of floor 3")
	}
}

func TestFix102R1_M9_BossGuardsAndN1N2Messages(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	for floor := 1; floor <= 3; floor++ {
		l := ft.startFloor(1)
		for range 5 {
			z := ft.findZombie(l, true)
			if floor == 3 {
				ft.spies[1].mu.Lock()
				ft.spies[1].msgs = nil
				ft.spies[1].mu.Unlock()
			}
			ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
			_, l, _ = ft.svc.RunOf(1)
		}
		if floor < 3 {
			_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_next"})
		}
	}
	if !strings.Contains(strings.Join(ft.said(1), " "), "Túi Quà Tết Trung Nguyên") {
		t.Fatalf("N1: 5th zombie floor 3 message must mention gift 291, got %v", ft.said(1))
	}

	bossID := appzombielair.BossSpawnID(run.ID)
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(bossID)})
	if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil {
		t.Fatal("must not fight boss before summon")
	}
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_summon"})
	coinsAfterFirst := ft.countItem(1, 3901)
	ft.give(1, 3901, 12)
	beforeSecond := ft.countItem(1, 3901)
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_summon"})
	if ft.countItem(1, 3901) != beforeSecond || coinsAfterFirst != 3 {
		t.Fatalf("second summon must be refused without deducting coins: afterFirst=%d afterSecond=%d beforeSecond=%d", coinsAfterFirst, ft.countItem(1, 3901), beforeSecond)
	}
	ft.fightAndFinish(1, bossID, combatdomain.SidePlayer)
	for _, sp := range ft.runSvc.SpawnsFor(1, appzombielair.MapFloor3) {
		if sp.NPCID == appzombielair.BossSpawnNPC {
			t.Fatal("defeated boss must no longer spawn")
		}
	}
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(bossID)})
	if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil {
		t.Fatal("defeated boss must not be clickable")
	}

	ft2, _ := rvOwe(t)
	rvEnd(t, ft2)
	ft2.spies[1].mu.Lock()
	ft2.spies[1].msgs = nil
	ft2.spies[1].mu.Unlock()
	_, _ = ft2.npcH.NpcScript(ft2.ctx(1), []interface{}{"zl_in_leave_yes"})
	msgs := strings.Join(ft2.said(1), " | ")
	if strings.Contains(msgs, "Không thể xử lý yêu cầu") {
		t.Fatalf("N2: full bag leave must not emit generic failure message, got %q", msgs)
	}
}

func TestFix102R1_M10_WrongSlotOrWrongBossNIDIgnored(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	if _, err := ft.svc.BeginFight(context.Background(), run.ID, z.Slot, 120, false); err != nil {
		t.Fatal(err)
	}
	ft.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{
		StageKey: appzombielair.StageKey, StageFloor: 1, BossNID: appzombielair.ZombieSpawnNPC,
		InstanceRunID: run.ID, SpawnSlot: z.Slot + 1, PlayerIDs: []int64{1}, Won: true,
	})
	ft.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{
		StageKey: appzombielair.StageKey, StageFloor: 1, BossNID: appzombielair.BossSpawnNPC,
		InstanceRunID: run.ID, SpawnSlot: z.Slot, PlayerIDs: []int64{1}, Won: true,
	})
	_, l, _ = ft.svc.RunOf(1)
	if len(l.Pending) != 0 || l.ActiveFight == nil {
		t.Fatalf("mismatched slot/bossNID must be ignored: pending=%d active=%+v", len(l.Pending), l.ActiveFight)
	}

	_ = ft.svc.CancelFight(context.Background(), run.ID)
	_, _ = ft.runSvc.MutateProgress(context.Background(), run.ID, func(p *dungeonrun.Progress) bool {
		cur := appzombielair.LairOf(p)
		cur.Floor = 3
		cur.Phase = appzombielair.PhaseCleared
		cur.Found[3] = 5
		cur.BossSummoned = true
		return cur.Save(p) == nil
	})
	if _, err := ft.svc.BeginFight(context.Background(), run.ID, appzombielair.BossSlot, 120, true); err != nil {
		t.Fatal(err)
	}
	ft.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{
		StageKey: appzombielair.StageKey, StageFloor: 3, BossNID: appzombielair.ZombieSpawnNPC,
		InstanceRunID: run.ID, SpawnSlot: appzombielair.BossSlot, PlayerIDs: []int64{1}, Won: true,
	})
	_, l, _ = ft.svc.RunOf(1)
	if l.BossDefeated || len(l.Pending) != 0 {
		t.Fatalf("boss battle with wrong BossNID must be ignored: defeated=%v pending=%d", l.BossDefeated, len(l.Pending))
	}
}

func TestFix102R1_M11_FiveAndOneMinWarnOnceAndNPC1633OnlyMap9(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	for _, m := range []int{14, 2010, 2011, 2012} {
		list := map[string]interface{}{}
		ft.h.AddTo(list, m, 1)
		if _, found := list["1633"]; found {
			t.Fatalf("NPC 1633 must not appear on map %d", m)
		}
	}
	list9 := map[string]interface{}{}
	ft.h.AddTo(list9, 9, 1)
	if _, found := list9["1633"]; !found {
		t.Fatal("NPC 1633 must appear on map 9 when open")
	}

	ft.enter(1)
	ft.startFloor(1)
	ft.spies[1].mu.Lock()
	ft.spies[1].msgs = nil
	ft.spies[1].mu.Unlock()

	ft.now = ft.now.Add(5 * time.Minute)
	for range 5 {
		ft.h.Tick(context.Background())
	}
	count5 := 0
	for _, msg := range ft.said(1) {
		if strings.Contains(msg, "5 phút") {
			count5++
		}
	}
	if count5 != 1 {
		t.Fatalf("expected exactly one 5-min warning, got %d (%v)", count5, ft.said(1))
	}

	ft.now = ft.now.Add(4 * time.Minute)
	for range 5 {
		ft.h.Tick(context.Background())
	}
	count1 := 0
	for _, msg := range ft.said(1) {
		if strings.Contains(msg, "1 phút") {
			count1++
		}
	}
	if count1 != 1 {
		t.Fatalf("expected exactly one 1-min warning, got %d (%v)", count1, ft.said(1))
	}
}
