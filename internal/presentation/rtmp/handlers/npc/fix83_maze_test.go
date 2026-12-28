// FIX_83 end to end: getting into the maze, what each of the 14 cells does, and the chest at the end.
package npc_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	appmaze "mcgame-server/internal/application/maze"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"
)

func TestFix83_MazeEntry(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	w := mt.walk(1)
	if w.Acts != appmaze.StartActs-1 || w.Pos != 1 || w.Skips != 3 || w.Recovers != 3 {
		t.Fatalf("walk %+v", w)
	}
	if mt.lastDisc(1) != w.Cell || w.Cell == 0 {
		t.Fatalf("the open cell %d was not shown, last panel %d", w.Cell, mt.lastDisc(1))
	}
	if len(mt.all(1, "onSceneEnter")) == 0 || len(mt.all(1, "onChangeScene")) != 0 {
		t.Fatal("entering must load the scene with onSceneEnter")
	}
	wire := mt.call(1, "getMazeData").(map[string]interface{})
	if wire["currentIndex"] != 1 || wire["0"] != true || wire["1"] != true || wire["2"] != false || len(wire) != 53+4 {
		t.Fatalf("map data %v", wire)
	}
	if mt.call(1, "mazeLeave") != true || len(mt.all(1, "leaveMaze")) != 1 {
		t.Fatal("leaving must close the maze panel")
	}
	mt.at(appmaze.ExitMapID, 1)
	if mt.call(1, "enterMaze") != false || !mt.heard(1, "hết lượt") || len(mt.gifts.tasks) != 0 {
		t.Fatalf("one entry a day; heard %v, tasks %v", mt.said(1), mt.gifts.tasks)
	}
	mt.now = mt.now.Add(24 * time.Hour)
	mt.goIn(1)
}

func TestFix83_MazeRefusals(t *testing.T) {
	cases := map[string]struct {
		prepare func(mt *mazeTrip)
		heard   string
	}{
		"level": {func(mt *mazeTrip) { mt.charRepo.chars[1].Level = 119 }, "Cần đạt cấp 120"},
		"group": {func(mt *mazeTrip) {
			_, _ = mt.groupRepo.Create(context.Background(), &domaingroup.Group{LeaderID: 1, Members: []domaingroup.Member{{CharID: 1, IsLeader: true}, {CharID: 2}}})
		}, "đi một mình"},
		"state store": {func(mt *mazeTrip) { mt.states.down = true }, "vui lòng thử lại"},
		"run store":   {func(mt *mazeTrip) { mt.runRepo.failProgress = true }, "vui lòng thử lại"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			mt := newMazeTrip(t, 1)
			tc.prepare(mt)
			if mt.call(1, "enterMaze") != false || !mt.heard(1, tc.heard) {
				t.Fatalf("heard %v", mt.said(1))
			}
			mt.at(appmaze.ExitMapID, 1)
			mt.states.down = false
			if day, err := mt.svc.Today(context.Background(), 1); err != nil || day.Entries != 1 {
				t.Fatalf("a refused entry must not use the day: %+v %v", day, err)
			}
		})
	}
}

func TestFix83_MazeOldUnfinishedWalkGivesTheEntryBack(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.states.rows[1] = map[string]interface{}{"day": gametime.DayKey(mt.now), "level": float64(4), "refreshNumFree": float64(0), "enterNumRemain": float64(0), "inMaze": true, "actNum": float64(12)}
	mt.goIn(1)
	if mt.walk(1).Colour != 4 {
		t.Fatalf("chest colour lost: %+v", mt.walk(1))
	}
	mt.call(1, "mazeLeave")
	if mt.call(1, "enterMaze") != false {
		t.Fatal("the entry came back twice")
	}
}

func TestFix83_MazeMoves(t *testing.T) {
	cases := map[string]struct {
		cell           int
		dice           []int
		pos, acts, end int
	}{
		"forward 2": {appmaze.CellHop, []int{1, 1}, 8, -1, 0},
		"forward 1": {appmaze.CellHop, []int{0, 1}, 7, -1, 0},
		"back 2":    {appmaze.CellHop, []int{1, 0}, 4, -1, 0},
		"start":     {appmaze.CellWarp, []int{0}, 1, -1, 0},
		"tired 3":   {appmaze.CellTire, []int{2}, 6, -4, 0},
		"rested 3":  {appmaze.CellRest, []int{2}, 6, 2, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			mt := newMazeTrip(t, 1)
			mt.goIn(1)
			mt.open(1, tc.cell, tc.dice...)
			before := mt.walk(1).Acts
			mt.call(1, "mazeConfirm")
			w := mt.walk(1)
			if w.Pos != tc.pos || w.Acts != before+tc.acts {
				t.Fatalf("at %d with %d actions, want %d with %d", w.Pos, w.Acts, tc.pos, before+tc.acts)
			}
			if mt.lastDisc(1) != w.Cell {
				t.Fatal("the next cell was not shown")
			}
		})
	}
}

