// What a floor is made of: its objects, what touching, winning, losing and waiting do, and the extra rows of the HUD.
//
// Rules only change the state they are given; sending messages, opening fights and moving players is left to the caller.
package sunken

import (
	"time"

	combatdomain "mcgame-server/internal/domain/combat"
)

const (
	npcAmbush = 2656
	npcStele  = 2666
	npcChest  = 2669
	npcPortal = 2670
	npcBoss   = 2694

	AmbushSlot = -1
)

type Obj struct {
	NPC  int
	Name string
}

type Floor struct {
	Cur   int           `json:"cur,omitempty"`
	Max   int           `json:"max,omitempty"`
	Key   []int         `json:"key,omitempty"`
	Step  int           `json:"step,omitempty"`
	Miss  int           `json:"miss,omitempty"`
	Pick  int           `json:"pick,omitempty"`
	Down  map[int]bool  `json:"down,omitempty"`
	At    map[int]int64 `json:"at,omitempty"`
	Who   map[int]int64 `json:"who,omitempty"`
	Right []int64       `json:"right,omitempty"`
	Clock int64         `json:"clock,omitempty"`
}

type Fight struct {
	NPC    int
	Slot   int
	HPPct  int
	AtkPct int
	DefPct int
	Rounds int
	Rules  combatdomain.BattleRules
}

type Step struct {
	Say   []string
	Note  string
	Fight *Fight
	Ask   bool
}

type move struct {
	Step
	city    *City
	f       *Floor
	now     time.Time
	roll    func(n int) int
	near    func(a, b int) int
	who     int64
	at      int
	present []int64
	members int
	right   bool
	leadHP  int
	done    bool
	drown   bool
}

type floorRule struct {
	goal     int
	layout   []Obj
	begin    func(m *move)
	shows    func(f *Floor, i int) bool
	touch    func(m *move)
	won      func(m *move)
	lost     func(m *move)
	tick     func(m *move)
	answered func(m *move)
	hud      func(c *City, now time.Time, out map[string]interface{})
}

var floorRules = map[int]*floorRule{}

var leaderNPCs = map[int]bool{npcPortal: true, npcBoss: true}

func addFloor(no int, rule *floorRule) {
	floorRules[no] = rule
}

func leaderOnly(npcIDs ...int) {
	for _, id := range npcIDs {
		leaderNPCs[id] = true
	}
}

func LeaderOnly(npcID int) bool {
	return leaderNPCs[npcID]
}

func copies(npcID, n int) []Obj {
	out := make([]Obj, n)
	for i := range out {
		out[i].NPC = npcID
	}
	return out
}

func (r *floorRule) visible(f *Floor, i int) bool {
	if i < 0 || i >= len(r.layout) || f.Down[i] {
		return false
	}
	return r.shows == nil || r.shows(f, i)
}

func (r *floorRule) firstOf(npcID int) int {
	for i, o := range r.layout {
		if o.NPC == npcID {
			return i
		}
	}
	return -1
}

func (f *Floor) down(i int) {
	if f.Down == nil {
		f.Down = make(map[int]bool)
	}
	f.Down[i] = true
}

func (f *Floor) stamp(i int, now time.Time) {
	if f.At == nil {
		f.At = make(map[int]int64)
	}
	f.At[i] = now.UnixMilli()
}

func (f *Floor) expired(now time.Time) bool {
	return f.Clock > 0 && now.UnixMilli() >= f.Clock
}

func (m *move) say(text string) {
	m.Say = append(m.Say, text)
}

func (m *move) fight(npcID int) *Fight {
	m.Fight = &Fight{NPC: npcID, Slot: m.at, HPPct: 100, AtkPct: 100, DefPct: 100}
	return m.Fight
}

func (m *move) ambush(npcID int) *Fight {
	f := m.fight(npcID)
	f.Slot = AmbushSlot
	return f
}

func (m *move) npc() int {
	return floorRules[m.city.FloorNo()].layout[m.at].NPC
}

func (m *move) shuffled(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := m.roll(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func fightSeries(npcID, fights int, setup func(m *move, f *Fight)) *floorRule {
	leaderOnly(npcID)
	return &floorRule{
		goal:   fights,
		layout: copies(npcID, fights),
		shows:  func(f *Floor, i int) bool { return i >= f.Cur },
		touch: func(m *move) {
			m.at = m.f.Cur
			fight := m.fight(npcID)
			if setup != nil {
				setup(m, fight)
			}
		},
		won: func(m *move) {
			if m.at != m.f.Cur {
				return
			}
			m.f.Cur++
			m.done = m.f.Cur >= fights
		},
	}
}

func IsPortal(npcID int) bool {
	return npcID == npcPortal
}
