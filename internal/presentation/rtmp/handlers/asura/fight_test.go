// Blows against soldiers, towers and cities, duels, the alarm, supporting towers, the end of the match, the panel and the packs.
package asura

import (
	"testing"
	"time"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
)

const (
	demonSoldier = 1015
	demonTower   = 7
	demonCity    = 24
)

func (b *bench) unit(serial int) *domain.Unit {
	view, _ := b.h.War.View(0)
	for _, u := range view.Units {
		if u.Serial == serial {
			return u
		}
	}
	return nil
}

func (b *bench) besiege(id int64, serial int) {
	u := b.unit(serial)
	b.put(id, u.X(), u.Y())
}

func TestASoldierIsDefeated(t *testing.T) {
	b := started(t)
	b.put(1, 3000, 400)
	want(t, "too far", b.hit(1, demonSoldier), 0)
	want(t, "told", b.spies[1].count("quá xa"), 1)
	b.besiege(1, demonSoldier)
	b.besiege(3, demonSoldier)
	want(t, "own soldier", b.hit(3, demonSoldier), 0)
	b.conns[1].SetSceneInfo(domain.HomeMapID, 1)
	want(t, "from elsewhere", b.hit(1, demonSoldier), 0)
	b.conns[1].SetSceneInfo(domain.MapID, 1)
	b.conns[1].SetChannelID(5)
	want(t, "from another channel", b.hit(1, demonSoldier), 0)
	b.conns[1].SetChannelID(4)
	want(t, "unknown", b.hit(1, 9999), 0)
	want(t, "not seated", b.hit(5, demonSoldier), 0)
	b.noFight = errTest
	want(t, "no battle", b.hit(1, demonSoldier), 0)
	want(t, "free again", b.unit(demonSoldier).Battle, false)
	b.noFight = nil
	want(t, "battle", b.hit(1, demonSoldier), 1)
	want(t, "taken", b.unit(demonSoldier).Battle, true)
	x := b.bouts[0]
	want(t, "name", x.enemies[0].Name, "N2149")
	want(t, "rounds", x.battle.BossCtx.Rules.RoundLimit(), 15)
	life := x.enemies[0].Life
	want(t, "full health", x.battle.BossCtx.Rules.LeadHP, life)
	b.besiege(2, demonSoldier)
	want(t, "one at a time", b.hit(2, demonSoldier), 0)
	b.finish(0, false, life/2, 1)
	want(t, "wounded", b.unit(demonSoldier).HP, domain.SoldierHP/2)
	want(t, "no point", b.fighter(1).Score, 0)
	want(t, "revived at the base", b.chars.Get(1).PosX, 300)
	b.besiege(1, demonSoldier)
	want(t, "second battle", b.hit(1, demonSoldier), 1)
	want(t, "keeps the wounds", b.bouts[1].battle.BossCtx.Rules.LeadHP, life/2)
	b.win(1)
	want(t, "one point", b.fighter(1).Score, 1)
	want(t, "told the player", b.spies[1].count("Đã hạ N2149! Bạn được 1 điểm."), 1)
	want(t, "gone", b.hit(1, demonSoldier), 0)
}

func TestTowersAndCities(t *testing.T) {
	b := started(t)
	for i := 0; i < 4; i++ {
		b.besiege(1, demonTower)
		b.besiege(2, demonTower)
		want(t, "battle", b.hit(1, demonTower), 1)
		if i == 0 {
			want(t, "many at once", b.hit(2, demonTower), 1)
			b.finish(1, false, b.bouts[1].enemies[0].Life, 2)
			want(t, "nothing done", b.unit(demonTower).HP, domain.TowerHP)
			b.win(0)
			want(t, "a quarter", b.unit(demonTower).HP, domain.TowerHP*3/4)
			want(t, "news", b.spies[1].count("đã bị tổn hại"), 1)
			continue
		}
		b.win(len(b.bouts) - 1)
	}
	want(t, "fallen", b.unit(demonTower).Dead(), true)
	want(t, "twenty points", b.fighter(1).Score, 20)
	b.besiege(1, demonCity)
	want(t, "city", b.hit(1, demonCity), 1)
	x := b.bouts[len(b.bouts)-1]
	b.finish(len(b.bouts)-1, false, x.enemies[0].Life/2, 1)
	view, _ := b.h.War.View(0)
	if hurt := domain.CityHP - view.City[domain.Demons]; hurt < 2_490_000 || hurt > 2_510_000 {
		t.Fatalf("half a victory takes a fortieth, not %d", hurt)
	}
	for i := 0; i < 20 && b.record().Winner == 0; i++ {
		b.besiege(1, demonCity)
		want(t, "city again", b.hit(1, demonCity), 1)
		b.win(len(b.bouts) - 1)
		b.at(b.now.Add(2 * time.Second))
	}
	want(t, "the city decides", b.record().Winner, domain.Alliance)
	want(t, "no points for cities", b.fighter(1).Score, 20)
	want(t, "destroyed", b.spies[1].count("Đã phá hủy N2151!"), 1)
	want(t, "over", b.hit(1, demonCity), 0)
	b.put(3, b.chars.Get(1).PosX, b.chars.Get(1).PosY)
	b.now = b.now.Add(20 * time.Second)
	want(t, "no duel either", b.h.Attack(b.ctx(1), 1, 3), false)
	b.conns[1].SetSceneInfo(domain.HomeMapID, 1)
	b.refuse(1, "của bạn đã kết thúc")
}

