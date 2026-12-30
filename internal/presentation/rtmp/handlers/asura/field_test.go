// Entering, waiting, the drawing of the camps, what the client is told, springs, gate keepers and the way home.
package asura

import (
	"context"
	"testing"
	"time"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/infrastructure/rtmp"
)

func started(t *testing.T) *bench {
	t.Helper()
	b := newBench(t).join(1, 2, 3, 4)
	b.at(clock(15, 59, 50))
	b.at(clock(16, 0, 0))
	return b
}

func (b *bench) refuse(id int64, text string) {
	b.t.Helper()
	before := b.spies[id].count(text)
	_, _ = b.h.GotoMap(b.ctx(id), nil)
	want(b.t, "refused with: "+text, b.spies[id].count(text), before+1)
}

func TestWhoMayWait(t *testing.T) {
	b := newBench(t)
	b.now = clock(15, 29, 59)
	b.refuse(1, "từ 15:30 đến 18:00")
	b.now = clock(15, 30, 0)
	b.refuse(5, "Cần đạt cấp 80")
	b.groups[1] = &domaingroup.Group{}
	b.refuse(1, "rời nhóm trước")
	delete(b.groups, 1)
	b.active[1] = true
	b.refuse(1, noteBusy)
	delete(b.active, 1)
	b.conns[1].SetChannelID(3)
	b.refuse(1, "BB 4, BB 5")
	b.conns[1].SetChannelID(4)
	b.conns[1].SetSceneInfo(54, 1)
	b.refuse(1, "Hãy rời khỏi nơi này")
	b.conns[1].SetSceneInfo(domain.HomeMapID, 1)
	b.stuck = true
	b.refuse(1, noteFailed)
	b.stuck, b.store.fail, b.h.War = false, errTest, appasura.New(b.h.War.Deps)
	b.refuse(1, noteFailed)
	b.store.fail = nil
	for id := int64(101); id <= 160; id++ {
		b.connect(id, domain.MapID, 4)
	}
	b.refuse(1, "đủ 60 người")
	b.drop(160)
	want(t, "the last place", b.goTo(1), domain.MapID)
	want(t, "waits in the middle", b.chars.Get(1).PosX, 3000)
	b.refuse(1, "Bạn đang ở trong")
}

func TestChannelsOfASmallServer(t *testing.T) {
	b := newBench(t)
	b.h.Lines = func() []Line { return []Line{{0, "A"}, {1, "B"}, {2, "C"}} }
	want(t, "names", b.h.channelNames(), "B, C")
	want(t, "first", b.h.arenaOf(1), 0)
	want(t, "closed", b.h.arenaOf(0), -1)
	b.h.Lines = func() []Line { return []Line{{0, "A"}} }
	want(t, "only one", b.h.arenaOf(0), 0)
	b.h.Lines = func() []Line { return []Line{{1, "1"}, {2, "2"}, {3, "3"}, {4, "4"}, {5, "5"}, {6, "6"}} }
	want(t, "a large server", b.h.channelNames(), "4, 5")
}

func TestCampsAreDrawnByLevel(t *testing.T) {
	b := newBench(t).join(1, 2, 3, 4)
	b.connect(5, domain.MapID, 4)
	b.at(clock(15, 59, 58))
	b.at(clock(15, 59, 59))
	want(t, "opening told once", b.spies[1].count("đã mở ở kênh BB 4, BB 5"), 1)
	want(t, "not yet", len(b.store.records), 0)
	b.at(clock(16, 0, 0))
	for id, side := range map[int64]int{2: 1, 3: 2, 1: 1, 4: 2} {
		want(t, "side", b.fighter(id).Side, side)
	}
	want(t, "level 79 is not drawn", b.fighter(5) == nil, true)
	want(t, "and goes home", b.mapOf(5), domain.HomeMapID)
	want(t, "daily task", b.daily, 4)
	want(t, "base of the alliance", b.chars.Get(1).PosX+b.chars.Get(2).PosX, 600)
	want(t, "one at each spring", b.chars.Get(1).PosY+b.chars.Get(2).PosY, 3100)
	want(t, "base of the demons", b.chars.Get(3).PosX, 5950)
	want(t, "told", b.spies[3].count("phe Ác Ma. Hãy phá thành của phe Liên Quân"), 1)
	b.at(clock(16, 0, 2))
	want(t, "drawn once", b.daily, 4)
	b.refuse(5, "hãy vào trước 16:00")
	b.conns[1].SetSceneInfo(domain.HomeMapID, 1)
	b.conns[1].SetChannelID(5)
	b.refuse(1, "kênh thi đấu của bạn")
	b.conns[1].SetChannelID(4)
	want(t, "back again", b.goTo(1), domain.MapID)
	want(t, "at the own base", b.chars.Get(1).PosX, 300)
	b.now = clock(18, 0, 0)
	b.refuse(5, "từ 15:30 đến 18:00")
}

