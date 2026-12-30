// One match of Đấu Trường Tu La: soldiers march along their lane, stop at the first enemy they reach and trade blows with it; towers and
// cities shoot the nearest soldier of the other side. The three gates of a city share one health. Soldiers that a player fights stand still
// and are left alone by everybody else. The match knows no clock: Step is told the time.
package asura

import (
	"cmp"
	"slices"
	"time"
)

const longestStep = 5 * time.Second

type Unit struct {
	Serial int
	NPC    int
	Kind   Kind
	Side   int
	Lane   int
	Slot   int
	Level  int
	HP     int64
	Walked time.Duration
	Since  time.Time
	Attack bool
	Battle bool
	y      int
	startX int
	marks  bool
}

func (u *Unit) MaxHP() int64 {
	switch u.Kind {
	case Tower:
		return TowerHP
	case City:
		return CityHP
	}
	return SoldierHP
}

func (u *Unit) Dead() bool { return u.HP <= 0 }

func (u *Unit) X() int {
	if u.Kind != Soldier {
		return u.startX
	}
	way := int(u.Walked.Seconds() * Speed * 10)
	if u.Side == Demons {
		return max(u.startX-way, cityX[Alliance])
	}
	return min(u.startX+way, cityX[Demons])
}

func (u *Unit) Y() int { return u.y }

func (u *Unit) reach() int {
	if u.Kind == Soldier {
		return soldierReach
	}
	return buildingReach
}

func (u *Unit) Alerted(x, y int) bool {
	if u.Kind == Soldier {
		return near(x, y, u.X(), u.y, soldierAlert)
	}
	return near(x, y, u.startX, u.y, buildingAlert)
}

type Match struct {
	City   [3]int64
	Kills  [3]int
	Winner int
	wave   int
	at     time.Time
	units  map[int]*Unit
}

func NewMatch(now time.Time) *Match {
	m := &Match{City: [3]int64{0, CityHP, CityHP}, wave: -1, at: now, units: map[int]*Unit{}}
	for _, side := range []int{Alliance, Demons} {
		for lane := 1; lane <= Lanes; lane++ {
			y := laneY[lane-1]
			for slot := range towerX[side] {
				m.put(&Unit{Serial: towerSerial + (side-1)*2*Lanes + (lane-1)*2 + slot, NPC: towerNPC[side][slot], Kind: Tower, Side: side, Lane: lane, Slot: slot, HP: TowerHP, y: y, startX: towerX[side][slot]})
			}
			m.put(&Unit{Serial: citySerial + (side-1)*Lanes + lane - 1, NPC: cityNPC[side], Kind: City, Side: side, Lane: lane, HP: CityHP, y: y, startX: cityX[side]})
		}
	}
	return m
}

func (m *Match) put(u *Unit) { m.units[u.Serial] = u }

func (m *Match) Unit(serial int) *Unit { return m.units[serial] }

func (m *Match) Units() []*Unit {
	out := make([]*Unit, 0, len(m.units))
	for _, u := range m.units {
		out = append(out, u)
	}
	slices.SortFunc(out, func(a, b *Unit) int { return cmp.Compare(a.Serial, b.Serial) })
	return out
}

func (m *Match) Level(side int) int {
	fallen := 0
	for _, u := range m.units {
		if u.Kind == Tower && u.Side != side && u.Dead() {
			fallen++
		}
	}
	return min(fallen/towersPerLevel, MaxLevel)
}

func (m *Match) Reinforce(wave int, now time.Time) []*Unit {
	if wave <= m.wave || m.Winner != 0 {
		return nil
	}
	m.wave = wave
	var out []*Unit
	for _, side := range []int{Alliance, Demons} {
		level := m.Level(side)
		for lane := 1; lane <= Lanes; lane++ {
			for slot := 0; slot < SquadSize; slot++ {
				npc := squads[side][level][0]
				if slot >= SquadFront {
					npc = squads[side][level][1]
				}
				u := &Unit{Serial: soldierSerial + wave*perWave + (side-1)*Lanes*SquadSize + (lane-1)*SquadSize + slot, NPC: npc, Side: side, Lane: lane,
					Slot: slot, Level: level, HP: SoldierHP, Since: now, y: laneY[lane-1] + squadY[slot], startX: squadX[side][slot]}
				m.put(u)
				out = append(out, u)
			}
		}
	}
	return out
}