func TestLateFights(t *testing.T) {
	b := started(t)
	b.besiege(1, demonSoldier)
	b.hit(1, demonSoldier)
	b.now = clock(18, 0, 0)
	b.win(0)
	want(t, "too late", b.fighter(1).Score, 0)
	want(t, "told", b.spies[1].count("không được tính điểm"), 1)
	b.besiege(2, demonSoldier)
	want(t, "nothing starts any more", b.hit(2, demonSoldier), 0)
	b = started(t)
	b.besiege(1, demonSoldier)
	b.hit(1, demonSoldier)
	b.at(clock(16, 1, 0))
	want(t, "a long battle goes on", b.unit(demonSoldier).Battle, true)
	b = started(t)
	b.besiege(1, demonSoldier)
	b.hit(1, demonSoldier)
	delete(b.active, 1)
	b.conns[1].ClearBattle()
	b.put(1, 300, 1000)
	b.at(clock(16, 0, 28))
	want(t, "waits half a minute", b.unit(demonSoldier).Battle, true)
	b.at(clock(16, 0, 30))
	want(t, "released", b.unit(demonSoldier).Battle, false)
}

func TestComingClose(t *testing.T) {
	b := started(t)
	b.put(1, 3550, 1000)
	b.at(clock(16, 0, 2))
	want(t, "out of sight", len(b.bouts), 0)
	b.put(1, 3550, 700)
	b.at(clock(16, 0, 4))
	want(t, "attacked by the tower", len(b.bouts), 1)
	want(t, "tower", b.bouts[0].battle.BossCtx.SpawnSlot, demonTower)
	b.finish(0, false, 1)
	b.at(clock(16, 0, 18))
	want(t, "protected", len(b.bouts), 1)
	b.at(clock(16, 0, 19))
	want(t, "attacked again", len(b.bouts), 2)
	b.finish(1, false, 1)
	b.put(1, 2550, 400)
	b.at(clock(16, 1, 0))
	want(t, "own tower is friendly", len(b.bouts), 2)
}

