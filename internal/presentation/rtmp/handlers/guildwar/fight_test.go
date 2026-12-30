// Attacks on the field: who may attack whom, who joins, what it costs, and what happens to the fallen.
package guildwar

import (
	"context"
	"fmt"
	"testing"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/guildwar"
)

func (b *bench) hit(id, target int64) bool { return b.h.Attack(b.ctx(id), id, target) }

func (b *bench) edit(id int64, level, hp, x int) {
	char := b.chars.Get(id)
	char.Level, char.CurrentHP, char.PosX = level, hp, x
	_ = b.chars.Update(context.Background(), char)
}

func TestFix96_WhoMayBeAttacked(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 13, 21, 22, 23)
	b.now = clock(20, 0).Add(-time.Second)
	want(t, "before 20:00", b.hit(11, 21), false)
	b.now = clock(20, 50)
	want(t, "after 20:50", b.hit(11, 21), false)
	b.now = clock(20, 30)
	want(t, "own guild", b.hit(11, 12), false)
	want(t, "stranger", b.hit(11, 31), false)
	want(t, "from outside", b.hit(31, 11), false)
	want(t, "not the leader", b.hit(12, 21), false)
	b.edit(21, 100, 100, 301)
	want(t, "too far", b.hit(11, 21), false)
	b.edit(21, 130, 100, 300)
	want(t, "30 levels above", b.hit(11, 21), false)
	want(t, "30 levels above through a member", b.hit(11, 22), false)
	b.edit(21, 100, 0, 0)
	want(t, "fallen target", b.hit(11, 21), false)
	b.edit(21, 129, 100, 300)
	b.edit(11, 100, 0, 0)
	want(t, "fallen attacker", b.hit(11, 21), false)
	b.edit(11, 100, 100, 0)
	b.noFight = errDown
	want(t, "no battle", b.hit(11, 21), false)
	want(t, "no charge", b.row(11).Points+b.row(21).Points, 200)
	b.noFight = nil
	want(t, "fair", b.hit(11, 22), true)
	want(t, "teams", fmt.Sprint(b.started[0]), "[[11 12 13] [21 22 23]]")
	want(t, "leaders pay", fmt.Sprint(b.row(11).Points, b.row(12).Points, b.row(21).Points, b.row(22).Points), "95 100 95 100")
	want(t, "busy", b.hit(11, 21), false)
}

func TestFix96_OnlyThoseWhoCanFightJoin(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 13, 21, 22, 23)
	b.edit(12, 100, 0, 0)
	b.groups[11].Members[2].AFK = true
	b.TransportPlayer(22, 61, 0, 0)
	b.conns[23].SetChannelID(1)
	want(t, "attack", b.hit(11, 21), true)
	want(t, "teams", fmt.Sprint(b.started[0]), "[[11] [21]]")

	b = newBench(t)
	b.war(12, 13, 21, 22, 23)
	want(t, "no leader on the field", b.hit(12, 23), true)
	want(t, "teams", fmt.Sprint(b.started[0]), "[[12] [21 23 22]]")
	b = newBench(t)
	b.war(11, 21, 22)
	b.groups[11] = nil
	b.groups[22].LeaderID = 31
	want(t, "without a group", b.hit(11, 22), true)
	want(t, "teams", fmt.Sprint(b.started[0]), "[[11] [22]]")
}

func TestFix96_TheFallen(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 13, 21, 22, 23)
	b.now = clock(20, 10)
	b.hit(11, 21)
	for _, id := range []int64{12, 13, 21} {
		b.TransportPlayer(id, domain.MapID, 7, 7)
	}
	b.finish(combatdomain.SidePlayer, 13, 21, 22, 23)
	want(t, "points", fmt.Sprint(b.row(11).Points, b.row(12).Points, b.row(13).Points, b.row(21).Points, b.row(22).Points), "95 100 80 75 80")
	want(t, "at the base", b.place[21], appguildwar.Bases[1])
	want(t, "own base", b.place[13], appguildwar.Bases[0])
	want(t, "standing stays", b.place[12], [2]int{7, 7})
	want(t, "healed", fmt.Sprint(b.healed), "map[13:1 21:1 22:1 23:1]")
	want(t, "told", b.spies[21].count("mất 20 điểm hành động, còn 75"), 1)
	want(t, "guarded", b.hit(11, 21), false)
	b.now = b.now.Add(59 * time.Second)
	want(t, "still guarded", b.hit(11, 22), false)
	b.now = b.now.Add(time.Second)
	want(t, "guard over", b.hit(11, 22), true)
}

func TestFix96_AGuardedLeaderStaysOut(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 21, 22, 23)
	b.hit(21, 11)
	b.finish(combatdomain.SidePlayer, 21, 11, 12)
	want(t, "attack on a member", b.hit(11, 22), true)
	want(t, "teams", fmt.Sprint(b.started[1]), "[[11 12] [22]]")
}

func TestFix96_AttackingGivesUpTheGuard(t *testing.T) {
	b := newBench(t)
	b.war(11, 21)
	b.hit(11, 21)
	b.finish(combatdomain.SidePlayer, 21)
	want(t, "guarded", b.hit(11, 21), false)
	want(t, "strikes back", b.hit(21, 11), true)
	b.finish(combatdomain.SidePlayer)
	b.h.guarded[11] = time.Time{}
	want(t, "guard given up", b.hit(11, 21), true)
}

