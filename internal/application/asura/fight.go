// Fights on the field. A soldier is fought by one player at a time and keeps the wounds of an unfinished fight. Towers and cities take any
// number of players at once: a whole victory tears down a quarter of a tower or a twentieth of a city, a lost fight its part of that.
package asura

import (
	"context"
	"errors"
	"strconv"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/asura"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/gametime"
)

const (
	StageKey = "asura"

	idBase     = 950_000_000
	perArena   = 1_000_000
	staleAfter = 30 * time.Second
	fightLasts = 15
	maxSerial  = 100_000

	NoteGone = "Mục tiêu này không còn ở đây."
)

var ErrLate = errors.New("the fight no longer counts")

type look struct {
	creatures [3][2]int
	scale     dungeonrun.StatScale
}

var looks = map[domain.Kind]look{
	domain.Soldier: {[3][2]int{domain.Alliance: {1362, 1341}, domain.Demons: {1348, 1466}}, dungeonrun.StatScale{HP: 1, Atk: 4, Def: 6}},
	domain.Tower:   {[3][2]int{domain.Alliance: {596, 596}, domain.Demons: {1131, 1131}}, dungeonrun.StatScale{HP: 3, Atk: 6, Def: 8}},
	domain.City:    {[3][2]int{domain.Alliance: {596, 596}, domain.Demons: {1131, 1131}}, dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8}},
}

var (
	attackPct  = [domain.MaxLevel + 1]int{100, 130, 160}
	defencePct = [domain.MaxLevel + 1]int{100, 150, 250}
)

type fight struct {
	serial int
	life   int64
	start  int64
	since  time.Time
}

func UnitID(index, serial int) int { return idBase + index*perArena + serial }

func serialOf(index, id int) int {
	serial := id - UnitID(index, 0)
	if serial <= 0 || serial >= maxSerial {
		return 0
	}
	return serial
}

func number(contest domain.Contest) int {
	n, _ := strconv.Atoi(gametime.CompactDayKey(contest.Saturday))
	return n
}

func share(u *domain.Unit) int64 {
	switch u.Kind {
	case domain.Tower:
		return domain.TowerHP / domain.TowerShare
	case domain.City:
		return domain.CityHP / domain.CityShare
	}
	return domain.SoldierHP
}

func (s *Service) enemy(u *domain.Unit, level int) ([]appcombat.NPCTemplateData, error) {
	l, back := looks[u.Kind], 0
	if u.Kind == domain.Soldier && u.Slot >= domain.SquadFront {
		back = 1
	}
	out, err := dungeonrun.BuildFormation(s.Data, level, l.scale, []dungeonrun.Fighter{{CreatureID: l.creatures[u.Side][back], Lead: true, HPPct: 100, AtkPct: attackPct[u.Level], DefPct: defencePct[u.Level]}})
	if err != nil {
		return nil, err
	}
	if npc := s.Data.GetNPC(u.NPC); npc != nil && npc.Name != "" {
		out[0].Name = npc.Name
	}
	return out, nil
}

func (s *Service) target(charID int64, id int) (*domain.Match, *domain.Unit, error) {
	seat, seated := s.seats[charID]
	a := s.arenas[seat.Arena]
	if !seated || a == nil || a.match.Winner != 0 || !s.Contest().Fighting(s.Now()) {
		return nil, nil, appitem.Refusal("Trận chiến chưa bắt đầu hoặc đã kết thúc.")
	}
	u := a.match.Unit(serialOf(seat.Arena, id))
	switch {
	case u == nil || u.Dead() || a.match.Ended():
		return nil, nil, appitem.Refusal(NoteGone)
	case u.Side == seat.Side:
		return nil, nil, appitem.Refusal("Không thể tấn công quân mình.")
	case u.Battle:
		return nil, nil, appitem.Refusal("Người khác đang giao chiến với mục tiêu này.")
	}
	return a.match, u, nil
}

type Bout struct {
	Enemies []appcombat.NPCTemplateData
	Boss    *combatdomain.BossContext
	Kind    domain.Kind
}

