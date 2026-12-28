// The eight floors that are mostly battles (2, 4, 6, 9, 14, 15, 23, 24) and the Sea King.
package sunken

import (
	"fmt"
	"time"
)

const (
	guardTide  = 0
	guardStone = 1

	creatureMine = 2348
	creatureTwin = 2351
)

func init() {
	addFloor(2, fightSeries(2653, RavineGroups, func(m *move, f *Fight) {
		f.HPPct += RavineStepPct * m.f.Cur
		f.AtkPct += RavineStepPct * m.f.Cur
	}))
	addFloor(4, guardFloor())
	pressure := fightSeries(2660, len(PressureWindows), func(m *move, f *Fight) {
		window := PressureWindows[m.f.Cur]
		f.HPPct = PressureHPPct[m.f.Cur]
		f.Rules.WinFrom, f.Rules.WinTo = window[0], window[1]
	})
	pressure.hud = func(c *City, _ time.Time, out map[string]interface{}) {
		window := PressureWindows[min(c.Floor.Cur, len(PressureWindows)-1)]
		out["window"] = map[string]interface{}{"from": window[0], "to": window[1]}
	}
	addFloor(6, pressure)
	addFloor(9, fightSeries(2673, MineFights, func(_ *move, f *Fight) {
		f.Rules.DeadlineID, f.Rules.DeadlineRound = creatureMine, MineRound
	}))
	addFloor(14, fightSeries(2680, TideFights, func(_ *move, f *Fight) { f.Rules.TeamHealPct = TideHealPct }))
	addFloor(15, fightSeries(2681, TwinFights, func(_ *move, f *Fight) {
		f.Rules.TwinID, f.Rules.TwinHPPct = creatureTwin, TwinRevivePct
	}))
	addFloor(23, fightSeries(2692, CrabFights, func(_ *move, f *Fight) {
		f.DefPct += CrabDefensePct
		f.Rules.ReflectPct = CrabReflectPct
	}))
	addFloor(24, fightSeries(2693, MirrorFights, func(_ *move, f *Fight) { f.Rules.Mirror = true }))
	addFloor(BossFloor, bossFloor())
}

func guardFloor() *floorRule {
	names := [2]string{"Hộ Vệ Triều", "Hộ Vệ Đá"}
	revive := func(m *move) {
		for i := range names {
			if m.f.Down[i] && !m.f.Down[1-i] && m.now.UnixMilli() >= m.f.At[i]+GuardWindow.Milliseconds() {
				delete(m.f.Down, i)
				m.f.Cur = 0
				m.say(names[i] + " đã sống lại!")
			}
		}
	}
	leaderOnly(2657, 2658)
	return &floorRule{
		goal:   2,
		layout: []Obj{guardTide: {NPC: 2657}, guardStone: {NPC: 2658}},
		touch:  func(m *move) { m.fight(m.npc()) },
		won: func(m *move) {
			revive(m)
			m.f.down(m.at)
			m.f.stamp(m.at, m.now)
			m.f.Cur = len(m.f.Down)
			m.done = m.f.Cur == 2
			if !m.done {
				m.say(fmt.Sprintf("Hạ %s trong %d phút, nếu không %s sẽ sống lại.", names[1-m.at], int(GuardWindow.Minutes()), names[m.at]))
			}
		},
		tick: revive,
		hud: func(c *City, _ time.Time, out map[string]interface{}) {
			guard := map[string]interface{}{"a": c.Floor.Down[guardTide], "b": c.Floor.Down[guardStone], "reviveAt": 0}
			for i := range names {
				if c.Floor.Down[i] && !c.Floor.Down[1-i] {
					guard["reviveAt"] = float64(c.Floor.At[i] + GuardWindow.Milliseconds())
				}
			}
			out["guard"] = guard
		},
	}
}

func bossFloor() *floorRule {
	return &floorRule{
		goal:   1,
		layout: []Obj{{NPC: npcBoss}},
		touch: func(m *move) {
			f := m.fight(npcBoss)
			f.Rounds = BossRounds
			f.Rules.LeadHP = m.city.BossHP
			f.Rules.PhaseHPPct, f.Rules.PhaseSkills = BossPhasePct, BossPhaseSkills
		},
		won: func(m *move) {
			m.f.Cur, m.city.BossHP, m.done = 1, 0, true
		},
		lost: func(m *move) {
			if m.leadHP > 0 && (m.city.BossHP == 0 || m.leadHP < m.city.BossHP) {
				m.city.BossHP = m.leadHP
			}
		},
		hud: func(c *City, _ time.Time, out map[string]interface{}) {
			hp, phase := c.BossHP, 1
			if hp == 0 && c.Floor.Cur == 0 {
				hp = c.BossMax
			}
			if hp*100 <= c.BossMax*BossPhasePct {
				phase = 2
			}
			out["boss"] = map[string]interface{}{"hp": hp, "maxHp": c.BossMax, "phase": phase}
		},
	}
}
