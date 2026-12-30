// The Saturday matches of Đấu Trường Tu La, one for each channel that takes part. The field lives in memory and is saved every ten seconds, so
// a restart in the middle keeps cities, towers and scores; the soldiers on the way are lost and the next squad marches as usual.
package asura

import (
	"cmp"
	"context"
	"errors"
	"math/rand"
	"slices"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/asura"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	saveEvery  = 10 * time.Second
)

type Record struct {
	Arena  int
	State  *domain.Saved
	Winner int
}

type Fighter struct {
	CharacterID int64
	Name        string
	Arena       int
	Side        int
	Score       int
	PVP         int
	Rank        int
	ResultTaken bool
	RankTaken   bool
}

type Store interface {
	Open(ctx context.Context, contest string, arena int, sides map[int64]int) (bool, error)
	Matches(ctx context.Context, contest string) ([]Record, error)
	Fighters(ctx context.Context, contest string) ([]Fighter, error)
	Score(ctx context.Context, contest string, charID int64, points, pvp int) (bool, error)
	Save(ctx context.Context, contest string, arena int, state domain.Saved) error
	Finish(ctx context.Context, contest string, arena, winner int, state domain.Saved) (int, error)
	Claim(ctx context.Context, contest string, charID int64, byRank, taken bool) (bool, error)
}

type GameData interface {
	dungeonrun.CreatureSource
	GetNPC(id int) *models.NpcTemplate
}

type Deps struct {
	Store  Store
	Items  *appitem.Service
	Data   GameData
	Now    func() time.Time
	Toss   func(n int) int
	Logger *zap.Logger
}

type Seat struct {
	Arena int
	Side  int
}

type arena struct {
	match *domain.Match
	ended time.Time
	saved time.Time
}

type Service struct {
	Deps
	mu     sync.Mutex
	key    string
	arenas map[int]*arena
	seats  map[int64]Seat
	fights map[int64]*fight
}

func New(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Toss == nil {
		deps.Toss = rand.Intn
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Service{Deps: deps, arenas: map[int]*arena{}, seats: map[int64]Seat{}, fights: map[int64]*fight{}}
}

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("asura: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return appitem.Refusal(noteFailed)
}

func (s *Service) Contest() domain.Contest { return domain.Latest(s.Now()) }

func (s *Service) Load(ctx context.Context) error {
	key, now := s.Contest().Key(), s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.key == key {
		return nil
	}
	records, err := s.Store.Matches(ctx, key)
	if err != nil {
		return err
	}
	fighters, err := s.Store.Fighters(ctx, key)
	if err != nil {
		return err
	}
	s.key, s.arenas, s.seats, s.fights = key, map[int]*arena{}, map[int64]Seat{}, map[int64]*fight{}
	for _, rec := range records {
		a := &arena{match: rebuild(rec, now), saved: now}
		s.arenas[rec.Arena] = a
	}
	for _, f := range fighters {
		s.seats[f.CharacterID] = Seat{Arena: f.Arena, Side: f.Side}
	}
	return nil
}

func rebuild(rec Record, now time.Time) *domain.Match {
	m := domain.NewMatch(now)
	if rec.State != nil {
		m = domain.Restore(*rec.State, now)
	}
	m.Winner = rec.Winner
	return m
}

type Player struct {
	ID    int64
	Level int
}

func (s *Service) Draw(ctx context.Context, index int, players []Player) (map[int64]int, error) {
	if len(players) < domain.MinPlayers {
		return nil, nil
	}
	players = slices.Clone(players)
	slices.SortStableFunc(players, func(a, b Player) int { return cmp.Compare(b.Level, a.Level) })
	players = players[:min(len(players), domain.Crowd)]
	sides, side := make(map[int64]int, len(players)), 0
	for i, p := range players {
		if i%2 == 0 {
			side = domain.Alliance + s.Toss(2)
		} else {
			side = domain.Foe(side)
		}
		sides[p.ID] = side
	}
	now := s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	opened, err := s.Store.Open(ctx, s.key, index, sides)
	if err != nil {
		return nil, err
	}
	if !opened {
		s.key = ""
		return nil, errors.New("this match was already opened")
	}
	s.arenas[index] = &arena{match: domain.NewMatch(now), saved: now}
	for id, side := range sides {
		s.seats[id] = Seat{Arena: index, Side: side}
	}
	return sides, nil
}

func (s *Service) Seat(charID int64) (Seat, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	seat, ok := s.seats[charID]
	return seat, ok
}

func (s *Service) State(index int) (winner int, ended time.Time, drawn bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.arenas[index]
	if a == nil {
		return 0, time.Time{}, false
	}
	return a.match.Winner, a.ended, true
}

type Report struct {
	Arena   int
	Fresh   []*domain.Unit
	Changed []*domain.Unit
	City    [3]int64
	Winner  int
}

func copies(units []*domain.Unit) []*domain.Unit {
	out := make([]*domain.Unit, 0, len(units))
	for _, u := range units {
		c := *u
		out = append(out, &c)
	}
	return out
}

func (s *Service) Step(ctx context.Context) []Report {
	contest, now := s.Contest(), s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Report
	for index := 0; index < domain.MaxArenas; index++ {
		a := s.arenas[index]
		if a == nil || a.match.Winner != 0 {
			continue
		}
		m := a.match
		m.Step(now)
		r := Report{Arena: index}
		if m.Ended() || contest.Over(now) {
			if winner, err := s.Store.Finish(ctx, s.key, index, m.Judge(s.Toss(2)), m.Save()); err != nil {
				s.Logger.Error("asura: match not settled", zap.String("contest", s.key), zap.Int("arena", index), zap.Error(err))
			} else {
				m.Winner, a.ended, r.Winner = winner, now, winner
				s.Logger.Info("asura match settled", zap.String("contest", s.key), zap.Int("arena", index), zap.Int("winner", winner), zap.Int64s("cities", m.City[1:]))
			}
		} else if now.Sub(a.saved) >= saveEvery {
			a.saved = now
			if err := s.Store.Save(ctx, s.key, index, m.Save()); err != nil {
				s.Logger.Error("asura: match not saved", zap.String("contest", s.key), zap.Int("arena", index), zap.Error(err))
			}
		}
		r.Changed = copies(m.Changes())
		if !m.Ended() && !contest.Over(now) {
			r.Fresh = copies(m.Reinforce(contest.Wave(now), now))
		}
		r.City = m.City
		out = append(out, r)
	}
	return out
}

type View struct {
	Units  []*domain.Unit
	City   [3]int64
	Kills  [3]int
	Level  [3]int
	Winner int
}

func viewOf(m *domain.Match) View {
	v := View{Units: copies(m.Units()), City: m.City, Kills: m.Kills, Winner: m.Winner}
	v.Level[domain.Alliance], v.Level[domain.Demons] = m.Level(domain.Alliance), m.Level(domain.Demons)
	return v
}

func (s *Service) View(index int) (View, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.arenas[index]
	if a == nil {
		return View{}, false
	}
	return viewOf(a.match), true
}