func TestDuels(t *testing.T) {
	b := started(t)
	try := func(id, target int64, text string) {
		t.Helper()
		before := len(b.bouts)
		want(t, "refused: "+text, b.h.Attack(b.ctx(id), id, target), false)
		want(t, "no battle", len(b.bouts), before)
		want(t, "told: "+text, b.spies[id].count(text) > 0, true)
	}
	b.put(1, 3000, 1500)
	b.put(3, 3501, 1500)
	try(1, 3, "quá xa")
	b.put(3, 3500, 1500)
	try(1, 2, "cùng phe")
	try(5, 3, "chưa thể giao chiến")
	try(1, 5, "Đối thủ chưa thể")
	b.noFight = errTest
	try(1, 3, noteFailed)
	b.noFight = nil
	want(t, "duel", b.h.Attack(b.ctx(1), 1, 3), true)
	try(1, 3, "Bạn chưa thể")
	b.endDuel(0, combatdomain.SidePlayer, 3)
	want(t, "kill", b.fighter(1).PVP, 1)
	want(t, "no score", b.fighter(1).Score, 0)
	view, _ := b.h.War.View(0)
	want(t, "point of the camp", view.Kills[domain.Alliance], 1)
	want(t, "loser at home", b.chars.Get(3).PosX, 5950)
	b.put(3, 3500, 1500)
	try(1, 3, "bảo hộ")
	b.now = b.now.Add(15 * time.Second)
	want(t, "again", b.h.Attack(b.ctx(1), 1, 3), true)
	b.bouts[1].battle.PlayerFled = true
	b.endDuel(1, combatdomain.SidePlayer)
	want(t, "who runs loses", b.fighter(3).PVP, 1)
	b.now = b.now.Add(15 * time.Second)
	b.h.Attack(b.ctx(1), 1, 3)
	b.bouts[2].battle.CurrentRound = combatdomain.MaxRounds
	b.endDuel(2, combatdomain.SidePlayer)
	want(t, "draw", b.fighter(1).PVP, 1)
	want(t, "told of the draw", b.spies[3].count("không phân thắng bại"), 1)
	stranger := b.bouts[2].battle
	stranger.ID = "other"
	b.h.OnPVPEnd(b.ctx(1).Context, stranger, combatdomain.SidePlayer)
	want(t, "another battle", b.fighter(1).PVP, 1)
	want(t, "no news of it", len(b.h.parcels), 0)
	b.h.leaveParcel("tin", 3)
	b.now = b.now.Add(15 * time.Second)
	b.put(3, 3500, 1500)
	try(1, 3, "bảo hộ")
	b.h.AfterBattle(b.ctx(3).Context, 3)
	b.now = b.now.Add(15 * time.Second)
	b.h.Attack(b.ctx(1), 1, 3)
	b.bouts[3].battle.CurrentRound = combatdomain.MaxRounds
	b.endDuel(3, combatdomain.SidePlayer, 3)
	want(t, "won in the last round", b.fighter(1).PVP, 2)
	b.put(3, 3500, 1500)
	b.now = b.now.Add(15 * time.Second)
	b.h.Attack(b.ctx(1), 1, 3)
	b.now = clock(18, 0, 0)
	b.endDuel(4, combatdomain.SidePlayer, 3)
	want(t, "too late", b.fighter(1).PVP, 2)
	try(1, 3, "Chưa đến giờ")
	b.h.OnPVPEnd(b.ctx(1).Context, combatdomain.NewBattle(combatdomain.BattleTypePVP, 1), combatdomain.SidePlayer)
}

func (b *bench) supported(at int) combatdomain.SupportFire {
	return b.bouts[at].battle.Support()
}

func TestTowersSupportTheirCamp(t *testing.T) {
	b := started(t)
	b.put(1, 3550, 800)
	b.put(3, 3550, 800)
	b.h.Attack(b.ctx(1), 1, 3)
	want(t, "tower of the defender", b.supported(0), combatdomain.SupportFire{For: combatdomain.SideEnemy, Pct: 10})
	b.endDuel(0, combatdomain.SidePlayer)
	b.now = b.now.Add(time.Minute)
	b.put(1, 2550, 800)
	b.put(3, 2550, 800)
	b.h.Attack(b.ctx(1), 1, 3)
	want(t, "tower of the attacker", b.supported(1), combatdomain.SupportFire{For: combatdomain.SidePlayer, Pct: 10})
	b.endDuel(1, combatdomain.SidePlayer)
	b.now = b.now.Add(time.Minute)
	b.put(1, 3000, 1000)
	b.put(3, 3000, 1000)
	b.h.Attack(b.ctx(1), 1, 3)
	want(t, "nobody", b.supported(2), combatdomain.SupportFire{})
	b.endDuel(2, combatdomain.SidePlayer)
	b.besiege(1, demonTower)
	b.hit(1, demonTower)
	want(t, "a tower does not help itself", b.supported(3), combatdomain.SupportFire{})
	b.finish(3, false, 1)
	b.put(1, 300, 1000)
	for i := 0; i < 3; i++ {
		b.at(b.now.Add(4 * time.Second))
	}
	b.besiege(1, demonSoldier)
	want(t, "soldier", b.hit(1, demonSoldier), 1)
	want(t, "but its soldiers", b.supported(4), combatdomain.SupportFire{For: combatdomain.SideEnemy, Pct: 10})
}

