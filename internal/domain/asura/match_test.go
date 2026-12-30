// The field on its own: squads march and trade blows, towers and cities shoot, upgrades, health of the shared city, saving and judging.
package asura

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

var t0 = time.Date(2026, 3, 28, 16, 0, 0, 0, gametime.ICT)

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

func (m *Match) run(from time.Time, d time.Duration) time.Time {
	end := from.Add(d)
	for now := from; now.Before(end); {
		now = now.Add(2 * time.Second)
		m.Step(now)
	}
	return end
}

func alive(m *Match, side int) int {
	n := 0
	for _, u := range m.Units() {
		if u.Kind == Soldier && u.Side == side && !u.Dead() {
			n++
		}
	}
	return n
}

func TestCalendar(t *testing.T) {
	c := Latest(t0)
	want(t, "key", c.Key(), "2026-03-28")
	want(t, "before opening", Latest(t0.Add(-31*time.Minute)).Key(), "2026-03-21")
	want(t, "opening", Latest(t0.Add(-30*time.Minute)).Key(), "2026-03-28")
	want(t, "awards of last week", Fought(t0.Add(-time.Second)).Key(), "2026-03-21")
	want(t, "awards of today", Fought(t0).Key(), "2026-03-28")
	for _, x := range []struct {
		at                             time.Duration
		lobby, drawing, fighting, over bool
		wave                           int
	}{{-time.Second, true, false, false, false, 0}, {0, false, true, true, false, 0}, {2 * time.Minute, false, false, true, false, 0},
		{3 * time.Minute, false, false, true, false, 1}, {2*time.Hour - time.Second, false, false, true, false, 39}, {2 * time.Hour, false, false, false, true, 40}} {
		now := t0.Add(x.at)
		if c.Lobby(now) != x.lobby || c.Drawing(now) != x.drawing || c.Fighting(now) != x.fighting || c.Over(now) != x.over || c.Wave(now) != x.wave {
			t.Fatalf("calendar wrong at %v", x.at)
		}
	}
	for rank, pack := range map[int]int{0: 0, 1: 4754, 2: 4755, 3: 4756, 4: 4757, 10: 4757, 11: 0} {
		want(t, "pack", RankPack(rank, 30), pack)
	}
	want(t, "below 30 points", RankPack(1, 29), 0)
}

func TestSquadsMeetAndFall(t *testing.T) {
	m := NewMatch(t0)
	want(t, "buildings", len(m.Units()), 18)
	fresh := m.Reinforce(0, t0)
	want(t, "squads", len(fresh), 30)
	want(t, "same wave", len(m.Reinforce(0, t0)), 0)
	a := m.Unit(soldierSerial)
	want(t, "first line", a.NPC, 2146)
	want(t, "second line", m.Unit(soldierSerial+3).NPC, 2147)
	want(t, "demons", m.Unit(soldierSerial+15).NPC, 2149)
	want(t, "start", a.X(), 1300)
	now := m.run(t0, 10*time.Second)
	want(t, "marched", a.X(), 1708)
	want(t, "demons marched", m.Unit(soldierSerial+15).X(), 4492)
	want(t, "nothing to tell", len(m.Changes()), 0)
	m.SetBattle(a, true)
	want(t, "battle told", len(m.Changes()), 1)
	now = m.run(now, 10*time.Second)
	want(t, "stands in battle", a.X(), 1708)
	m.SetBattle(a, false)
	now = m.run(now, 26*time.Second)
	want(t, "not yet", alive(m, Alliance), 15)
	now = m.run(now, 15*time.Second)
	if u := m.Unit(soldierSerial + 1); !u.Attack || u.HP >= SoldierHP {
		t.Fatalf("must fight by now: %+v", u)
	}
	m.run(now, 3*time.Minute)
	if alive(m, Demons) != 0 {
		t.Fatalf("%d demons left", alive(m, Demons))
	}
	fallen := 0
	for _, u := range m.Changes() {
		if u.Dead() {
			fallen++
		}
	}
	if fallen < 15 || m.Unit(soldierSerial+15) != nil {
		t.Fatalf("the fallen must be told once and removed: %d", fallen)
	}
	for _, u := range m.Changes() {
		if u.Dead() {
			t.Fatal("told twice")
		}
	}
}