func TestFix83_MazeHealthCells(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.charRepo.chars[1].CurrentHP = 1 << 30
	mt.open(1, appmaze.CellSpring)
	mt.call(1, "mazeConfirm")
	full := mt.char(1).CurrentHP
	if full <= 0 || full == 1<<30 {
		t.Fatalf("a spring must stop at the maximum, hp %d", full)
	}
	mt.open(1, appmaze.CellTrap)
	mt.call(1, "mazeConfirm")
	if got := mt.char(1).CurrentHP; got != full-full/5 {
		t.Fatalf("trap: hp %d of %d", got, full)
	}
	mt.charRepo.chars[1].CurrentHP = 1
	mt.open(1, appmaze.CellTrap)
	mt.call(1, "mazeConfirm")
	if got := mt.char(1).CurrentHP; got != 1 {
		t.Fatalf("a trap must not kill, hp %d", got)
	}
}

func TestFix83_MazeBattles(t *testing.T) {
	exp := predef.BasicGetExp[120]
	for cell, pct := range map[int]int64{appmaze.CellRiot: 20, appmaze.CellElite: 30, appmaze.CellAmbush: 40, appmaze.CellBoss: 100} {
		t.Run(appmaze.CellName(cell), func(t *testing.T) {
			mt := newMazeTrip(t, 1)
			mt.goIn(1)
			mt.open(1, cell)
			mt.call(1, "mazeConfirm")
			battle := mt.battle(1)
			if battle == nil {
				t.Fatal("no battle")
			}
			step := mt.walk(1).Step
			for _, method := range []string{"mazeConfirm", "mazeSkip", "mazeLeave", "mazeRecover"} {
				mt.call(1, method, map[string]interface{}{"recover": true})
			}
			if again := mt.battle(1); again == nil || again.ID != battle.ID || mt.walk(1).Step != step || mt.walk(1).Recovers != 3 {
				t.Fatal("the maze must wait for the battle")
			}
			before := mt.char(1).CumulativeExpCapped()
			mt.settle(1, combatdomain.SidePlayer)
			if !mt.heard(1, fmt.Sprintf("Nhận %d EXP Mê Trận.", exp*pct/100)) || mt.char(1).CumulativeExpCapped() < before {
				t.Fatalf("heard %v", mt.said(1))
			}
			if w := mt.walk(1); w.Step != step+1 || w.Phase != "" || w.Owed != 0 {
				t.Fatalf("a finished battle must open the next cell: %+v", w)
			}
		})
	}
}

func TestFix83_MazeLostBattle(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.charRepo.chars[1].CurrentHP = 1 << 30
	mt.open(1, appmaze.CellSpring)
	mt.call(1, "mazeConfirm")
	full := mt.char(1).CurrentHP
	mt.open(1, appmaze.CellBoss)
	mt.call(1, "mazeConfirm")
	for _, p := range mt.battle(1).Participants {
		if !p.IsNPC {
			p.CurrentHP, p.IsAlive = 0, false
		}
	}
	mt.settle(1, combatdomain.SideEnemy)
	if got := mt.char(1).CurrentHP; got != full-full/5 {
		t.Fatalf("a lost battle costs 20%% of the health: %d of %d", got, full)
	}
	if mt.heard(1, "EXP Mê Trận") || mt.walk(1).Owed != 0 {
		t.Fatalf("a lost battle pays nothing; heard %v", mt.said(1))
	}
	mt.at(appmaze.MapID, 1)
	if mt.walk(1).Phase != "" {
		t.Fatal("the walk goes on after a lost battle")
	}
}

func TestFix83_MazeLuckLastsForTheWalk(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	plain := mt.fightStats()
	mt.open(1, appmaze.CellLuck)
	mt.call(1, "mazeConfirm")
	mt.wait()
	if len(mt.all(1, "upMazeBuff")) == 0 {
		t.Fatal("the buff was not shown")
	}
	for range 2 {
		lucky := mt.fightStats()
		for i := range plain {
			if lucky[i] != plain[i]+plain[i]*20/100 {
				t.Fatalf("stat %d is %d, was %d", i, lucky[i], plain[i])
			}
		}
	}
}

