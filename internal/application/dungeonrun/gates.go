// Gate evaluation for every declared dungeon: quest gates, boss gates, random gates, and unlocks on quest turn-in.
package dungeonrun

import (
	"context"
	"math/rand"
	"slices"
	"sort"
)

type CompletedLookup = func(context.Context, int64) ([]int, error)

type GateResult struct {
	Open    bool
	Wrong   bool
	Found   bool
	Message string
}

const (
	msgGateNoRun    = "Bạn không thuộc phiên phó bản hợp lệ."
	msgGateNoState  = "Không thể xác minh trạng thái phiên phó bản."
	msgGateSave     = "Không thể lưu trạng thái mở cổng, vui lòng thử lại."
	msgGateLookup   = "Không thể kiểm tra tiến độ nhiệm vụ của trưởng nhóm."
	msgGateNotFound = "Cổng này chưa được mở."
)

func charFinishedQuestInProgress(p *Progress, questID int, charID int64) bool {
	return p != nil && questID > 0 && slices.Contains(p.QuestFinishes[questID], charID)
}

func q1ConditionMet(rule GateRule, p *Progress) bool {
	if p == nil {
		return false
	}
	if rule.RequireChest {
		return p.AnyChestOpened
	}
	if len(rule.BossNPCIDs) == 0 {
		return false
	}
	for _, bid := range rule.BossNPCIDs {
		if !p.KilledBosses[bid] {
			return false
		}
	}
	return true
}

func (s *Service) OnQuestFinished(ctx context.Context, charID, questID int64) error {
	if s == nil || charID <= 0 {
		return nil
	}
	qid := int(questID)
	spec, ok := SpecByQuest(qid)
	if !ok {
		return nil
	}
	run, ok := s.ActiveRunForChar(charID)
	if !ok || run == nil || run.Dungeon != spec.Key {
		return nil
	}
	_, err := s.MutateProgress(ctx, run.ID, func(p *Progress) bool {
		changed := false
		if !slices.Contains(p.QuestFinishes[qid], charID) {
			if p.QuestFinishes == nil {
				p.QuestFinishes = make(map[int][]int64)
			}
			p.QuestFinishes[qid] = append(p.QuestFinishes[qid], charID)
			changed = true
		}
		if charID == s.runLeaderID(run.ID) {
			for gateID, rule := range spec.Gates {
				if rule.QuestID == qid && rule.RandomGroup == "" && setFlag(&p.OpenedGates, gateID) {
					changed = true
				}
			}
		}
		return changed
	})
	return err
}

func (s *Service) unlockGatesForNewLeader(ctx context.Context, runID, newLeaderID int64) {
	if s == nil || runID <= 0 || newLeaderID <= 0 {
		return
	}
	run, ok := s.GetRun(runID)
	if !ok {
		return
	}
	spec, ok := SpecByKey(run.Dungeon)
	if !ok {
		return
	}
	_, _ = s.MutateProgress(ctx, runID, func(p *Progress) bool {
		changed := false
		for gateID, rule := range spec.Gates {
			if rule.RandomGroup == "" && charFinishedQuestInProgress(p, rule.QuestID, newLeaderID) && setFlag(&p.OpenedGates, gateID) {
				changed = true
			}
		}
		return changed
	})
}

func (s *Service) CheckAndUnlockGate(ctx context.Context, charID int64, currentMapID int, gateID int, completedLookup CompletedLookup) (bool, string) {
	if !IsDungeonMap(currentMapID) {
		return true, ""
	}
	res := s.TryGate(ctx, charID, currentMapID, gateID, completedLookup)
	return res.Open, res.Message
}

