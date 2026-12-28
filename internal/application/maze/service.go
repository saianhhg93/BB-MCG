// Mê Trận walks on top of dungeon runs: opening a walk, settling cells, battles, EXP owed and the end of the walk.
package maze

import (
	"context"
	"errors"
	"math/rand"
	"slices"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

var (
	ErrNotInMaze = errors.New("character is not in the maze")
	ErrGone      = errors.New("maze cell has changed")
	ErrNoneLeft  = errors.New("nothing left to use")
)

type GameData interface {
	dungeonrun.CreatureSource
	ListMazes() []*models.MazeTemplate
}

type Service struct {
	runs     *dungeonrun.Service
	features domainfeature.Repository
	data     GameData
	logger   *zap.Logger
	roll     dice
}

func NewService(runs *dungeonrun.Service, features domainfeature.Repository, data GameData, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	s := &Service{runs: runs, features: features, data: data, logger: logger, roll: rand.Intn}
	runs.SetSpawnSource(DungeonKey, s.Spawns)
	return s
}

func (s *Service) SetRandom(fn func(n int) int) { s.roll = fn }

func (s *Service) Roll(n int) int { return s.roll(n) }

func (s *Service) Spawns(run *dungeonrun.Run, _ *dungeonrun.Progress, mapID int) []dungeonrun.Spawn {
	if mapID != MapID {
		return nil
	}
	return []dungeonrun.Spawn{{ID: GuideID(run.ID), NPCID: GuideNPC, MapID: MapID, X: guideX, Y: guideY, Name: GuideName}}
}

func GuideID(runID int64) int { return dungeonrun.SpawnBase(runID) + 1 }

func (s *Service) weights() map[int]int {
	out := map[int]int{}
	if s.data != nil {
		for _, row := range s.data.ListMazes() {
			if row != nil && row.ID >= CellHop && row.ID <= CellBoss && row.Rate > 0 {
				out[int(row.ID)] = int(row.Rate)
			}
		}
	}
	if len(out) == 0 {
		return defaultWeights
	}
	return out
}

func (s *Service) Start(ctx context.Context, charID int64, channelID, level, colour int) (*dungeonrun.Run, error) {
	run, err := s.runs.CreateRun(ctx, Spec(), charID, channelID, 1, []int64{charID})
	if err != nil {
		return nil, err
	}
	w := newWalk(level, colour)
	w.next(s.roll, s.weights())
	ready, err := s.runs.MutateProgress(ctx, run.ID, func(p *dungeonrun.Progress) bool { return w.save(p) == nil })
	if err != nil {
		if _, endErr := s.runs.EndRun(ctx, run.ID); endErr != nil {
			err = errors.Join(err, endErr)
		}
		return nil, err
	}
	return ready, nil
}

func (s *Service) WalkFor(charID int64) (*dungeonrun.Run, *Walk, bool) {
	run, ok := s.runs.ActiveRunForChar(charID)
	if !ok || run.Dungeon != DungeonKey {
		return nil, nil, false
	}
	w := WalkOf(&run.Progress)
	return run, w, w != nil
}

func (s *Service) mutate(ctx context.Context, runID int64, fn func(w *Walk) error) (*Walk, error) {
	var fail error
	run, err := s.runs.MutateProgress(ctx, runID, func(p *dungeonrun.Progress) bool {
		w := WalkOf(p)
		if w == nil {
			fail = ErrNotInMaze
			return false
		}
		if fail = fn(w); fail == nil {
			fail = w.save(p)
		}
		return fail == nil
	})
	if fail != nil {
		return nil, fail
	}
	if err != nil {
		return nil, err
	}
	return WalkOf(&run.Progress), nil
}

type Outcome struct {
	News      string
	VitalsPct int
}

func (s *Service) Confirm(ctx context.Context, runID int64, seen *Walk) (*Walk, Outcome, error) {
	var out Outcome
	w, err := s.mutate(ctx, runID, func(w *Walk) error {
		if w.End != "" || w.Phase != PhaseAsk || w.IsFight() || !w.same(seen) {
			return ErrGone
		}
		var settled bool
		if out.News, out.VitalsPct, settled = w.confirm(s.roll); settled {
			w.next(s.roll, s.weights())
		}
		return nil
	})
	return w, out, err
}

func (w *Walk) same(seen *Walk) bool {
	return seen != nil && w.Step == seen.Step && w.Cell == seen.Cell && w.Phase == seen.Phase
}

func (s *Service) Skip(ctx context.Context, runID int64) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		switch {
		case w.End != "" || w.Phase != PhaseAsk || w.Cell == 0:
			return ErrGone
		case w.Skips <= 0:
			return ErrNoneLeft
		}
		w.Skips--
		w.next(s.roll, s.weights())
		return nil
	})
}