func TestNotEnoughPlayers(t *testing.T) {
	b := newBench(t).join(1)
	b.at(clock(16, 0, 0))
	want(t, "told", b.spies[1].count("tuần này bị hủy"), 1)
	want(t, "home", b.mapOf(1), domain.HomeMapID)
	b.at(clock(16, 0, 2))
	want(t, "nothing opened", len(b.store.records["2026-03-28"]), 0)
	b = newBench(t).join(1, 2)
	b.store.fail = errTest
	b.at(clock(16, 0, 0))
	b.store.fail = nil
	b.at(clock(16, 0, 2))
	b.at(clock(16, 0, 4))
	want(t, "drawn after a failure", b.fighter(2) != nil && b.mapOf(2) == domain.MapID, true)
}

func TestWhatTheClientSees(t *testing.T) {
	b := newBench(t).join(1, 2, 3)
	b.at(clock(15, 59, 58))
	want(t, "nothing before the match", b.spies[1].count("onGetDotaData"), 0)
	b.at(clock(16, 0, 0))
	b.at(clock(16, 0, 2))
	field := b.spies[1].obj("onGetDotaData")["tData"].(object)
	want(t, "once", b.spies[1].count("onGetDotaData"), 1)
	want(t, "soldiers", len(field["npcsA"].(object)), 15)
	want(t, "lanes of towers", len(field["towersB"].(object)), 3)
	want(t, "towers of a lane", len(field["towersB"].(object)["2"].(object)), 2)
	want(t, "cities", len(field["centersA"].(object)), 3)
	want(t, "springs", len(field["recoverB"].(object)), 2)
	want(t, "state", field["state"].(int), playing)
	want(t, "health", field["HPA"].(float64), 1e8)
	soldier := field["npcsB"].(object)["950001015"].(object)
	want(t, "npc", soldier["npcId"].(int), 2149)
	want(t, "camp", soldier["group"].(int), domain.Demons)
	want(t, "marches", soldier["speed"].(float64), -domain.Speed)
	b.at(clock(16, 0, 4))
	b.at(clock(16, 0, 6))
	want(t, "still once", b.spies[1].count("onGetDotaData"), 1)
	b.h.Script(b.ctx(2), 2, leaveFunc)
	b.join(2)
	known := b.spies[2].count("Dota")
	b.at(clock(16, 3, 0))
	want(t, "still loading", b.spies[2].count("Dota"), known)
	b.at(clock(16, 3, 2))
	want(t, "no news without the field", b.spies[2].count("Dota"), known)
	b.at(clock(16, 3, 4))
	want(t, "loaded", b.spies[2].count("Dota"), known+1)
	wave := b.spies[1].obj("onGetDotaRefreshNpc")
	want(t, "squads of a camp", len(wave["npcA"].([]object))+len(wave["npcB"].([]object)), 30)
	for i := 0; i < 60; i++ {
		b.at(b.now.Add(2 * time.Second))
	}
	want(t, "news", b.spies[1].obj("onDotaSynchroData")["towersA"] != nil, true)
	other := b.conns[3]
	other.SetChannelID(5)
	before := b.spies[3].count("Dota")
	b.at(clock(16, 9, 0))
	want(t, "the other channel hears nothing", b.spies[3].count("Dota"), before)
}

