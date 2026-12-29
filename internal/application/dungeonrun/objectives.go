// Run objectives beyond a single boss: many copies of one NPC, collecting, timed groups, hunted creatures, and quest checks.
package dungeonrun

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.uber.org/zap"
)

var ErrSpawnGone = errors.New("dungeon npc is gone")

type TimedGroup struct {
	NPCIDs []int
	Window time.Duration
	Label  string
}

type HuntRule struct {
	CreatureIDs []int
	MapID       int
	NPCID       int
	Required    int
	Label       string
}

type QuestNeed struct {
	Done []int
	Hint string
}

func (g TimedGroup) required(members int) int {
	return min(max(members, 1), len(g.NPCIDs))
}

func (s *Service) activeMembers(runID int64) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.runs[runID].ActiveMemberIDs())
}

func (s DungeonSpec) timedGroup(npcID int) (TimedGroup, bool) {
	if s.Timed == nil || !slices.Contains(s.Timed.NPCIDs, npcID) {
		return TimedGroup{}, false
	}
	return *s.Timed, true
}

func (g TimedGroup) settle(p *Progress, now time.Time, members int) bool {
	changed := false
	for npcID, downAt := range p.DownAt {
		if now.Sub(time.Unix(downAt, 0)) >= g.Window {
			delete(p.DownAt, npcID)
			changed = true
		}
	}
	if len(p.DownAt) == 0 || len(p.DownAt) < g.required(members) {
		return changed
	}
	for _, npcID := range g.NPCIDs {
		setFlag(&p.Marks, npcID)
	}
	p.DownAt = nil
	return true
}

func (s *Service) SettleTimed(ctx context.Context, runID int64) {
	run, ok := s.GetRun(runID)
	if !ok || len(run.Progress.DownAt) == 0 {
		return
	}
	spec, ok := SpecByKey(run.Dungeon)
	if !ok || spec.Timed == nil {
		return
	}
	if _, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
		return spec.Timed.settle(p, s.Now(), s.activeMembers(runID))
	}); err != nil {
		s.log().Error("dungeon timed group not settled", zap.Int64("run_id", runID), zap.Error(err))
	}
}

func (s *Service) recordBattleWin(spec DungeonSpec, rule BattleRule, runID int64, slot int, p *Progress, playerIDs []int64, rollFn func() float64) bool {
	spawn, spawned := spec.spawnRule(rule.NPCID)
	if !spawned {
		return recordWin(rule, p, playerIDs, rollFn)
	}
	if !spawn.visible(p, slot) {
		return false
	}
	if group, timed := spec.timedGroup(rule.NPCID); timed {
		now := s.Now()
		group.settle(p, now, s.activeMembers(runID))
		if p.DownAt == nil {
			p.DownAt = make(map[int]int64)
		}
		p.DownAt[rule.NPCID] = now.Unix()
		group.settle(p, now, s.activeMembers(runID))
		return true
	}
	if spawn.renews() || len(spawn.Points) >= rule.WinsNeeded() {
		spawn.take(p, slot)
	}
	recordWin(rule, p, playerIDs, rollFn)
	return true
}

func addUnits(p *Progress, npcID, units, required int) int {
	if p.Wins == nil {
		p.Wins = make(map[int]int)
	}
	p.Wins[npcID] = min(p.Wins[npcID]+units, required)
	if p.Wins[npcID] >= required {
		setFlag(&p.Marks, npcID)
	}
	return p.Wins[npcID]
}

func (s *Service) Collect(ctx context.Context, runID int64, rule ActionRule, spawn Spawn) (int, error) {
	total := 0
	err := s.takeSpawn(ctx, runID, spawn, func(p *Progress) {
		total = addUnits(p, spawn.NPCID, rule.PerClaim, rule.Required)
	})
	return total, err
}

func (s *Service) RecordHunt(ctx context.Context, mapID int, playerIDs []int64, creatureIDs []int) (*Run, string) {
	spec, ok := SpecByMap(mapID)
	if !ok || len(spec.Hunts) == 0 {
		return nil, ""
	}
	i := slices.IndexFunc(playerIDs, func(id int64) bool {
		run, in := s.ActiveRunForChar(id)
		return in && run.Dungeon == spec.Key
	})
	if i < 0 {
		return nil, ""
	}
	runID := s.ActiveRunIDForChar(playerIDs[i])
	for _, hunt := range spec.Hunts {
		if hunt.MapID != mapID {
			continue
		}
		killed := 0
		for _, id := range creatureIDs {
			if slices.Contains(hunt.CreatureIDs, id) {
				killed++
			}
		}
		if killed == 0 {
			continue
		}
		total := 0
		run, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
			if p.Done(hunt.NPCID) {
				return false
			}
			total = addUnits(p, hunt.NPCID, killed, hunt.Required)
			return true
		})
		if err != nil {
			s.log().Error("dungeon hunt not saved", zap.Int64("run_id", runID), zap.Int("npc_id", hunt.NPCID), zap.Error(err))
			return nil, ""
		}
		if total > 0 {
			return run, fmt.Sprintf("%s: %d/%d.", hunt.Label, total, hunt.Required)
		}
	}
	return nil, ""
}

func QuestBlocked(run *Run, questID int) (string, bool) {
	spec, ok := SpecByKey(run.Dungeon)
	if !ok {
		return "", false
	}
	need, declared := spec.QuestNeeds[questID]
	if !declared || run.Progress.AllDone(need.Done) {
		return "", false
	}
	return need.Hint, true
}

func CreatureBeaten(run *Run, creatureID int) bool {
	spec, ok := SpecByKey(run.Dungeon)
	if !ok {
		return false
	}
	for npcID, rule := range spec.Battles {
		if rule.CreatureID == creatureID && run.Progress.KilledBosses[npcID] {
			return true
		}
	}
	return false
}

func (s *Service) BattleNotice(runID int64, npcID int) string {
	run, ok := s.GetRun(runID)
	if !ok {
		return ""
	}
	spec, ok := SpecByKey(run.Dungeon)
	if !ok {
		return ""
	}
	p := &run.Progress
	if group, timed := spec.timedGroup(npcID); timed {
		if p.Done(npcID) {
			return "Phong ấn đã được giải trừ!"
		}
		need := group.required(len(run.ActiveMemberIDs()))
		return fmt.Sprintf("Đã hạ %d/%d %s. Phải hạ đủ trong %d phút, nếu không chúng sẽ hồi lại.", len(p.DownAt), need, group.Label, int(group.Window.Minutes()))
	}
	if goal, counted := spec.Actions[npcID]; counted && goal.Required > 0 {
		return fmt.Sprintf("%s: %d/%d.", goal.ItemName, min(p.Wins[npcID], goal.Required), goal.Required)
	}
	rule := spec.Battles[npcID]
	left := rule.WinsNeeded() - p.Wins[npcID]
	if p.Wins[npcID] == 0 || left <= 0 || rule.Fake {
		return ""
	}
	label := rule.Label
	if label == "" {
		return fmt.Sprintf("Còn %d Vệ Sĩ nữa mới mở được cổng.", left)
	}
	return fmt.Sprintf("Còn %d trận với %s.", left, label)
}