func TestThePanel(t *testing.T) {
	b := newBench(t)
	_, _ = b.h.GetPanelData(b.ctx(1), nil)
	data := b.spies[1].obj("onDataGetPanelData")
	want(t, "no ranks", data["rank"] == nil, true)
	want(t, "all towers", len(data["tower"].(object)), 12)
	b = started(t)
	b.fighter(1).Score, b.fighter(2).Score, b.fighter(3).Score = 25, 40, 25
	_, _ = b.h.GetPanelData(b.ctx(1), nil)
	data = b.spies[1].obj("onDataGetPanelData")
	want(t, "mine", data["score"].(int), 25)
	want(t, "camp", data["battle"].(object)["scoreA"].(int), 65)
	want(t, "tower", data["tower"].(object)["B31"].(object)["max"].(float64), 40000)
	want(t, "no list while fighting", data["rank"] == nil, true)
	want(t, "the field again", b.spies[1].count("onGetDotaData") > 0, true)
	b.besiege(1, demonTower)
	b.hit(1, demonTower)
	b.win(0)
	b.conns[1].SetChannelID(5)
	_, _ = b.h.GetPanelData(b.ctx(1), nil)
	data = b.spies[1].obj("onDataGetPanelData")
	want(t, "own match from any channel", data["battle"].(object)["scoreA"].(int), 65)
	want(t, "as it stands now", data["tower"].(object)["B10"].(object)["now"].(float64), 30000)
	b.conns[1].SetChannelID(4)
	b.at(clock(18, 0, 0))
	_, _ = b.h.GetPanelData(b.ctx(5), nil)
	data = b.spies[5].obj("onDataGetPanelData")
	rows := data["rank"].(object)["3"].([]object)
	want(t, "rows", len(rows), 4)
	want(t, "first", rows[0]["name"].(string), "P2")
	want(t, "counted from zero", rows[0]["rank"].(int), 0)
	want(t, "shared place", rows[2]["rank"].(int), rows[1]["rank"].(int))
	want(t, "over", data["state"].(int), finished)
	b.store.fail = errTest
	_, _ = b.h.GetPanelData(b.ctx(5), nil)
	want(t, "failure told", b.spies[5].count(noteFailed), 1)
}

func TestPacks(t *testing.T) {
	b := started(t)
	b.fighter(2).Score, b.fighter(1).Score, b.fighter(3).Score = 40, 29, 40
	want(t, "not over", b.claim(2, appasura.ForRank), "")
	want(t, "told", b.spies[2].count("chưa kết thúc"), 1)
	b.at(clock(18, 0, 0))
	b.record().Winner = domain.Alliance
	want(t, "outsider", b.claim(5, appasura.ForWin), "")
	want(t, "loser", b.claim(3, appasura.ForWin), "")
	want(t, "winner", b.claim(1, appasura.ForLoss), "")
	want(t, "29 points", b.claim(1, appasura.ForRank), "")
	b.items.FailNext(1)
	want(t, "failed", b.claim(2, appasura.ForRank), "")
	want(t, "claim given back", b.fighter(2).RankTaken, false)
	want(t, "first", b.claim(2, appasura.ForRank), "4754x1/true ")
	want(t, "once", b.claim(2, appasura.ForRank), "4754x1/true ")
	want(t, "same place same pack", b.claim(3, appasura.ForRank), "4754x1/true ")
	want(t, "victory", b.claim(1, appasura.ForWin), "4751x1/true ")
	want(t, "defeat", b.claim(4, appasura.ForLoss), "4752x1/true ")
	b.fillBag(2)
	_, _ = b.h.award(appasura.ForWin)(b.ctx(2), nil)
	want(t, "full bag", b.fighter(2).ResultTaken, false)
	want(t, "told to clear", b.spies[2].count("Túi đồ đã đầy"), 1)
	b.now = clock(15, 59, 59).AddDate(0, 0, 7)
	want(t, "until the next match", b.claim(3, appasura.ForLoss), "4754x1/true 4752x1/true ")
	b.now = clock(16, 0, 0).AddDate(0, 0, 7)
	_, _ = b.h.award(appasura.ForWin)(b.ctx(2), nil)
	want(t, "expired", b.spies[2].count("không tham gia"), 1)
}

func TestTheDeadDoNotFight(t *testing.T) {
	b := started(t)
	b.besiege(1, demonSoldier)
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 0 })
	want(t, "no battle", b.hit(1, demonSoldier), 0)
}