func (s *Service) Finish(ctx context.Context, runID int64, phase string) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.End != "" || w.Phase != phase {
			return ErrGone
		}
		w.next(s.roll, s.weights())
		return nil
	})
}

func (s *Service) BeginFight(ctx context.Context, runID int64, before Vitals) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.End != "" || !w.IsFight() || (w.Phase != PhaseAsk && w.Phase != PhaseFight) {
			return ErrGone
		}
		w.Phase, w.Before = PhaseFight, before
		return nil
	})
}

func (s *Service) CancelFight(ctx context.Context, runID int64) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.Phase != PhaseFight {
			return ErrGone
		}
		w.Phase = PhaseAsk
		return nil
	})
}

func (s *Service) Enemies(w *Walk) ([]appcombat.NPCTemplateData, error) {
	f, ok := cellFights[w.Cell]
	if !ok {
		return nil, ErrGone
	}
	return dungeonrun.BuildFormation(s.data, w.Level, f.Scale, []dungeonrun.Fighter{{CreatureID: f.Creature, Lead: true, HPPct: fullPct, AtkPct: fullPct, DefPct: fullPct}})
}

func (s *Service) BattleContext(runID int64, w *Walk) *combatdomain.BossContext {
	out := &combatdomain.BossContext{BossNID: GuideNPC, Source: "stage", StageKey: StageKey, StageFloor: w.Cell, InstanceRunID: runID, SpawnSlot: w.Step}
	if w.Lucky {
		out.Rules = &combatdomain.BattleRules{PlayerBoostPct: LuckPct}
	}
	return out
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (before Vitals, err error) {
	_, err = s.mutate(ctx, ev.InstanceRunID, func(w *Walk) error {
		if w.Phase != PhaseFight || w.Cell != ev.StageFloor || w.Step != ev.SpawnSlot {
			return ErrGone
		}
		before = w.Before
		if ev.Won {
			w.Owed += basicExp(w.Level) * cellFights[w.Cell].ExpPct / fullPct
		}
		w.next(s.roll, s.weights())
		return nil
	})
	return before, err
}

func (s *Service) Answer(ctx context.Context, runID int64, asked int, right bool) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.Phase != PhaseQuiz || w.Asked != asked {
			return ErrGone
		}
		w.Asked++
		if right {
			w.Right++
			w.Owed += basicExp(w.Level) * QuizExpPct / fullPct
		}
		if w.Asked >= QuizTotal {
			w.next(s.roll, s.weights())
		}
		return nil
	})
}

func (s *Service) Buy(ctx context.Context, runID int64, index int) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.Phase != PhaseShop || slices.Contains(w.Bought, index) {
			return ErrGone
		}
		w.Bought = append(w.Bought, index)
		return nil
	})
}

func (s *Service) Drop(ctx context.Context, runID int64, seat int) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.Phase != PhaseLottery || !w.CanDrop(seat) {
			return ErrGone
		}
		w.Dropped = append(w.Dropped, seat)
		return nil
	})
}

func (s *Service) AddCharges(ctx context.Context, runID int64, skips, recovers int) (*Walk, error) {
	return s.mutate(ctx, runID, func(w *Walk) error {
		if w.Skips+skips < 0 || w.Recovers+recovers < 0 {
			return ErrNoneLeft
		}
		w.Skips += skips
		w.Recovers += recovers
		return nil
	})
}

func (s *Service) TakeExp(ctx context.Context, runID int64) (int64, error) {
	var owed int64
	_, err := s.mutate(ctx, runID, func(w *Walk) error {
		if w.Owed <= 0 {
			return ErrGone
		}
		owed, w.Owed = w.Owed, 0
		return nil
	})
	if errors.Is(err, ErrGone) {
		return 0, nil
	}
	return owed, err
}

func (s *Service) ReturnExp(ctx context.Context, runID, amount int64) error {
	_, err := s.mutate(ctx, runID, func(w *Walk) error {
		w.Owed += amount
		return nil
	})
	return err
}
