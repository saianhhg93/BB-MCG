// Persistent per-run state machine for Sào Huyệt Cương Thi stored in dungeonrun.Progress.Ext.
package zombielair

import (
	"encoding/json"
	"math"
	"time"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	PhaseIdle    = "idle"
	PhaseHunt    = "hunt"
	PhaseCleared = "cleared"

	OutcomeRight = "right"
	OutcomeWrong = "wrong"
	OutcomeBoss  = "boss"
)

type Zombie struct {
	Slot     int    `json:"slot"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Name     string `json:"name"`
	Correct  bool   `json:"correct"`
	Defeated bool   `json:"defeated,omitempty"`
}

type ActiveFight struct {
	Wave    int  `json:"wave"`
	Floor   int  `json:"floor"`
	Slot    int  `json:"slot"`
	Level   int  `json:"level"`
	Correct bool `json:"correct,omitempty"`
	IsBoss  bool `json:"isBoss,omitempty"`
	Settled bool `json:"settled,omitempty"`
}

type PendingOutcome struct {
	ID           int    `json:"id"`
	Kind         string `json:"kind"`
	Floor        int    `json:"floor"`
	Found        int    `json:"found,omitempty"`
	FloorCleared bool   `json:"floorCleared,omitempty"`
	Exp          int64  `json:"exp,omitempty"`
	MoneyBind    int64  `json:"moneyBind,omitempty"`
	Coins        int    `json:"coins,omitempty"`
	CoinPenalty  int    `json:"coinPenalty,omitempty"`
	ItemID       int    `json:"itemId,omitempty"`
	ItemQty      int    `json:"itemQty,omitempty"`
}

type Lair struct {
	Level         int              `json:"level"`
	Floor         int              `json:"floor"`
	Phase         string           `json:"phase"`
	FloorEndUnix  int64            `json:"floorEndUnix,omitempty"`
	Warned        map[int]bool     `json:"warned,omitempty"`
	Found         [4]int           `json:"found"`
	TargetName    string           `json:"targetName,omitempty"`
	PrevNameSet   int              `json:"prevNameSet"`
	Wave          int              `json:"wave,omitempty"`
	Zombies       []Zombie         `json:"zombies,omitempty"`
	BossSummoned  bool             `json:"bossSummoned,omitempty"`
	BossDefeated  bool             `json:"bossDefeated,omitempty"`
	ActiveFight   *ActiveFight     `json:"activeFight,omitempty"`
	NextOutcomeID int              `json:"nextOutcomeId,omitempty"`
	Pending       []PendingOutcome `json:"pending,omitempty"`
}

func NewLair(level int) *Lair {
	return &Lair{
		Level:       level,
		Floor:       1,
		Phase:       PhaseIdle,
		PrevNameSet: -1,
	}
}

func LairOf(p *dungeonrun.Progress) *Lair {
	if p == nil || len(p.Ext) == 0 {
		return nil
	}
	var l Lair
	if json.Unmarshal(p.Ext, &l) != nil || l.Floor < 1 || l.Floor > MaxFloor {
		return nil
	}
	if l.Phase == "" {
		l.Phase = PhaseIdle
	}
	return &l
}

func (l *Lair) Save(p *dungeonrun.Progress) error {
	raw, err := json.Marshal(l)
	if err != nil {
		return err
	}
	p.Ext = raw
	return nil
}

func shuffleIndices(n int, roll func(int) int) []int {
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	if roll == nil {
		return idx
	}
	for i := n - 1; i > 0; i-- {
		j := roll(i + 1)
		if j < 0 || j > i {
			j = 0
		}
		idx[i], idx[j] = idx[j], idx[i]
	}
	return idx
}

func (l *Lair) StartFloor(now time.Time, roll func(int) int) bool {
	if l.Floor < 1 || l.Floor > MaxFloor || l.Phase != PhaseIdle {
		return false
	}
	needRight := RequiredCorrectPerFloor - l.Found[l.Floor]
	if needRight <= 0 {
		l.Phase = PhaseCleared
		l.Zombies = nil
		l.FloorEndUnix = 0
		l.Warned = nil
		return true
	}
	setIdx, set := PickNameSet(l.PrevNameSet, roll)
	l.PrevNameSet = setIdx
	l.TargetName = FullZombieName(set.Right)
	total := needRight + WrongPerFloor
	entries := make([]Zombie, 0, total)
	for i := 0; i < needRight; i++ {
		entries = append(entries, Zombie{Name: l.TargetName, Correct: true})
	}
	for i := 0; i < WrongPerFloor; i++ {
		entries = append(entries, Zombie{Name: FullZombieName(set.Wrong[i]), Correct: false})
	}
	slotOrder := shuffleIndices(total, roll)
	posOrder := shuffleIndices(len(ZombiePoints), roll)
	zombies := make([]Zombie, 0, total)
	for i := 0; i < total; i++ {
		entry := entries[slotOrder[i]]
		pt := ZombiePoints[posOrder[i]]
		zombies = append(zombies, Zombie{Slot: i, X: pt.X, Y: pt.Y, Name: entry.Name, Correct: entry.Correct})
	}
	l.Wave++
	l.Zombies = zombies
	l.Phase = PhaseHunt
	l.FloorEndUnix = now.Add(FloorDuration).Unix()
	l.Warned = nil
	return true
}

func (l *Lair) ExpireFloor(now time.Time) bool {
	if l.Phase != PhaseHunt || l.FloorEndUnix <= 0 || now.Unix() < l.FloorEndUnix {
		return false
	}
	l.Phase = PhaseIdle
	l.Zombies = nil
	l.FloorEndUnix = 0
	l.Warned = nil
	return true
}

func (l *Lair) MarkWarned(mark int) bool {
	if l.Phase != PhaseHunt || l.Warned[mark] {
		return false
	}
	if l.Warned == nil {
		l.Warned = make(map[int]bool)
	}
	l.Warned[mark] = true
	return true
}

func (l *Lair) RemainingFloorMinutes(now time.Time) int {
	if l.Phase != PhaseHunt || l.FloorEndUnix <= 0 {
		return 0
	}
	rem := time.Unix(l.FloorEndUnix, 0).Sub(now)
	if rem <= 0 {
		return 0
	}
	return int(math.Ceil(rem.Minutes()))
}

func (l *Lair) AdvanceFloor() bool {
	if l.Phase != PhaseCleared || l.Floor >= MaxFloor {
		return false
	}
	l.Floor++
	l.Phase = PhaseIdle
	l.Zombies = nil
	l.FloorEndUnix = 0
	l.Warned = nil
	l.TargetName = ""
	return true
}

func (l *Lair) SummonBoss() bool {
	if l.Floor != MaxFloor || l.Phase != PhaseCleared || l.BossSummoned || l.BossDefeated {
		return false
	}
	l.BossSummoned = true
	return true
}

func (l *Lair) FindZombie(slot int) (*Zombie, bool) {
	for i := range l.Zombies {
		if l.Zombies[i].Slot == slot && !l.Zombies[i].Defeated {
			return &l.Zombies[i], true
		}
	}
	return nil, false
}

func (l *Lair) BeginFight(slot, level int, isBoss bool) bool {
	if isBoss {
		if l.Floor != MaxFloor || !l.BossSummoned || l.BossDefeated {
			return false
		}
		l.ActiveFight = &ActiveFight{Wave: l.Wave, Floor: l.Floor, Slot: BossSlot, Level: level, IsBoss: true}
		return true
	}
	if l.Phase != PhaseHunt {
		return false
	}
	z, ok := l.FindZombie(slot)
	if !ok {
		return false
	}
	l.ActiveFight = &ActiveFight{Wave: l.Wave, Floor: l.Floor, Slot: slot, Level: level, Correct: z.Correct}
	return true
}

func (l *Lair) CancelFight() bool {
	if l.ActiveFight == nil {
		return false
	}
	l.ActiveFight = nil
	return true
}

func (l *Lair) nextOutcomeID() int {
	l.NextOutcomeID++
	return l.NextOutcomeID
}

func (l *Lair) ApplyBattleResult(floor, bossNID, slot int, won bool) (bool, string) {
	af := l.ActiveFight
	if af == nil || af.Settled || af.Floor != floor || af.Slot != slot {
		return false, ""
	}
	if af.IsBoss != (bossNID == BossSpawnNPC) {
		return false, ""
	}
	if !won {
		l.ActiveFight = nil
		return false, ""
	}
	af.Settled = true
	l.ActiveFight = nil
	if af.IsBoss {
		if l.BossDefeated {
			return false, ""
		}
		l.BossDefeated = true
		r := BossReward(af.Level)
		l.Pending = append(l.Pending, PendingOutcome{
			ID: l.nextOutcomeID(), Kind: OutcomeBoss, Floor: af.Floor,
			Exp: r.Exp, MoneyBind: r.MoneyBind, ItemID: r.ItemID, ItemQty: r.ItemQty,
		})
		return true, OutcomeBoss
	}
	if l.Wave == af.Wave && l.Floor == af.Floor {
		if z, ok := l.FindZombie(af.Slot); ok {
			z.Defeated = true
		}
	}
	if !af.Correct {
		l.Pending = append(l.Pending, PendingOutcome{
			ID: l.nextOutcomeID(), Kind: OutcomeWrong, Floor: af.Floor, CoinPenalty: 1,
		})
		return true, OutcomeWrong
	}
	if l.Found[af.Floor] >= RequiredCorrectPerFloor {
		return false, ""
	}
	l.Found[af.Floor]++
	found := l.Found[af.Floor]
	isFifth := found == RequiredCorrectPerFloor
	r := CorrectZombieReward(af.Floor, af.Level, isFifth)
	cleared := isFifth && l.Floor == af.Floor
	if cleared {
		l.Phase = PhaseCleared
		l.Zombies = nil
		l.FloorEndUnix = 0
		l.Warned = nil
	}
	l.Pending = append(l.Pending, PendingOutcome{
		ID: l.nextOutcomeID(), Kind: OutcomeRight, Floor: af.Floor, Found: found, FloorCleared: cleared,
		Exp: r.Exp, MoneyBind: r.MoneyBind, Coins: r.Coins, ItemID: r.ItemID, ItemQty: r.ItemQty,
	})
	return true, OutcomeRight
}

func (l *Lair) PopPending(outcomeID int) (PendingOutcome, bool) {
	for i := range l.Pending {
		if l.Pending[i].ID == outcomeID {
			out := l.Pending[i]
			l.Pending = append(l.Pending[:i], l.Pending[i+1:]...)
			return out, true
		}
	}
	return PendingOutcome{}, false
}

func (l *Lair) Spawns(runID int64, mapID int) []dungeonrun.Spawn {
	if FloorOfMap(mapID) != l.Floor {
		return nil
	}
	var out []dungeonrun.Spawn
	if l.Phase == PhaseHunt {
		for _, z := range l.Zombies {
			if z.Defeated {
				continue
			}
			out = append(out, dungeonrun.Spawn{
				ID:    ZombieSpawnID(runID, l.Wave, z.Slot),
				NPCID: ZombieSpawnNPC,
				MapID: mapID,
				Slot:  z.Slot,
				X:     z.X,
				Y:     z.Y,
				Name:  z.Name,
			})
		}
	}
	if l.Floor == MaxFloor && l.BossSummoned && !l.BossDefeated && mapID == MapFloor3 {
		out = append(out, dungeonrun.Spawn{
			ID:    BossSpawnID(runID),
			NPCID: BossSpawnNPC,
			MapID: mapID,
			Slot:  BossSlot,
			X:     BossPoint.X,
			Y:     BossPoint.Y,
		})
	}
	return out
}
