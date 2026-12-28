// Ảo Ma Tháp climbs: opening a visit, beating the guardian of a floor, going up, the floor 252 shortcut and weekly ranking.
//
// The visit lives in the dungeon run. The floors a character has passed live in their own record, which outlives visits.
package tower

import (
	"context"
	"errors"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var (
	ErrNotInTower = errors.New("character is not climbing the tower")
	ErrGone       = errors.New("tower floor has changed")
	ErrNotBeaten  = errors.New("guardian of this floor still stands")
	ErrTop        = errors.New("highest floor reached")
	ErrLocked     = errors.New("milestone floor not passed yet")
)

type Record struct {
	Cleared   int
	Best      int
	WeekKey   string
	WeekBest  int
	ResetWeek string
}

type Rank struct {
	CharacterID int64
	Name        string
	Level       int
	Floor       int
}

type Store interface {
	Get(ctx context.Context, charID int64) (Record, error)
	Win(ctx context.Context, charID int64, floor int, week string) error
	Jump(ctx context.Context, charID int64, floor int) (bool, error)
	Reset(ctx context.Context, charID int64, week string) (bool, error)
	UndoReset(ctx context.Context, charID int64, week string, old Record) error
	WeekRanks(ctx context.Context, week string, limit int) ([]Rank, error)
}

type Service struct {
	runs   *dungeonrun.Service
	store  Store
	data   dungeonrun.CreatureSource
	logger *zap.Logger
}

func NewService(runs *dungeonrun.Service, store Store, data dungeonrun.CreatureSource, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	s := &Service{runs: runs, store: store, data: data, logger: logger}
	runs.SetSpawnSource(DungeonKey, s.Spawns)
	return s
}

func (s *Service) WeekKey() string {
	return gametime.DayKey(gametime.StartOfWeekMonday(s.runs.Now()))
}

func (s *Service) Record(ctx context.Context, charID int64) (Record, error) {
	return s.store.Get(ctx, charID)
}

func (s *Service) BestFloor(ctx context.Context, charID int64) (int, error) {
	rec, err := s.store.Get(ctx, charID)
	return rec.Best, err
}

func (s *Service) Ranks(ctx context.Context) ([]Rank, error) {
	return s.store.WeekRanks(ctx, s.WeekKey(), RankLimit)
}

func (s *Service) Spawns(run *dungeonrun.Run, p *dungeonrun.Progress, mapID int) []dungeonrun.Spawn {
	c := ClimbOf(p)
	if c == nil || c.Beaten || mapID != MapID {
		return nil
	}
	return []dungeonrun.Spawn{{
		ID: dungeonrun.SpawnBase(run.ID) + c.Floor, NPCID: GuardianNPC(c.Floor), MapID: MapID, Slot: c.Floor, X: guardianX, Y: guardianY,
	}}
}

func (s *Service) Start(ctx context.Context, charID int64, channelID, level int, challenge bool, rec Record) (*dungeonrun.Run, error) {
	if rec.Cleared >= MaxFloor {
		return nil, ErrTop
	}
	c := &Climb{Floor: rec.Cleared + 1, Level: level}
	if challenge {
		c.Goal = GoalFor(level)
		if rec.Cleared+c.Goal > MaxFloor {
			return nil, ErrTop
		}
	}
	run, err := s.runs.CreateRun(ctx, Spec(), charID, channelID, 1, []int64{charID})
	if err != nil {
		return nil, err
	}
	ready, err := s.runs.MutateProgress(ctx, run.ID, func(p *dungeonrun.Progress) bool { return c.save(p) == nil })
	if err != nil {
		if _, endErr := s.runs.EndRun(ctx, run.ID); endErr != nil {
			err = errors.Join(err, endErr)
		}
		return nil, err
	}
	return ready, nil
}

func (s *Service) ClimbFor(charID int64) (*dungeonrun.Run, *Climb, bool) {
	run, ok := s.runs.ActiveRunForChar(charID)
	if !ok || run.Dungeon != DungeonKey {
		return nil, nil, false
	}
	c := ClimbOf(&run.Progress)
	return run, c, c != nil
}

func (s *Service) Climbing(charID int64) bool {
	run, ok := s.runs.ActiveRunForChar(charID)
	return ok && run.Dungeon == DungeonKey
}

func (s *Service) mutate(ctx context.Context, runID int64, fn func(c *Climb) error) (*Climb, error) {
	var fail error
	run, err := s.runs.MutateProgress(ctx, runID, func(p *dungeonrun.Progress) bool {
		c := ClimbOf(p)
		if c == nil {
			fail = ErrNotInTower
			return false
		}
		if fail = fn(c); fail == nil {
			fail = c.save(p)
		}
		return fail == nil
	})
	if fail != nil {
		return nil, fail
	}
	if err != nil {
		return nil, err
	}
	return ClimbOf(&run.Progress), nil
}

func (s *Service) Enemies(c *Climb) ([]appcombat.NPCTemplateData, error) {
	scale, fighter := guardian(c.Floor)
	return dungeonrun.BuildFormation(s.data, c.Level, scale, []dungeonrun.Fighter{fighter})
}

func (s *Service) BattleContext(runID int64, c *Climb) *combatdomain.BossContext {
	return &combatdomain.BossContext{
		BossNID: GuardianNPC(c.Floor), Source: "stage", StageKey: StageKey, StageFloor: c.Floor, InstanceRunID: runID, SpawnSlot: c.Floor,
	}
}

func (s *Service) BattleWon(ctx context.Context, runID int64, floor int) (*Climb, error) {
	return s.mutate(ctx, runID, func(c *Climb) error {
		if c.Beaten || c.Floor != floor {
			return ErrGone
		}
		c.win()
		return nil
	})
}

func (s *Service) SaveFloor(ctx context.Context, run *dungeonrun.Run) error {
	c := ClimbOf(&run.Progress)
	if c == nil || !c.Unsaved {
		return nil
	}
	if err := s.store.Win(ctx, run.LeaderID, c.Floor, s.WeekKey()); err != nil {
		return err
	}
	_, err := s.mutate(ctx, run.ID, func(now *Climb) error {
		if now.Floor == c.Floor {
			now.Unsaved = false
		}
		return nil
	})
	return err
}

func (s *Service) Ascend(ctx context.Context, run *dungeonrun.Run) (*Climb, error) {
	if err := s.SaveFloor(ctx, run); err != nil {
		return nil, err
	}
	return s.mutate(ctx, run.ID, func(c *Climb) error {
		switch {
		case !c.Beaten:
			return ErrNotBeaten
		case c.Unsaved:
			return ErrGone
		case c.Floor >= MaxFloor:
			return ErrTop
		}
		c.Floor++
		c.Beaten = false
		return nil
	})
}

func (s *Service) JumpToMilestone(ctx context.Context, run *dungeonrun.Run) (*Climb, error) {
	if err := s.SaveFloor(ctx, run); err != nil {
		return nil, err
	}
	rec, err := s.store.Get(ctx, run.LeaderID)
	if err != nil {
		return nil, err
	}
	c := ClimbOf(&run.Progress)
	if rec.Best < MilestoneFloor || c == nil {
		return nil, ErrLocked
	}
	if c.Floor >= MilestoneFloor {
		return nil, ErrGone
	}
	if _, err := s.store.Jump(ctx, run.LeaderID, MilestoneFloor); err != nil {
		return nil, err
	}
	return s.mutate(ctx, run.ID, func(c *Climb) error {
		if c.Floor >= MilestoneFloor {
			return ErrGone
		}
		c.Floor, c.Beaten = MilestoneFloor, false
		return nil
	})
}

func (s *Service) TakeExp(ctx context.Context, runID int64) (int64, error) {
	var owed int64
	_, err := s.mutate(ctx, runID, func(c *Climb) error {
		if c.Owed <= 0 {
			return ErrGone
		}
		owed, c.Owed = c.Owed, 0
		return nil
	})
	if errors.Is(err, ErrGone) {
		return 0, nil
	}
	return owed, err
}

func (s *Service) ReturnExp(ctx context.Context, runID, amount int64) error {
	_, err := s.mutate(ctx, runID, func(c *Climb) error {
		c.Owed += amount
		return nil
	})
	return err
}

func (s *Service) Reset(ctx context.Context, charID int64) (undo func(context.Context) error, ok bool, err error) {
	old, err := s.store.Get(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	week := s.WeekKey()
	ok, err = s.store.Reset(ctx, charID, week)
	if err != nil || !ok {
		return nil, false, err
	}
	return func(ctx context.Context) error { return s.store.UndoReset(ctx, charID, week, old) }, true, nil
}