func (mt *mazeTrip) fightStats() []int {
	mt.t.Helper()
	mt.open(1, appmaze.CellRiot)
	mt.call(1, "mazeConfirm")
	var out []int
	for _, p := range mt.battle(1).Participants {
		if !p.IsNPC {
			out = append(out, p.Attack, p.MagicAttack, p.Defense, p.MagicDefense, p.Speed, p.MaxHP)
		}
	}
	mt.settle(1, combatdomain.SidePlayer)
	return out
}

func TestFix83_MazeChest(t *testing.T) {
	want := map[int][5]int64{1: {2, 1, 0, 1, 30}, 2: {3, 2, 1, 1, 40}, 3: {5, 3, 2, 2, 60}, 4: {8, 4, 5, 3, 80}, 5: {14, 9, 10, 4, 100}}
	for colour, row := range want {
		for _, medal := range []bool{true, false} {
			if !medal && row[4] == 100 {
				continue
			}
			t.Run(fmt.Sprintf("colour %d medal %v", colour, medal), func(t *testing.T) {
				mt := newMazeTrip(t, 1)
				mt.goIn(1)
				mt.edit(1, map[string]interface{}{"colour": colour})
				roll := int(row[4]) - 1
				if !medal {
					roll++
				}
				mt.open(1, appmaze.CellWarp, 1, roll)
				mt.call(1, "mazeConfirm")
				mt.at(appmaze.ExitMapID, 1)
				if !mt.heard(1, fmt.Sprintf("%d EXP", predef.BasicGetExp[120]*row[0]*5/2)) {
					t.Fatalf("heard %v", mt.said(1))
				}
				for i, item := range []int{3804, 3805, 3816} {
					if got := mt.countBagItem(1, item); int64(got) != row[i+1] {
						t.Fatalf("item %d x%d, want %d", item, got, row[i+1])
					}
				}
				if (len(mt.gifts.medals) == 1) != medal || !slices.Equal(mt.gifts.tasks, []int{1}) {
					t.Fatalf("medals %v, daily task %v", mt.gifts.medals, mt.gifts.tasks)
				}
				if len(mt.all(1, "leaveMaze")) != 1 {
					t.Fatal("the maze panel stays open")
				}
				mt.call(1, "mazeConfirm")
				if mt.countBagItem(1, 3804) != int(row[1]) || len(mt.gifts.tasks) != 1 {
					t.Fatal("the chest was paid twice")
				}
			})
		}
	}
}

func TestFix83_MazeWayOutIsRetried(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.runRepo.failLeave = true
	mt.open(1, appmaze.CellWarp, 1, 0, 0)
	mt.call(1, "mazeConfirm")
	mt.at(appmaze.MapID, 1)
	mt.runRepo.failLeave = false
	mt.touch(1, appmaze.GuideNPC)
	mt.at(appmaze.ExitMapID, 1)
	if mt.countBagItem(1, 3804) != 1 || len(mt.gifts.tasks) != 1 || len(mt.gifts.medals) != 1 {
		t.Fatalf("the chest must be paid once: feed %d, tasks %v, medals %v", mt.countBagItem(1, 3804), mt.gifts.tasks, mt.gifts.medals)
	}
}

func TestFix83_MazeWalkedToTheEnd(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.edit(1, map[string]interface{}{"pos": appmaze.End - 1, "skips": 1})
	mt.call(1, "mazeSkip")
	mt.at(appmaze.ExitMapID, 1)
	if len(mt.gifts.tasks) != 1 || mt.countBagItem(1, 3804) != 1 {
		t.Fatalf("no chest; heard %v", mt.said(1))
	}
}

func TestFix83_MazeOutOfActions(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.edit(1, map[string]interface{}{"acts": 2})
	mt.open(1, appmaze.CellTire, 2)
	mt.call(1, "mazeConfirm")
	mt.at(appmaze.ExitMapID, 1)
	if !mt.heard(1, "hết Lực Hành Động") || mt.countBagItem(1, 3804) != 0 || len(mt.gifts.tasks) != 0 {
		t.Fatalf("no chest without reaching the end; heard %v", mt.said(1))
	}
}