func (s *Service) TryGate(ctx context.Context, charID int64, currentMapID int, gateID int, completedLookup CompletedLookup) GateResult {
	if s == nil {
		return GateResult{Message: msgGateNoState}
	}
	run, ok := s.ActiveRunForChar(charID)
	if !ok || run == nil || !s.IsRunMap(run.ID, currentMapID) {
		return GateResult{Message: msgGateNoRun}
	}
	spec, ok := SpecByKey(run.Dungeon)
	if !ok {
		return GateResult{Message: msgGateNoState}
	}
	rule, declared := spec.Gates[gateID]
	if !declared {
		return GateResult{Open: true}
	}
	if rule.MapID > 0 && rule.MapID != currentMapID {
		return GateResult{Message: msgGateNotFound}
	}
	if run.Progress.OpenedGates[gateID] {
		return GateResult{Open: true}
	}
	if len(rule.Needs) > 0 {
		if run.Progress.AllDone(rule.Needs) {
			return GateResult{Open: true}
		}
		return GateResult{Message: rule.Hint}
	}
	if rule.QuestID <= 0 && rule.RandomGroup == "" {
		return GateResult{Open: true}
	}

	allowed := charFinishedQuestInProgress(&run.Progress, rule.QuestID, run.LeaderID)
	if !allowed && completedLookup != nil {
		completedIDs, err := completedLookup(ctx, run.LeaderID)
		if err != nil {
			return GateResult{Message: msgGateLookup}
		}
		allowed = slices.Contains(completedIDs, rule.QuestID) && (rule.QuestToday || q1ConditionMet(rule, &run.Progress))
	}
	if !allowed {
		return GateResult{Message: rule.Hint}
	}
	if rule.RandomGroup != "" {
		return s.tryRandomGate(ctx, run.ID, spec, rule)
	}
	if err := s.openGate(ctx, run.ID, gateID); err != nil {
		return GateResult{Message: msgGateSave}
	}
	return GateResult{Open: true}
}

func (s *Service) openGate(ctx context.Context, runID int64, gateID int) error {
	_, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
		return setFlag(&p.OpenedGates, gateID)
	})
	return err
}

func (s *Service) tryRandomGate(ctx context.Context, runID int64, spec DungeonSpec, rule GateRule) GateResult {
	correct := 0
	_, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
		changed := s.drawRandomGates(spec, p)
		correct = p.CorrectGates[rule.RandomGroup]
		if correct == rule.GateID && setFlag(&p.OpenedGates, rule.GateID) {
			changed = true
		}
		return changed
	})
	if err != nil {
		return GateResult{Message: msgGateSave}
	}
	if correct != rule.GateID {
		return GateResult{Wrong: true, Message: "Đây không phải cổng đúng, bạn bị đưa trở lại đầu tầng."}
	}
	return GateResult{Open: true, Found: true, Message: "Đây là cổng đúng! Từ giờ cổng này luôn mở trong phiên."}
}

func (s *Service) drawRandomGates(spec DungeonSpec, p *Progress) bool {
	groups := map[string][]int{}
	for gateID, rule := range spec.Gates {
		if rule.RandomGroup != "" && p.CorrectGates[rule.RandomGroup] == 0 {
			groups[rule.RandomGroup] = append(groups[rule.RandomGroup], gateID)
		}
	}
	for name, ids := range groups {
		sort.Ints(ids)
		if p.CorrectGates == nil {
			p.CorrectGates = make(map[string]int)
		}
		p.CorrectGates[name] = ids[rand.Intn(len(ids))]
	}
	return len(groups) > 0
}

func (s *Service) IsGateInQ1State(ctx context.Context, runID int64, gateID int, completedLookup CompletedLookup) (bool, error) {
	run, ok := s.GetRun(runID)
	if !ok || run == nil {
		return false, ErrRunNotFound
	}
	spec, _ := SpecByKey(run.Dungeon)
	rule, isLocked := spec.Gates[gateID]
	if !isLocked || run.Progress.OpenedGates[gateID] {
		return false, nil
	}
	if charFinishedQuestInProgress(&run.Progress, rule.QuestID, run.LeaderID) || completedLookup == nil {
		return false, nil
	}
	completedIDs, err := completedLookup(ctx, run.LeaderID)
	if err != nil {
		return false, err
	}
	return slices.Contains(completedIDs, rule.QuestID), nil
}
