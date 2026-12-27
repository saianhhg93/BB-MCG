// Desert Treasure (Kho Báu Đại Mạc) gate locks, Q1 daily-repeat rules, quest finish listener, and chest recording.
package dungeonrun

import (
	"context"
	"slices"
)

const (
	DesertTreasureChestItemID  = 295
	DesertTreasureChestQuestID = 1462
	DesertTreasureChestMapID   = 503
)

type LockedGateRule struct {
	GateID       int
	MapID        int
	QuestID      int
	BossNPCIDs   []int
	RequireChest bool
	Hint         string
}

var DesertTreasureLockedGates = map[int]LockedGateRule{
	1418: {
		GateID:     1418,
		MapID:      500,
		QuestID:    1457,
		BossNPCIDs: []int{684, 685},
		Hint:       "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (1) hoặc hạ lại Bất Hủ Vương và Độc Xà Lãnh Chúa trong phiên này.",
	},
	1420: {
		GateID:     1420,
		MapID:      501,
		QuestID:    1459,
		BossNPCIDs: []int{686},
		Hint:       "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (3) hoặc hạ lại Xác Ướp Hồi Sinh trong phiên này.",
	},
	1422: {
		GateID:     1422,
		MapID:      502,
		QuestID:    5418,
		BossNPCIDs: []int{688},
		Hint:       "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (6) hoặc hạ lại Hướng Dẫn Vong Hồn trong phiên này.",
	},
	1425: {
		GateID:       1425,
		MapID:        503,
		QuestID:      1462,
		RequireChest: true,
		Hint:         "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (7) hoặc mở Bảo Rương Cổ ở tầng 4 trong phiên này.",
	},
}

var DesertTreasureQuestIDs = map[int]bool{
	1457: true,
	1458: true,
	1459: true,
	1460: true,
	1461: true,
	5418: true,
	1462: true,
	1463: true,
}

var DesertTreasureChestNPCIDs = map[int]bool{
	195: true,
	196: true,
	197: true,
	201: true,
	202: true,
}

func IsDesertTreasureQuest(questID int) bool {
	return DesertTreasureQuestIDs[questID]
}

func IsDesertTreasureChestNPC(npcID int) bool {
	return DesertTreasureChestNPCIDs[npcID]
}

func charFinishedQuestInProgress(p *Progress, questID int, charID int64) bool {
	if p == nil || p.QuestFinishes == nil {
		return false
	}
	return slices.Contains(p.QuestFinishes[questID], charID)
}

func q1ConditionMet(rule LockedGateRule, p *Progress) bool {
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
	if s == nil || charID <= 0 || !IsDesertTreasureQuest(int(questID)) {
		return nil
	}
	run, ok := s.ActiveRunForChar(charID)
	if !ok || run == nil || run.Dungeon != DesertTreasureKey {
		return nil
	}
	qid := int(questID)
	_, err := s.MutateProgress(ctx, run.ID, func(p *Progress) bool {
		changed := false
		if p.QuestFinishes == nil {
			p.QuestFinishes = make(map[int][]int64)
		}
		if !slices.Contains(p.QuestFinishes[qid], charID) {
			p.QuestFinishes[qid] = append(p.QuestFinishes[qid], charID)
			changed = true
		}
		if charID == s.runLeaderID(run.ID) {
			for gateID, rule := range DesertTreasureLockedGates {
				if rule.QuestID == qid && !p.OpenedGates[gateID] {
					if p.OpenedGates == nil {
						p.OpenedGates = make(map[int]bool)
					}
					p.OpenedGates[gateID] = true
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
	_, _ = s.MutateProgress(ctx, runID, func(p *Progress) bool {
		changed := false
		for gateID, rule := range DesertTreasureLockedGates {
			if p.OpenedGates[gateID] {
				continue
			}
			if charFinishedQuestInProgress(p, rule.QuestID, newLeaderID) {
				if p.OpenedGates == nil {
					p.OpenedGates = make(map[int]bool)
				}
				p.OpenedGates[gateID] = true
				changed = true
			}
		}
		return changed
	})
}

func (s *Service) CheckAndUnlockGate(
	ctx context.Context,
	charID int64,
	currentMapID int,
	gateID int,
	completedLookup func(context.Context, int64) ([]int, error),
) (bool, string) {
	if !IsDungeonMap(currentMapID) {
		return true, ""
	}
	if s == nil {
		return false, "Không thể xác minh trạng thái phiên phó bản."
	}
	run, ok := s.ActiveRunForChar(charID)
	if !ok || run == nil || !s.IsRunMap(run.ID, currentMapID) {
		return false, "Bạn không thuộc phiên phó bản hợp lệ."
	}
	if run.Dungeon != DesertTreasureKey {
		return true, ""
	}
	rule, isLocked := DesertTreasureLockedGates[gateID]
	if !isLocked {
		return true, ""
	}
	if run.Progress.OpenedGates[gateID] {
		return true, ""
	}

	unlock := func() (bool, string) {
		_, err := s.MutateProgress(ctx, run.ID, func(p *Progress) bool {
			if p.OpenedGates == nil {
				p.OpenedGates = make(map[int]bool)
			}
			if p.OpenedGates[gateID] {
				return false
			}
			p.OpenedGates[gateID] = true
			return true
		})
		if err != nil {
			return false, "Không thể lưu trạng thái mở cổng, vui lòng thử lại."
		}
		return true, ""
	}

	if charFinishedQuestInProgress(&run.Progress, rule.QuestID, run.LeaderID) {
		return unlock()
	}

	if completedLookup != nil {
		completedIDs, err := completedLookup(ctx, run.LeaderID)
		if err != nil {
			return false, "Không thể kiểm tra tiến độ nhiệm vụ của trưởng nhóm."
		}
		if slices.Contains(completedIDs, rule.QuestID) && q1ConditionMet(rule, &run.Progress) {
			return unlock()
		}
	}

	return false, rule.Hint
}

func (s *Service) IsGateInQ1State(ctx context.Context, runID int64, gateID int, completedLookup func(context.Context, int64) ([]int, error)) (bool, error) {
	run, ok := s.GetRun(runID)
	if !ok || run == nil {
		return false, ErrRunNotFound
	}
	rule, isLocked := DesertTreasureLockedGates[gateID]
	if !isLocked || run.Progress.OpenedGates[gateID] {
		return false, nil
	}
	if charFinishedQuestInProgress(&run.Progress, rule.QuestID, run.LeaderID) {
		return false, nil
	}
	if completedLookup == nil {
		return false, nil
	}
	completedIDs, err := completedLookup(ctx, run.LeaderID)
	if err != nil {
		return false, err
	}
	return slices.Contains(completedIDs, rule.QuestID), nil
}

func (s *Service) RecordChestOpened(ctx context.Context, runID, charID int64, openGate1425 bool) error {
	_, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
		changed := false
		if !p.AnyChestOpened {
			p.AnyChestOpened = true
			changed = true
		}
		if charID > 0 {
			if p.OpenedChests == nil {
				p.OpenedChests = make(map[int64]bool)
			}
			if !p.OpenedChests[charID] {
				p.OpenedChests[charID] = true
				changed = true
			}
		}
		if openGate1425 && !p.OpenedGates[1425] {
			if p.OpenedGates == nil {
				p.OpenedGates = make(map[int]bool)
			}
			p.OpenedGates[1425] = true
			changed = true
		}
		return changed
	})
	return err
}