func (s *Service) Challenge(charID int64, level, id, x, y int) (Bout, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, u, err := s.target(charID, id)
	if err != nil {
		return Bout{}, err
	}
	if !domain.Near(x, y, u.X(), u.Y()) {
		return Bout{}, appitem.Refusal("Mục tiêu quá xa, hãy đến gần hơn.")
	}
	enemies, err := s.enemy(u, level)
	if err != nil {
		return Bout{}, s.fail("enemy not built", charID, err)
	}
	life := int64(enemies[0].Life)
	f := &fight{serial: u.Serial, life: life, start: max(min(life, life*u.HP/share(u)), 1), since: s.Now()}
	s.release(charID)
	s.fights[charID] = f
	m.SetBattle(u, true)
	return Bout{Enemies: enemies, Kind: u.Kind, Boss: &combatdomain.BossContext{BossNID: u.NPC, Source: "stage", StageKey: StageKey, StageFloor: number(s.Contest()), SpawnSlot: u.Serial,
		Rules: &combatdomain.BattleRules{MaxRounds: fightLasts, LeadHP: int(f.start)}}}, nil
}

func (s *Service) release(charID int64) (*fight, *domain.Match, *domain.Unit) {
	f, a := s.fights[charID], s.arenas[s.seats[charID].Arena]
	delete(s.fights, charID)
	if f == nil || a == nil {
		return nil, nil, nil
	}
	u := a.match.Unit(f.serial)
	if u != nil {
		a.match.SetBattle(u, false)
	}
	return f, a.match, u
}

func (s *Service) Release(charID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.release(charID)
}

func (s *Service) ReleaseStale(inBattle func(charID int64) bool) {
	now := s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, f := range s.fights {
		if now.Sub(f.since) >= staleAfter && !inBattle(id) {
			s.release(id)
		}
	}
}

type Outcome struct {
	NPC    int
	Kind   domain.Kind
	Felled bool
	Points int
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (Outcome, error) {
	if len(ev.PlayerIDs) == 0 {
		return Outcome{}, ErrLate
	}
	charID := ev.PlayerIDs[0]
	s.mu.Lock()
	defer s.mu.Unlock()
	f, m, u := s.release(charID)
	if f == nil || u == nil || f.serial != ev.SpawnSlot || ev.StageFloor != number(s.Contest()) || m.Winner != 0 || !s.Contest().Fighting(ev.EndedAt) {
		return Outcome{}, ErrLate
	}
	out := Outcome{NPC: u.NPC, Kind: u.Kind}
	left := int64(ev.LeadHP)
	if ev.Won {
		left = 0
	}
	out.Felled = m.Hurt(u, share(u)*(f.start-left)/f.life)
	if ev.Won && u.Kind == domain.Soldier && !out.Felled {
		out.Felled = m.Hurt(u, u.HP)
	}
	if !out.Felled {
		return out, nil
	}
	switch u.Kind {
	case domain.Soldier:
		out.Points = domain.SoldierPoints
	case domain.Tower:
		out.Points = domain.TowerPoints
	default:
		return out, nil
	}
	scored, err := s.Store.Score(context.WithoutCancel(ctx), s.key, charID, out.Points, 0)
	if err != nil {
		return out, err
	}
	if !scored {
		return out, ErrLate
	}
	return out, nil
}

func (s *Service) DuelWon(ctx context.Context, contest domain.Contest, charID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	seat, seated := s.seats[charID]
	a := s.arenas[seat.Arena]
	if !seated || a == nil || a.match.Winner != 0 || s.key != contest.Key() || !contest.Fighting(s.Now()) {
		return ErrLate
	}
	scored, err := s.Store.Score(context.WithoutCancel(ctx), s.key, charID, 0, 1)
	if err != nil {
		return err
	}
	if !scored {
		return ErrLate
	}
	a.match.Kills[seat.Side]++
	return nil
}

func (s *Service) Alarm(charID int64, x, y int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	seat, seated := s.seats[charID]
	a := s.arenas[seat.Arena]
	if !seated || a == nil || a.match.Winner != 0 {
		return 0
	}
	for _, u := range a.match.Units() {
		if u.Side != seat.Side && !u.Dead() && !u.Battle && u.Alerted(x, y) {
			return UnitID(seat.Arena, u.Serial)
		}
	}
	return 0
}

func (s *Service) SupportAt(index, x, y int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a := s.arenas[index]; a != nil {
		return a.match.SupportAt(x, y)
	}
	return 0
}