func TestBuildingsAndUpgrades(t *testing.T) {
	m := NewMatch(t0)
	outer, city := m.Unit(towerSerial+2*Lanes), m.Unit(citySerial+Lanes)
	want(t, "outer demon tower", outer.NPC, 2148)
	want(t, "demon city", city.NPC, 2151)
	want(t, "support of the demons", m.SupportAt(3550, 800), Demons)
	want(t, "out of range", m.SupportAt(3550, 801), 0)
	want(t, "wound", m.Hurt(outer, TowerHP-1), false)
	want(t, "blow", m.Hurt(outer, 5), true)
	want(t, "dead already", m.Hurt(outer, 5), false)
	want(t, "ruins do not shoot", m.SupportAt(3550, 800), 0)
	want(t, "one tower", m.Level(Alliance), 0)
	m.Hurt(m.Unit(outer.Serial+1), TowerHP)
	want(t, "two towers", m.Level(Alliance), 1)
	want(t, "the others", m.Level(Demons), 0)
	want(t, "upgraded", m.Reinforce(0, t0)[0].NPC, 2157)
	for i := 2; i < 6; i++ {
		m.Hurt(m.Unit(outer.Serial+i), TowerHP)
	}
	want(t, "highest level", m.Level(Alliance), 2)
	want(t, "unhurt cities tie", m.Judge(1), Demons)
	m.Hurt(city, 10)
	want(t, "shared health", m.Unit(city.Serial+2).HP, CityHP-10)
	want(t, "stronger city", m.Judge(1), Alliance)
	want(t, "the own city", m.Unit(citySerial).HP, CityHP)
	m.Kills[Demons] = 4
	back := Restore(m.Save(), t0)
	want(t, "saved kills", back.Kills[Demons], 4)
	want(t, "saved city", back.City[Demons], CityHP-10)
	want(t, "saved gate", back.Unit(city.Serial).HP, CityHP-10)
	want(t, "saved ruins", back.Unit(outer.Serial).Dead(), true)
	want(t, "saved level", back.Level(Alliance), 2)
	want(t, "goes on", m.Ended(), false)
	m.Hurt(city, CityHP)
	want(t, "over", m.Ended(), true)
	want(t, "winner", m.Judge(1), Alliance)
	m.Winner = Alliance
	want(t, "no more squads", len(m.Reinforce(1, t0)), 0)
	want(t, "no more blows", m.Hurt(m.Unit(towerSerial), TowerHP), false)
}

func TestTowersStopASquad(t *testing.T) {
	m := NewMatch(t0)
	for _, u := range m.Reinforce(0, t0) {
		if u.Side == Demons {
			m.Hurt(u, u.HP)
		}
	}
	m.Changes()
	m.run(t0, 3*time.Minute)
	want(t, "squads fell", alive(m, Alliance), 0)
	tower := m.Unit(towerSerial + 2*Lanes)
	if tower.HP == TowerHP || tower.HP < TowerHP*8/10 {
		t.Fatalf("tower health %d", tower.HP)
	}
	want(t, "city untouched", m.City[Demons], CityHP)
	for i := 0; i < 6; i++ {
		m.Hurt(m.Unit(tower.Serial+i), TowerHP)
	}
	for _, u := range m.Reinforce(1, t0.Add(3*time.Minute)) {
		if u.Side == Demons {
			m.Hurt(u, u.HP)
		}
	}
	m.run(t0.Add(3*time.Minute), 3*time.Minute)
	if m.City[Demons] > CityHP*99/100 || m.City[Demons] < CityHP*7/10 {
		t.Fatalf("city health %d", m.City[Demons])
	}
}

func TestRanges(t *testing.T) {
	m := NewMatch(t0)
	m.Reinforce(0, t0)
	s, tower := m.Unit(soldierSerial+1), m.Unit(towerSerial)
	want(t, "soldier sees", s.Alerted(1500, 400), true)
	want(t, "soldier does not", s.Alerted(1501, 400), false)
	want(t, "tower sees", tower.Alerted(2900, 400), true)
	want(t, "tower does not", tower.Alerted(2901, 400), false)
	want(t, "at the spring", AtSpring(Alliance, 300, 1200), true)
	want(t, "beside it", AtSpring(Alliance, 300, 1201), false)
	want(t, "spring of the others", AtSpring(Alliance, 5950, 1000), false)
	want(t, "springs", len(Springs()), 4)
	x, y := Base(Demons, 3)
	want(t, "base", [2]int{x, y}, [2]int{5950, 2100})
	want(t, "in reach", Near(0, 0, 300, 400), true)
	want(t, "out of reach", Near(0, 0, 301, 400), false)
}

func TestAFightIsPrivate(t *testing.T) {
	m := NewMatch(t0)
	m.Reinforce(0, t0)
	now := m.run(t0, 41*time.Second)
	u := m.Unit(soldierSerial + 15)
	m.SetBattle(u, true)
	before := u.HP
	m.run(now, 20*time.Second)
	want(t, "nobody else hits it", u.HP, before)
	want(t, "the others are hit", m.Unit(u.Serial+1) == nil || m.Unit(u.Serial+1).HP < SoldierHP, true)
}