func TestFix96_WhoCountsAsFallen(t *testing.T) {
	for name, c := range map[string]struct {
		winner combatdomain.Side
		round  int
		fled   bool
		fell   string
	}{
		"attacker disconnects": {winner: combatdomain.SideEnemy, round: 3, fell: "[11]"},
		"attacker flees":       {winner: combatdomain.SideEnemy, round: combatdomain.MaxRounds, fled: true, fell: "[11]"},
		"defender gives up":    {winner: combatdomain.SidePlayer, round: 3, fell: "[21]"},
		"time runs out":        {winner: combatdomain.SideEnemy, round: combatdomain.MaxRounds, fell: "[]"},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.war(11, 21)
			b.hit(11, 21)
			battle := b.battles[0]
			battle.CurrentRound = c.round
			if c.fled {
				battle.SetPlayerFled()
			}
			b.finish(c.winner)
			fell := []int64{}
			for _, id := range []int64{11, 21} {
				if b.row(id).Points == 75 {
					fell = append(fell, id)
				}
			}
			want(t, "fallen", fmt.Sprint(fell), c.fell)
		})
	}
}

func TestFix96_AGroupAcrossGuildsIsNoArmy(t *testing.T) {
	b := newBench(t)
	b.war(11, 21, 22)
	b.groups[11].Members[1].CharID = 21
	want(t, "attack", b.hit(11, 22), true)
	want(t, "teams", fmt.Sprint(b.started[0]), "[[11] [21 22]]")
}

func TestFix96_NobodyIsPulledOutOfABattle(t *testing.T) {
	b := newBench(t)
	b.war(11, 21, 22)
	b.store.fighters[warKey][21].Points = 5
	b.hit(11, 21)
	want(t, "out of points", b.row(21).State, "out")
	b.at(clock(20, 1))
	want(t, "still fighting", b.mapOf(21), domain.MapID)
	b.finish(combatdomain.SidePlayer, 21, 22)
	b.at(clock(20, 2))
	want(t, "home afterwards", b.mapOf(21), domain.HomeMapID)
}

func TestFix96_NoPointsNoField(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 21, 22)
	b.store.fighters[warKey][21].Points = 25
	b.hit(11, 21)
	b.finish(combatdomain.SidePlayer, 21)
	want(t, "out", b.row(21).State, "out")
	want(t, "until the sweep", b.mapOf(21), domain.MapID)
	b.at(clock(20, 1))
	want(t, "sent home", b.mapOf(21), domain.HomeMapID)
	want(t, "told", b.spies[21].count("hết điểm hành động"), 1)
	want(t, "cannot be attacked", b.hit(11, 21), false)
	want(t, "match goes on", b.store.matches[warKey][0].State, "open")
}

func TestFix96_AFallAfterTheTruceIsFree(t *testing.T) {
	b := newBench(t)
	b.war(11, 21)
	b.now = clock(20, 49)
	b.hit(11, 21)
	b.at(clock(20, 50))
	want(t, "fighters are left alone", b.mapOf(21), domain.MapID)
	b.finish(combatdomain.SidePlayer, 21)
	want(t, "no charge", b.row(21).Points, 95)
	want(t, "healed all the same", b.healed[21], 1)
	b.finish(combatdomain.SidePlayer, 21)
	want(t, "a battle ends once", b.healed[21], 1)
}

func TestFix96_TheDisconnectedFallenWakesAtTheBase(t *testing.T) {
	b := newBench(t)
	b.war(11, 21, 22)
	b.hit(11, 21)
	b.drop(21)
	b.finish(combatdomain.SidePlayer, 21, 22)
	want(t, "charged", b.row(21).Points, 75)
	b.connect(21, domain.MapID, 0)
	b.at(clock(20, 1))
	want(t, "healed on return", b.healed[21], 1)
	want(t, "at the base", b.place[21], appguildwar.Bases[1])
}

func TestFix96_HealerAndGuildLock(t *testing.T) {
	b := newBench(t)
	b.war(11, 21)
	b.h.Click(b.ctx(11), 11, domain.HealerNPC)
	b.do(11, healFunc)
	want(t, "healed", b.healed[11], 1)
	b.do(31, healFunc)
	want(t, "only on the field", b.healed[31], 0)
	b.hit(11, 21)
	b.do(11, healFunc, leaveYes)
	want(t, "not in battle", b.healed[11], 1)
	want(t, "no walking out of a battle", b.row(11).State, "in")
	for guild, locked := range map[int64]bool{1: true, 2: true, 3: false} {
		got, err := b.h.AtWar(context.Background(), guild)
		if err != nil || got != locked {
			t.Fatal(guild, got, err)
		}
	}
	for _, when := range []time.Time{clock(19, 44), clock(21, 0)} {
		b.now = when
		if got, _ := b.h.AtWar(context.Background(), 1); got {
			t.Fatal("locked at", when)
		}
	}
	b.now, b.store.fail = clock(20, 0), errDown
	if _, err := b.h.AtWar(context.Background(), 1); err == nil {
		t.Fatal("error hidden")
	}
}