func (m *Match) foeOf(u *Unit) *Unit {
	var best *Unit
	gap := u.reach() + 1
	for _, other := range m.Units() {
		if other.Side == u.Side || other.Lane != u.Lane || other.Dead() || other.Battle || u.Kind != Soldier && other.Kind != Soldier {
			continue
		}
		if d := max(other.X()-u.X(), u.X()-other.X()); d < gap {
			best, gap = other, d
		}
	}
	return best
}

func (m *Match) Step(now time.Time) {
	passed := min(now.Sub(m.at), longestStep)
	m.at = now
	if passed <= 0 || m.Winner != 0 {
		return
	}
	type blow struct {
		on     *Unit
		damage int64
	}
	var blows []blow
	for _, u := range m.Units() {
		if u.Dead() || u.Kind == Soldier && u.Battle {
			continue
		}
		foe := m.foeOf(u)
		if u.Kind == Soldier {
			if u.Attack != (foe != nil) {
				u.Attack, u.marks = foe != nil, true
			}
			if foe == nil {
				u.Walked += passed
			}
			u.Since = now
		}
		if foe != nil {
			blows = append(blows, blow{foe, damage(u, foe, passed)})
		}
	}
	for _, b := range blows {
		m.Hurt(b.on, b.damage)
	}
}

func damage(from, to *Unit, passed time.Duration) int64 {
	hit := buildingHit
	if from.Kind == Soldier {
		hit = soldierHit * float64(levelAttack[from.Level]) / 100
	}
	switch to.Kind {
	case Soldier:
		hit = hit * 100 / float64(levelDefence[to.Level])
	case City:
		hit *= cityScale
	}
	return int64(hit * passed.Seconds())
}

func (m *Match) Hurt(u *Unit, damage int64) (fell bool) {
	if damage <= 0 || u.Dead() || m.Winner != 0 {
		return false
	}
	u.HP, u.marks = max(u.HP-damage, 0), true
	if u.Kind == City {
		m.City[u.Side] = u.HP
		for _, gate := range m.units {
			if gate.Kind == City && gate.Side == u.Side {
				gate.HP, gate.marks = u.HP, true
			}
		}
	}
	return u.Dead()
}

func (m *Match) SetBattle(u *Unit, on bool) {
	if u.Kind == Soldier && u.Battle != on {
		u.Battle, u.marks = on, true
	}
}

func (m *Match) Changes() []*Unit {
	var out []*Unit
	for _, u := range m.Units() {
		if !u.marks {
			continue
		}
		u.marks = false
		out = append(out, u)
		if u.Dead() && u.Kind == Soldier {
			delete(m.units, u.Serial)
		}
	}
	return out
}

func (m *Match) SupportAt(x, y int) int {
	for _, u := range m.Units() {
		if u.Kind == Tower && !u.Dead() && near(x, y, u.startX, u.y, buildingReach) {
			return u.Side
		}
	}
	return 0
}

func (m *Match) Ended() bool { return m.City[Alliance] <= 0 || m.City[Demons] <= 0 }

func (m *Match) Judge(toss int) int {
	switch {
	case m.City[Alliance] > m.City[Demons]:
		return Alliance
	case m.City[Alliance] < m.City[Demons]:
		return Demons
	}
	return Alliance + toss
}

type Saved struct {
	City   [3]int64      `json:"city"`
	Kills  [3]int        `json:"kills"`
	Towers map[int]int64 `json:"towers"`
}

func (m *Match) Save() Saved {
	s := Saved{City: m.City, Kills: m.Kills, Towers: map[int]int64{}}
	for _, u := range m.units {
		if u.Kind == Tower {
			s.Towers[u.Serial] = u.HP
		}
	}
	return s
}

func Restore(s Saved, now time.Time) *Match {
	m := NewMatch(now)
	m.City, m.Kills = s.City, s.Kills
	for _, u := range m.units {
		if u.Kind == City {
			u.HP = m.City[u.Side]
		} else if hp, known := s.Towers[u.Serial]; known {
			u.HP = hp
		}
	}
	return m
}
