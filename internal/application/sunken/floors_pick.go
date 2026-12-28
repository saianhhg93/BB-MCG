// Floors about finding and unlocking: coral chests (1), sailors (5), jewel stands (7), kelp (8), latches (11), seahorse (12), pearls (13).
package sunken

import (
	"fmt"
	"slices"
	"strings"
)

var jewelNames = []string{"Ngọc Lam", "Ngọc Lục", "Ngọc Trắng", "Ngọc Tím", "Ngọc Đỏ"}

func init() {
	addFloor(1, coralFloor())
	addFloor(5, fightSeries(2659, WreckSailors, func(_ *move, f *Fight) { f.Rules.CaptiveID = creatureCaptive }))
	addFloor(7, templeFloor())
	addFloor(8, kelpFloor())
	addFloor(11, latchFloor())
	addFloor(12, seahorseFloor())
	addFloor(13, pearlFloor())
}

func coralFloor() *floorRule {
	const gate = CoralChests
	return &floorRule{
		goal:   CoralKeys,
		layout: append(copies(2651, CoralChests), Obj{NPC: 2652}),
		begin:  func(m *move) { m.f.Key = m.shuffled(CoralChests)[:CoralKeys] },
		touch: func(m *move) {
			switch {
			case m.at == gate && m.f.Cur < CoralKeys:
				m.Note = fmt.Sprintf("Cổng Đá cần %d Mảnh Chìa Khóa, đội mới có %d.", CoralKeys, m.f.Cur)
			case m.at == gate:
				m.done = true
			case slices.Contains(m.f.Key, m.at):
				m.f.down(m.at)
				m.f.Cur++
				m.say(fmt.Sprintf("Tìm được Mảnh Chìa Khóa: %d/%d.", m.f.Cur, CoralKeys))
			default:
				m.f.down(m.at)
				m.say("Rương rỗng! Tinh Anh Rạn San Hô xông ra.")
				m.ambush(2671)
			}
		},
	}
}

func templeFloor() *floorRule {
	const stele = 5
	layout := []Obj{{NPC: 2661}, {NPC: 2662}, {NPC: 2663}, {NPC: 2664}, {NPC: 2665}, {NPC: npcStele}}
	return &floorRule{
		goal:   stele,
		layout: layout,
		begin:  func(m *move) { m.f.Key = m.shuffled(stele) },
		touch: func(m *move) {
			switch {
			case m.at == stele:
				m.Note = jewelRiddle(m.f.Key)
			case slices.Index(m.f.Key, m.at) < m.f.Cur:
				m.Note = "Bệ ngọc này đã sáng."
			case m.f.Key[m.f.Cur] != m.at:
				m.f.Cur = 0
				m.say("Sai thứ tự, các bệ ngọc tắt hết!")
			default:
				m.f.Cur++
				m.say(fmt.Sprintf("Bệ %s sáng lên: %d/%d.", jewelNames[m.at], m.f.Cur, stele))
				m.done = m.f.Cur == stele
			}
		},
	}
}

func jewelRiddle(order []int) string {
	clues := make([]string, 0, len(order)-1)
	for i := 1; i < len(order); i++ {
		clues = append(clues, fmt.Sprintf("%s sáng ngay sau %s", jewelNames[order[i]], jewelNames[order[i-1]]))
	}
	slices.Sort(clues)
	return "Bia đá ghi: " + strings.Join(clues, "; ") + "."
}

func kelpFloor() *floorRule {
	return &floorRule{
		goal:   1,
		layout: copies(2672, KelpBushes),
		begin:  func(m *move) { m.f.Key = []int{m.roll(KelpBushes)} },
		touch: func(m *move) {
			pearl := m.f.Key[0]
			m.f.down(m.at)
			if m.at == pearl {
				m.f.Cur, m.done = 1, true
				m.say("Đã tìm thấy Ngọc Trai Đen!")
				return
			}
			nearer := 0
			for i := range KelpBushes {
				if i != pearl && i != m.at && m.near(i, pearl) < m.near(m.at, pearl) {
					nearer++
				}
			}
			switch {
			case nearer < KelpBushes/3:
				m.say("Bụi tảo trống. Ngọc ở rất gần đây.")
			case nearer < 2*KelpBushes/3:
				m.say("Bụi tảo trống. Ngọc ở không xa lắm.")
			default:
				m.say("Bụi tảo trống. Ngọc còn ở xa.")
			}
			m.f.Miss++
			if m.f.Miss > KelpMisses {
				m.f.Miss = 0
				m.ambush(npcAmbush)
			}
		},
	}
}

