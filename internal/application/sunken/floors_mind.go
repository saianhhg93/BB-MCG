// Floors about answers and memory: tidal maze (3), jellyfish order (16), ghost ship wheels (17), merfolk council (18), sea god's memory (19).
package sunken

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

var jellyIDs = []int{2352, 2353, 2354}

var jellyNames = map[int]string{2352: "Sứa Đỏ", 2353: "Sứa Lam", 2354: "Sứa Lục"}

func init() {
	addFloor(3, mazeFloor())
	addFloor(16, jellyFloor())
	addFloor(17, wheelFloor())
	addFloor(18, councilFloor())
	addFloor(19, memoryFloor())
}

func numbered(npcID, n int, name string) []Obj {
	out := copies(npcID, n)
	for i := range out {
		out[i].Name = name + " " + strconv.Itoa(i+1)
	}
	return out
}

func mazeFloor() *floorRule {
	const ghost = MazeDoors
	clue := func(m *move) string {
		return fmt.Sprintf("Hồn Ma Thủy Thủ thì thầm: hãy đi Cửa Đá %d.", m.f.Key[0]+1)
	}
	enter := func(m *move) { m.f.Key, m.f.Step = []int{m.roll(MazeDoors)}, 0 }
	return &floorRule{
		goal:   MazeRooms,
		layout: append(numbered(2655, MazeDoors, "Cửa Đá"), Obj{NPC: 2654}),
		begin:  enter,
		touch: func(m *move) {
			switch {
			case m.at == ghost && m.f.Step > 0:
				m.Note = clue(m)
			case m.at == ghost:
				m.Ask = true
			case m.at != m.f.Key[0]:
				m.say("Sai cửa! Toán Phục Kích đã chờ sẵn.")
				m.ambush(npcAmbush)
			default:
				m.f.Cur++
				m.done = m.f.Cur >= MazeRooms
				m.say(fmt.Sprintf("Đúng cửa! Đã qua %d/%d phòng.", m.f.Cur, MazeRooms))
				enter(m)
			}
		},
		answered: func(m *move) {
			if !m.right {
				m.Note = "Sai rồi. Hồn Ma Thủy Thủ lắc đầu, hãy hỏi lại."
				return
			}
			m.f.Step = 1
			m.say(clue(m))
		},
	}
}

func jellyFloor() *floorRule {
	const stele = JellyFights
	order := func(f *Floor) []int { return f.Key[f.Cur*len(jellyIDs) : (f.Cur+1)*len(jellyIDs)] }
	rule := fightSeries(2682, JellyFights, func(m *move, f *Fight) { f.Rules.KillOrder = slices.Clone(order(m.f)) })
	start := rule.touch
	rule.layout = append(rule.layout, Obj{NPC: npcStele})
	rule.begin = func(m *move) {
		for range JellyFights {
			for _, i := range m.shuffled(len(jellyIDs)) {
				m.f.Key = append(m.f.Key, jellyIDs[i])
			}
		}
	}
	rule.touch = func(m *move) {
		if m.at != stele {
			start(m)
			return
		}
		var names []string
		for _, id := range order(m.f) {
			names = append(names, jellyNames[id])
		}
		m.Note = fmt.Sprintf("Bia đá, trận %d: hạ %s.", m.f.Cur+1, strings.Join(names, " → "))
	}
	return rule
}

func turnWheel(on []int, at int) {
	for _, d := range []int{0, 1, WheelCount - 1} {
		on[(at+d)%WheelCount] ^= 1
	}
}

func litWheels(on []int) int {
	lit := 0
	for _, v := range on {
		lit += v
	}
	return lit
}

func wheelFloor() *floorRule {
	return &floorRule{
		goal:   WheelCount,
		layout: numbered(2683, WheelCount, "Bánh Lái"),
		begin: func(m *move) {
			m.f.Key = slices.Repeat([]int{1}, WheelCount)
			for i := range WheelCount {
				if m.roll(2) == 1 {
					turnWheel(m.f.Key, i)
				}
			}
			if litWheels(m.f.Key) == WheelCount {
				turnWheel(m.f.Key, m.roll(WheelCount))
			}
			m.f.Cur = litWheels(m.f.Key)
		},
		touch: func(m *move) {
			turnWheel(m.f.Key, m.at)
			m.f.Step++
			m.f.Cur = litWheels(m.f.Key)
			m.done = m.f.Cur == WheelCount
			if !m.done && m.f.Step%WheelAmbush == 0 {
				m.say("Tiếng bánh lái đánh thức Toán Phục Kích!")
				m.ambush(npcAmbush)
			}
		},
		hud: func(c *City, _ time.Time, out map[string]interface{}) {
			wheels := make([]bool, WheelCount)
			for i, v := range c.Floor.Key {
				wheels[i] = v == 1
			}
			out["wheels"] = wheels
		},
	}
}

func councilFloor() *floorRule {
	settle := func(m *move) {
		if len(m.present) == 0 {
			return
		}
		m.f.Max, m.f.Cur = len(m.present), 0
		for _, id := range m.present {
			if slices.Contains(m.f.Right, id) {
				m.f.Cur++
			}
		}
		m.done = m.f.Cur == m.f.Max
	}
	return &floorRule{
		goal:   TeamMin,
		layout: []Obj{{NPC: 2684}},
		begin:  func(m *move) { m.f.Max = max(m.members, 1) },
		touch: func(m *move) {
			settle(m)
			if slices.Contains(m.f.Right, m.who) {
				m.Note = "Bạn đã trả lời đúng, hãy chờ đồng đội."
				return
			}
			m.Ask = true
		},
		answered: func(m *move) {
			if !m.right {
				m.say("Trả lời sai! Vệ binh nhân ngư xông ra.")
				m.ambush(npcAmbush)
				return
			}
			if !slices.Contains(m.f.Right, m.who) {
				m.f.Right = append(m.f.Right, m.who)
			}
			settle(m)
			m.say(fmt.Sprintf("Đã có %d/%d người trả lời đúng.", m.f.Cur, m.f.Max))
		},
		tick: settle,
	}
}

func memoryFloor() *floorRule {
	const stele = ShellCount
	compose := func(m *move) {
		m.f.Key, m.f.Step = nil, 0
		for range ShellFirst + m.f.Cur {
			m.f.Key = append(m.f.Key, m.roll(ShellCount))
		}
	}
	return &floorRule{
		goal:   ShellRounds,
		layout: append(numbered(2685, ShellCount, "Vỏ Ốc"), Obj{NPC: npcStele}),
		begin:  compose,
		touch: func(m *move) {
			switch {
			case m.at == stele:
				var shells []string
				for _, shell := range m.f.Key {
					shells = append(shells, strconv.Itoa(shell+1))
				}
				m.Note = "Dãy vỏ ốc cần chạm: " + strings.Join(shells, " – ")
			case m.f.Key[m.f.Step] != m.at:
				m.f.Step = 0
				m.say("Chạm sai dãy! Người Giữ Đền xuất hiện.")
				m.ambush(2667)
			case m.f.Step+1 < len(m.f.Key):
				m.f.Step++
				m.say(fmt.Sprintf("Đúng vỏ ốc thứ %d/%d.", m.f.Step, len(m.f.Key)))
			default:
				m.f.Cur++
				m.done = m.f.Cur >= ShellRounds
				m.say(fmt.Sprintf("Đã nhớ đúng %d/%d dãy.", m.f.Cur, ShellRounds))
				compose(m)
			}
		},
	}
}
