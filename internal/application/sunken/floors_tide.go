// Floors about currents and waves: giant squid (10), forked currents (20), monster waves (21), coral fort (22).
package sunken

import (
	"fmt"
	"slices"
	"time"
)

func init() {
	addFloor(10, squidFloor())
	addFloor(forkFloor, currentFloor())
	addFloor(21, waveFloor())
	addFloor(22, fortFloor())
}

func squidFloor() *floorRule {
	const body = SquidArms
	settle := func(m *move) {
		first := m.f.At[body]
		if first > 0 && m.now.UnixMilli() >= first+SquidRegrow.Milliseconds() {
			m.f.Down, m.f.At, m.f.Cur = nil, nil, 0
			m.say("Các xúc tu đã mọc lại!")
		}
	}
	leaderOnly(2674, 2675)
	return &floorRule{
		goal:   SquidArms + 1,
		layout: append(copies(2674, SquidArms), Obj{NPC: 2675}),
		touch: func(m *move) {
			settle(m)
			if m.at == body && len(m.f.Down) < SquidArms {
				m.Note = fmt.Sprintf("Hãy hạ đủ %d xúc tu trước.", SquidArms)
				return
			}
			m.fight(m.npc())
		},
		won: func(m *move) {
			m.done = m.at == body
			if !m.done {
				settle(m)
				if len(m.f.Down) == 0 {
					m.f.stamp(body, m.now)
				}
			}
			m.f.down(m.at)
			m.f.Cur = len(m.f.Down)
		},
		tick: settle,
		hud: func(c *City, _ time.Time, out map[string]interface{}) {
			squid := map[string]interface{}{"open": len(c.Floor.Down) >= SquidArms, "regrowAt": 0}
			if first := c.Floor.At[body]; first > 0 {
				squid["regrowAt"] = float64(first + SquidRegrow.Milliseconds())
			}
			out["squid"] = squid
		},
	}
}

func currentFloor() *floorRule {
	const foe = 3
	leaderOnly(2687, 2688)
	return &floorRule{
		goal:   1,
		layout: []Obj{{NPC: 2687, Name: "Dòng Êm"}, {NPC: 2687, Name: "Dòng Xiết"}, {NPC: 2687, Name: "Dòng Xoáy"}, {NPC: 2688}},
		shows:  func(f *Floor, i int) bool { return (i == foe) == (f.Pick > 0) },
		touch: func(m *move) {
			if m.at != foe {
				m.f.Pick = m.at + 1
				if m.f.Pick == CurrentCalm {
					m.f.Max = CalmFights
				}
				m.say("Đội đi theo " + floorRules[forkFloor].layout[m.at].Name + ".")
				if m.f.Pick == CurrentWhirl && m.roll(100) < WhirlPassPct {
					m.f.Cur, m.done = 1, true
					m.say("Dòng Xoáy cuốn cả đội qua an toàn!")
				}
				return
			}
			f := m.fight(2688)
			switch m.f.Pick {
			case CurrentSwift:
				f.Rounds = SwiftRounds
			case CurrentWhirl:
				f.HPPct += WhirlPowerPct
				f.AtkPct += WhirlPowerPct
			}
		},
		won: func(m *move) {
			m.f.Cur++
			m.done = m.f.Cur >= m.f.Max
			if m.done && m.f.Pick == CurrentSwift {
				if m.city.Bonus == nil {
					m.city.Bonus = make(map[int]int)
				}
				m.city.Bonus[m.city.Stage] = SwiftBeans
			}
		},
		hud: func(c *City, _ time.Time, out map[string]interface{}) { out["fork"] = c.Floor.Pick - 1 },
	}
}

func waveFloor() *floorRule {
	rise := func(m *move) {
		free := make([]int, 0, WaveSpots)
		for i := range WaveSpots {
			if !slices.Contains(m.f.Key, i) {
				free = append(free, i)
			}
		}
		if len(free) > 0 {
			m.f.Key = append(m.f.Key, free[m.roll(len(free))])
		}
		m.f.Clock = m.now.Add(WaveEvery).UnixMilli()
	}
	leaderOnly(2689)
	return &floorRule{
		goal:   WaveNeed,
		layout: copies(2689, WaveSpots),
		begin:  rise,
		shows:  func(f *Floor, i int) bool { return slices.Contains(f.Key, i) },
		touch:  func(m *move) { m.fight(2689) },
		won: func(m *move) {
			m.f.Key = slices.DeleteFunc(m.f.Key, func(i int) bool { return i == m.at })
			m.f.Cur++
			m.done = m.f.Cur >= WaveNeed
		},
		tick: func(m *move) {
			for m.f.expired(m.now) {
				due := m.f.Clock
				rise(m)
				m.f.Clock = due + WaveEvery.Milliseconds()
				m.say("Một bầy thủy quái trồi lên!")
				if len(m.f.Key) >= WaveFlood {
					m.f.Key, m.drown = nil, true
					m.say("Ngập nước! Đội mất 1 dưỡng khí, các bầy bị cuốn đi.")
					rise(m)
					return
				}
			}
		},
		hud: func(c *City, _ time.Time, out map[string]interface{}) { out["waves"] = len(c.Floor.Key) },
	}
}

func fortFloor() *floorRule {
	const chief = FortTowers
	leaderOnly(2690, 2691)
	return &floorRule{
		goal:   1,
		layout: append(copies(2690, FortTowers), Obj{NPC: 2691}),
		touch: func(m *move) {
			f := m.fight(m.npc())
			if m.at == chief {
				power := TowerPowerPct * (FortTowers - len(m.f.Down))
				f.HPPct += power
				f.AtkPct += power
			}
		},
		won: func(m *move) {
			if m.at == chief {
				m.f.Cur, m.done = 1, true
				return
			}
			m.f.down(m.at)
		},
		hud: func(c *City, _ time.Time, out map[string]interface{}) { out["towers"] = FortTowers - len(c.Floor.Down) },
	}
}