func latchFloor() *floorRule {
	settle := func(m *move) {
		m.f.Clock = 0
		for i, since := range m.f.At {
			if m.now.UnixMilli() >= since+LatchWindow.Milliseconds() {
				delete(m.f.At, i)
				delete(m.f.Who, i)
			} else if end := since + LatchWindow.Milliseconds(); m.f.Clock == 0 || end < m.f.Clock {
				m.f.Clock = end
			}
		}
		m.f.Max = max(min(LatchCount, m.members), 1)
		m.f.Cur = len(m.f.Who)
	}
	return &floorRule{
		goal:   LatchCount,
		layout: copies(2676, LatchCount),
		begin:  func(m *move) { m.f.Max = max(min(LatchCount, m.members), 1) },
		touch: func(m *move) {
			for i, who := range m.f.Who {
				if who == m.who {
					delete(m.f.Who, i)
					delete(m.f.At, i)
				}
			}
			settle(m)
			if m.f.Who == nil {
				m.f.Who = make(map[int]int64)
			}
			m.f.Who[m.at] = m.who
			m.f.stamp(m.at, m.now)
			settle(m)
			m.done = m.f.Cur >= m.f.Max
			if !m.done {
				m.say(fmt.Sprintf("Đang giữ %d/%d then cửa.", m.f.Cur, m.f.Max))
			}
		},
		tick: settle,
	}
}

func dropIfLate(m *move, lost string) {
	if m.f.expired(m.now) {
		m.f.Clock, m.f.Cur, m.f.Down = 0, 0, nil
		m.say(lost)
	}
}

func seahorseFloor() *floorRule {
	settle := func(m *move) {
		dropIfLate(m, "Hết giờ, Cá Ngựa Vàng trốn mất! Phải bắt lại từ đầu.")
	}
	return &floorRule{
		goal:   SeahorseTouch,
		layout: copies(2677, SeahorseSpots),
		begin:  func(m *move) { m.f.Pick = m.roll(SeahorseSpots) },
		shows:  func(f *Floor, i int) bool { return i == f.Pick },
		touch: func(m *move) {
			settle(m)
			if m.f.Clock == 0 {
				m.f.Clock = m.now.Add(SeahorseTime).UnixMilli()
			}
			m.f.Cur++
			m.done = m.f.Cur >= SeahorseTouch
			if !m.done {
				m.f.Pick = (m.f.Pick + 1 + m.roll(SeahorseSpots-1)) % SeahorseSpots
				m.say(fmt.Sprintf("Chạm được Cá Ngựa Vàng %d/%d, nó vọt đi chỗ khác!", m.f.Cur, SeahorseTouch))
			}
		},
		tick: settle,
	}
}

func pearlFloor() *floorRule {
	settle := func(m *move) { dropIfLate(m, "Hết giờ, số ngọc đã nhặt trôi mất!") }
	return &floorRule{
		goal:   PearlNeed,
		layout: copies(2678, PearlSpots),
		touch: func(m *move) {
			settle(m)
			if m.f.Clock == 0 {
				m.f.Clock = m.now.Add(PearlTime).UnixMilli()
			}
			m.f.down(m.at)
			m.f.Cur++
			m.done = m.f.Cur >= PearlNeed
			if !m.done && m.roll(100) < PearlEelPct {
				m.say("Lươn Điện lao ra từ ổ ngọc!")
				m.ambush(2679)
			}
		},
		tick: settle,
	}
}