func TestSpringsAndTheFallen(t *testing.T) {
	b := started(t)
	b.put(1, 300, 1000)
	hurt := func(id int64, hp int) { b.edit(id, func(c *domainchar.Character) { c.CurrentHP = hp }) }
	hurt(1, 50)
	b.at(clock(16, 0, 10))
	want(t, "healed", b.chars.Get(1).CurrentHP, 100)
	hurt(1, 50)
	b.at(clock(16, 0, 28))
	want(t, "every 20 seconds", b.chars.Get(1).CurrentHP, 50)
	b.at(clock(16, 0, 30))
	want(t, "again", b.chars.Get(1).CurrentHP, 100)
	b.put(3, 300, 1000)
	hurt(3, 50)
	b.at(clock(16, 1, 0))
	want(t, "not at the spring of the foe", b.chars.Get(3).CurrentHP, 50)
	b.put(3, 5950, 1000)
	b.active[3] = true
	b.at(clock(16, 1, 1))
	want(t, "not during a battle", b.chars.Get(3).CurrentHP, 50)
	delete(b.active, 3)
	b.put(4, 3000, 1000)
	hurt(4, 0)
	b.at(clock(16, 1, 2))
	want(t, "revived", b.chars.Get(4).CurrentHP, 100)
	want(t, "at home", b.chars.Get(4).PosX, 5950)
}

func TestGateKeepers(t *testing.T) {
	b := started(t)
	b.edit(3, func(c *domainchar.Character) { c.CurrentHP = 1 })
	want(t, "menu", b.h.Click(b.ctx(3), 3, domain.EastGate), true)
	want(t, "options", b.spies[3].count("Rời chiến trường"), 1)
	want(t, "another npc", b.h.Click(b.ctx(3), 3, 2151), false)
	want(t, "elsewhere", b.h.Click(b.ctx(5), 5, domain.EastGate), false)
	want(t, "guide", b.h.Script(b.ctx(3), 3, guideFunc), true)
	want(t, "unknown", b.h.Script(b.ctx(3), 3, "x"), false)
	b.h.Script(b.ctx(3), 3, healFunc)
	want(t, "healed", b.chars.Get(3).CurrentHP, 100)
	b.h.Script(b.ctx(5), 5, healFunc)
	want(t, "only on the field", b.spies[5].count(noteBusy), 1)
	b.active[3] = true
	b.h.Script(b.ctx(3), 3, leaveFunc)
	want(t, "not in battle", b.mapOf(3), domain.MapID)
	delete(b.active, 3)
	b.h.Script(b.ctx(3), 3, leaveFunc)
	want(t, "home", b.mapOf(3), domain.HomeMapID)
	b.put(5, 7, 7)
	b.h.Script(b.ctx(5), 5, leaveFunc)
	want(t, "nobody is moved elsewhere", b.chars.Get(5).PosX, 7)
}

func TestClosedOnTheField(t *testing.T) {
	b := started(t)
	try := func(id int64, method string) bool {
		ctx := b.ctx(id)
		ctx.Method = method
		return b.h.Forbids(ctx)
	}
	for _, method := range []string{"groupJoin", "newTrade", "openShopDirect", "pkInvite"} {
		want(t, method, try(1, method), true)
		want(t, method+" elsewhere", try(5, method), false)
	}
	want(t, "told", b.spies[1].count("không thể dùng Shop"), 4)
	want(t, "walking is not", try(1, "move"), false)
}

func TestRestartKeepsTheMatch(t *testing.T) {
	b := started(t)
	b.at(clock(16, 0, 10))
	want(t, "saved", b.store.saves > 0, true)
	b.store.fighters["2026-03-28"][1].Score = 12
	old := b.h.War
	b.h.War = appasura.New(old.Deps)
	b.h.seen, b.h.shown = map[uint32]time.Time{}, map[uint32]bool{}
	b.at(clock(16, 0, 30))
	want(t, "still here", b.mapOf(1), domain.MapID)
	seat, _ := b.h.War.Seat(1)
	want(t, "same camp", seat.Side, domain.Alliance)
	view, there := b.h.War.View(0)
	want(t, "field", there && len(view.Units) >= 18, true)
	b.at(clock(18, 0, 0))
	b.h.War = appasura.New(old.Deps)
	b.at(clock(18, 0, 2))
	winner, _, _ := b.h.War.State(0)
	want(t, "the winner stays", winner, b.record().Winner)
	want(t, "told once", b.spies[1].count("onDotaGameEnd"), 1)
}

