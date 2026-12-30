// Inside-lair progression, battle lifecycle, and pending outcome persistence for Sào Huyệt Cương Thi.
package zombielair

import (
	"context"
	"errors"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
)

const fullPct = 100

var errNoChange = errors.New("no change")

func (s *Service) RunOf(charID int64) (*dungeonrun.Run, *Lair, bool) {
	if s.runs == nil {
		return nil, nil, false
	}
	run, ok := s.runs.ActiveRunForChar(charID)
	if !ok || run.Dungeon != DungeonKey {
		return nil, nil, false
	}
	l := LairOf(&run.Progress)
	return run, l, l != nil
}

func (s *Service) mutate(ctx context.Context, runID int64, fn func(l *Lair) error) (*Lair, error) {
	var fail error
	run, err := s.runs.MutateProgress(ctx, runID, func(p *dungeonrun.Progress) bool {
		l := LairOf(p)
		if l == nil {
			fail = ErrNotInLair
			return false
		}
		if fail = fn(l); fail == nil {
			fail = l.Save(p)
		}
		return fail == nil
	})
	if errors.Is(fail, errNoChange) {
		if err != nil {
			return nil, err
		}
		if run == nil {
			return nil, dungeonrun.ErrRunNotFound
		}
		return LairOf(&run.Progress), nil
	}
	if fail != nil {
		return nil, fail
	}
	if err != nil {
		return nil, err
	}
	return LairOf(&run.Progress), nil
}

func (s *Service) StartFloor(ctx context.Context, runID int64) (*Lair, error) {
	return s.mutate(ctx, runID, func(l *Lair) error {
		if !l.StartFloor(s.Now(), s.roll) {
			return ErrBadPhase
		}
		return nil
	})
}

func (s *Service) ExpireFloor(ctx context.Context, runID int64) (*Lair, bool, error) {
	changed := false
	l, err := s.mutate(ctx, runID, func(l *Lair) error {
		if !l.ExpireFloor(s.Now()) {
			return errNoChange
		}
		changed = true
		return nil
	})
	return l, changed, err
}

func (s *Service) WarnFloor(ctx context.Context, runID int64, mark int) (*Lair, bool, error) {
	changed := false
	l, err := s.mutate(ctx, runID, func(l *Lair) error {
		if !l.MarkWarned(mark) {
			return errNoChange
		}
		changed = true
		return nil
	})
	return l, changed, err
}

func (s *Service) NextFloor(ctx context.Context, runID int64) (*Lair, error) {
	return s.mutate(ctx, runID, func(l *Lair) error {
		if !l.AdvanceFloor() {
			return ErrBadPhase
		}
		return nil
	})
}

func (s *Service) SummonBoss(ctx context.Context, runID int64) (*Lair, error) {
	return s.mutate(ctx, runID, func(l *Lair) error {
		if !l.SummonBoss() {
			return ErrBadPhase
		}
		return nil
	})
}

func (s *Service) BeginFight(ctx context.Context, runID int64, slot, level int, isBoss bool) (*Lair, error) {
	return s.mutate(ctx, runID, func(l *Lair) error {
		if !l.BeginFight(slot, level, isBoss) {
			return ErrGone
		}
		return nil
	})
}

func (s *Service) CancelFight(ctx context.Context, runID int64) error {
	_, err := s.mutate(ctx, runID, func(l *Lair) error {
		if !l.CancelFight() {
			return errNoChange
		}
		return nil
	})
	return err
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (string, bool, error) {
	if s.runs == nil {
		return "", false, dungeonrun.ErrRunNotFound
	}
	var kind string
	var applied bool
	_, err := s.mutate(ctx, ev.InstanceRunID, func(l *Lair) error {
		applied, kind = l.ApplyBattleResult(ev.StageFloor, ev.BossNID, ev.SpawnSlot, ev.Won)
		if !applied && ev.Won {
			return ErrGone
		}
		return nil
	})
	if errors.Is(err, ErrGone) {
		return "", false, nil
	}
	return kind, applied, err
}

func (s *Service) ClearPending(ctx context.Context, runID int64, outcomeID int) (*Lair, error) {
	return s.mutate(ctx, runID, func(l *Lair) error {
		if _, ok := l.PopPending(outcomeID); !ok {
			return ErrGone
		}
		return nil
	})
}

func (s *Service) Enemies(floor, level int, isBoss bool) ([]appcombat.NPCTemplateData, error) {
	spec := FightSpec(floor, isBoss)
	fighters := make([]dungeonrun.Fighter, 0, 1+len(spec.Followers))
	fighters = append(fighters, dungeonrun.Fighter{
		CreatureID: spec.CreatureID, Lead: true, HPPct: fullPct, AtkPct: fullPct, DefPct: fullPct,
	})
	for _, fid := range spec.Followers {
		fighters = append(fighters, dungeonrun.Fighter{
			CreatureID: fid, Lead: false, HPPct: fullPct, AtkPct: fullPct, DefPct: fullPct,
		})
	}
	return dungeonrun.BuildFormation(s.data, level, spec.Scale, fighters)
}

func (s *Service) BattleContext(runID int64, floor, slot int, isBoss bool) *combatdomain.BossContext {
	bossNID := ZombieSpawnNPC
	if isBoss {
		bossNID = BossSpawnNPC
	}
	return &combatdomain.BossContext{
		BossNID:       bossNID,
		Source:        "stage",
		StageKey:      StageKey,
		StageFloor:    floor,
		InstanceRunID: runID,
		SpawnSlot:     slot,
	}
}
