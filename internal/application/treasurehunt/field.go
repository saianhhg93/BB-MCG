// What stands on the field right now: guardians of both sides between 19:15 and 19:30, a new batch of treasure at 20:00 and 20:05. A
// guardian is fought by one team at a time and falls once; a treasure is dug once. Both come back only with a new hunt or a restart.
package treasurehunt

import (
	"context"
	"errors"
	"strconv"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/pkg/gametime"
)

const (
	StageKey = "treasure_hunt"

	beastIDBase    = 930000000
	treasureIDBase = 930100000
	GateID         = 930200000
	perBracket     = 100
	perChannel     = 1000
	perWave        = 100
	staleAfter     = 30 * time.Second

	NoteGone = "Mục tiêu này không còn ở đây."
)

var ErrLate = errors.New("the guardian no longer counts")

type Spawn struct {
	ID      int
	NPCID   int
	Bracket int
	X, Y    int
}

type beast struct {
	busy     bool
	down     bool
	since    time.Time
	fighters []int64
}

func number(hunt domain.Hunt) int {
	n, _ := strconv.Atoi(gametime.CompactDayKey(hunt.Saturday))
	return n
}

func (s *Service) turn(hunt domain.Hunt) {
	if s.key != hunt.Key() {
		s.key, s.beasts, s.taken = hunt.Key(), map[int]*beast{}, map[int]bool{}
	}
}

func IsBeast(id int) bool {
	slot := id - beastIDBase
	return slot >= 0 && slot < len(domain.Brackets)*perBracket && slot%perBracket < 2*beastsEach
}

func BeastSide(id int) (bracket, side int) {
	slot := id - beastIDBase
	return slot / perBracket, slot % perBracket / beastsEach
}

func IsTreasure(id int) bool { return id >= treasureIDBase && id < GateID }

func (s *Service) beastAt(id int) *beast {
	if s.beasts[id] == nil {
		s.beasts[id] = &beast{}
	}
	return s.beasts[id]
}

func (s *Service) Beasts(bracket int) []Spawn {
	hunt, now := s.Hunt(), s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(hunt)
	if !hunt.Beasts(now) {
		return nil
	}
	var out []Spawn
	for i := 0; i < 2*beastsEach; i++ {
		id := beastIDBase + bracket*perBracket + i
		if s.beastAt(id).down {
			continue
		}
		at := spots[i+bracket%2*2*beastsEach]
		out = append(out, Spawn{ID: id, NPCID: domain.BeastOf(i / beastsEach), Bracket: bracket, X: at[0], Y: at[1]})
	}
	return out
}

func (s *Service) Treasures(channelID int) []Spawn {
	hunt, now := s.Hunt(), s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(hunt)
	if !hunt.Digging(now) {
		return nil
	}
	var out []Spawn
	for i := 0; i < treasuresEach; i++ {
		if id := treasureIDBase + channelID*perChannel + hunt.Wave(now)*perWave + i; !s.taken[id] {
			out = append(out, Spawn{ID: id, NPCID: domain.TreasureNPC, X: spots[i][0], Y: spots[i][1]})
		}
	}
	return out
}

func (s *Service) Challenge(id int, fighters []int64) (*combatdomain.BossContext, error) {
	hunt, now := s.Hunt(), s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(hunt)
	b := s.beastAt(id)
	if b.down || !hunt.Beasts(now) {
		return nil, appitem.Refusal(NoteGone)
	}
	if b.busy {
		return nil, appitem.Refusal("Nhóm khác đang giao chiến với Thủ Hộ Thú này.")
	}
	b.busy, b.since, b.fighters = true, now, append([]int64(nil), fighters...)
	_, side := BeastSide(id)
	return &combatdomain.BossContext{BossNID: domain.BeastOf(side), Source: "stage", StageKey: StageKey, StageFloor: number(hunt), SpawnSlot: id - beastIDBase}, nil
}

func (s *Service) Release(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b := s.beasts[id]; b != nil {
		b.busy, b.fighters = false, nil
	}
}

func (s *Service) ReleaseStale(inBattle func(charID int64) bool) {
	now := s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.beasts {
		active := now.Sub(b.since) < staleAfter
		for _, id := range b.fighters {
			active = active || inBattle(id)
		}
		if !active {
			b.busy, b.fighters = false, nil
		}
	}
}

func (s *Service) Enemy(level int) ([]appcombat.NPCTemplateData, error) {
	return dungeonrun.BuildFormation(s.Data, level, beastScale, []dungeonrun.Fighter{{CreatureID: beastCreature, Lead: true, HPPct: 100, AtkPct: 100, DefPct: 100}})
}

func (s *Service) BeastBattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (Standing, error) {
	hunt, id := s.Hunt(), beastIDBase+ev.SpawnSlot
	s.Release(id)
	if !ev.Won {
		return Standing{}, nil
	}
	if ev.StageFloor != number(hunt) || !hunt.Beasts(ev.EndedAt) {
		return Standing{}, ErrLate
	}
	s.markBeastDown(hunt, id)
	bracket, side := BeastSide(id)
	st, open, err := s.Score(ctx, hunt, bracket, 1-side, domain.BeastPoints)
	if err == nil && !open {
		err = ErrLate
	}
	return st, err
}

func (s *Service) markBeastDown(hunt domain.Hunt, id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(hunt)
	s.beastAt(id).down = true
}