func TestTheWinnersGoHome(t *testing.T) {
	b := started(t)
	b.at(clock(17, 59, 58))
	want(t, "still fighting", b.record().Winner, 0)
	b.at(clock(18, 0, 0))
	want(t, "settled", b.record().Winner != 0, true)
	want(t, "told", b.spies[1].count("onDotaGameEnd"), 1)
	b.at(clock(18, 0, 58))
	want(t, "a minute to look", b.mapOf(1), domain.MapID)
	b.at(clock(18, 1, 0))
	want(t, "home", b.mapOf(1), domain.HomeMapID)
	b.at(clock(18, 1, 2))
	want(t, "told once", b.spies[1].count("onDotaGameEnd"), 1)
	want(t, "forgotten", len(b.h.guarded)+len(b.h.seen)+len(b.h.empty), 0)
}

func TestRequestsWithoutAPlayer(t *testing.T) {
	b := newBench(t)
	for _, ctx := range []*rtmp.RPCContext{nil, {Context: context.Background()}} {
		_, _ = b.h.GotoMap(ctx, nil)
		_, _ = b.h.PlayerVSNPC(ctx, []interface{}{1.0})
		_, _ = b.h.GetPanelData(ctx, nil)
		_, _ = b.h.award(appasura.ForWin)(ctx, nil)
	}
	_, _ = b.h.PlayerVSNPC(b.ctx(1), nil)
	_, _ = b.h.PlayerVSNPC(b.ctx(1), []interface{}{"x"})
	want(t, "nothing happened", len(b.bouts), 0)
}

func TestTooLateToDraw(t *testing.T) {
	b := newBench(t).join(1, 2)
	b.at(clock(16, 2, 0))
	want(t, "not drawn", b.fighter(1) == nil, true)
	want(t, "home", b.mapOf(1), domain.HomeMapID)
}

func TestSixtyPlayersAtMost(t *testing.T) {
	b := newBench(t)
	b.now = clock(16, 0, 0)
	_ = b.h.War.Load(context.Background())
	var crowd []appasura.Player
	for id := int64(1); id <= 61; id++ {
		crowd = append(crowd, appasura.Player{ID: id, Level: 80 + int(id)})
	}
	sides, err := b.h.War.Draw(context.Background(), 0, crowd)
	want(t, "drawn", err == nil && len(sides) == domain.Crowd, true)
	want(t, "the lowest stays out", sides[1], 0)
}

func TestTheEndWaitsForABattle(t *testing.T) {
	b := started(t)
	b.put(1, 3000, 1500)
	b.put(3, 3000, 1500)
	b.h.Attack(b.ctx(1), 1, 3)
	b.at(clock(18, 0, 0))
	b.at(clock(18, 2, 0))
	want(t, "still fighting", b.mapOf(1), domain.MapID)
	want(t, "the others are home", b.mapOf(2), domain.HomeMapID)
	b.endDuel(0, 0)
	b.at(clock(18, 2, 2))
	want(t, "home", b.mapOf(1), domain.HomeMapID)
}

func TestNewsAfterABattle(t *testing.T) {
	b := started(t)
	b.h.leaveParcel("tin 1", 1)
	b.conns[1].SetBattleID("x")
	b.h.AfterBattle(context.Background(), 1)
	want(t, "kept during a battle", b.spies[1].count("tin 1"), 0)
	b.conns[1].ClearBattle()
	b.at(clock(16, 0, 2))
	want(t, "told by the next beat", b.spies[1].count("tin 1"), 1)
	b.h.leaveParcel("tin 2", 1)
	b.conns[1].SetSceneInfo(domain.HomeMapID, 1)
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 0 })
	b.h.AfterBattle(context.Background(), 1)
	want(t, "told at home", b.spies[1].count("tin 2"), 1)
	want(t, "healed only on the field", b.heals, 0)
}

func TestTheNextWeekStartsAfresh(t *testing.T) {
	b := started(t)
	b.at(clock(18, 0, 0))
	b.at(clock(18, 1, 0))
	b.at(clock(18, 1, 2))
	week := func(hour, minute int) time.Time { return clock(hour, minute, 0).AddDate(0, 0, 7) }
	b.now = week(15, 30)
	b.join(3, 4)
	_, seated := b.h.War.Seat(1)
	want(t, "old camps are gone", seated, false)
	b.at(week(16, 0))
	want(t, "drawn again", len(b.store.fighters["2026-04-04"]), 2)
	want(t, "on the field", b.mapOf(3), domain.MapID)
}
