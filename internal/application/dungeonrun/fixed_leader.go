// Dungeons whose leader is whoever opened the run: the group may split and form again, but nobody inherits the quests.
//
// When that leader leaves before the last boss is down, the run is abandoned and the lifecycle sends the others out.
package dungeonrun

import (
	"context"

	"mcgame-server/internal/gamedata/predef"

	appcombat "mcgame-server/internal/application/combat"

	"go.uber.org/zap"
)

type DailyTaskRecorder func(ctx context.Context, charID int64, taskID string) error

func (r *Run) FixedLeader() bool {
	if r == nil {
		return false
	}
	spec, ok := SpecByKey(r.Dungeon)
	return ok && spec.FixedLeader
}

func (s *Service) abandonWithoutLeader(ctx context.Context, run *Run) bool {
	if !run.FixedLeader() {
		return false
	}
	spec, _ := SpecByKey(run.Dungeon)
	if spec.Final != nil && run.Progress.Done(spec.Final.BossNPCID) {
		return false
	}
	if _, err := s.MutateProgress(ctx, run.ID, func(p *Progress) bool {
		changed := !p.Abandoned
		p.Abandoned = true
		return changed
	}); err != nil {
		s.log().Error("dungeon run without leader not saved as abandoned", zap.Int64("run_id", run.ID), zap.Error(err))
	}
	return true
}

func (s *Service) SetDailyTaskRecorder(fn DailyTaskRecorder) {
	s.mu.Lock()
	s.onDailyTask = fn
	s.mu.Unlock()
}

func (s *Service) recordDailyTask(ctx context.Context, spec DungeonSpec, charIDs []int64) {
	s.mu.RLock()
	record := s.onDailyTask
	s.mu.RUnlock()
	if record == nil || spec.DailyTask == "" {
		return
	}
	for _, charID := range charIDs {
		if charID <= 0 {
			continue
		}
		if err := record(ctx, charID, spec.DailyTask); err != nil {
			s.log().Error("dungeon daily task not recorded", zap.Int64("char_id", charID), zap.String("task", spec.DailyTask), zap.Error(err))
		}
	}
}

func (w WinShare) Amounts(level int) (exp, moneyBind int64) {
	level = clampRewardLevel(level)
	return predef.BasicGetExp[level] * int64(w.ExpPermille) / 1000, predef.BasicGetMoney[level] * int64(w.MoneyPermille) / 1000
}

func (b BattleRule) WeakenPct(p *Progress) int {
	if b.Weaken == nil || p == nil {
		return 0
	}
	return min(p.Wins[b.Weaken.NPCID]*b.Weaken.PerWin, b.Weaken.Max)
}

func WeakenFormation(templates []appcombat.NPCTemplateData, pct int) []appcombat.NPCTemplateData {
	if pct <= 0 {
		return templates
	}
	out := make([]appcombat.NPCTemplateData, len(templates))
	for i, tpl := range templates {
		tpl.Life = scaleStat(tpl.Life, FullPercent-pct)
		tpl.Attack = scaleStat(tpl.Attack, FullPercent-pct)
		tpl.MagicAttack = scaleStat(tpl.MagicAttack, FullPercent-pct)
		out[i] = tpl
	}
	return out
}
