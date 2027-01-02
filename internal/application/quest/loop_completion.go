package quest

import (
	"context"
	"errors"

	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) pickNextChild(ctx context.Context, charID int64, lid int, excludeQuestID int) *models.QuestTemplate {
	if s.gameDataManager == nil || s.charRepo == nil {
		return nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil
	}
	pool := s.gameDataManager.GetLoopChildren(loopChildPool(lid))
	candidates := make([]*models.QuestTemplate, 0, len(pool))
	for _, tpl := range pool {
		if tpl == nil {
			continue
		}
		effectiveLevel := char.Level
		if int(tpl.IsRebirth) > 0 {
			effectiveLevel = char.RebirthLvl
		}
		if int(tpl.MinLevel) > 0 && effectiveLevel < int(tpl.MinLevel) {
			continue
		}
		if int(tpl.MaxLevel) > 0 && effectiveLevel > int(tpl.MaxLevel) {
			continue
		}
		candidates = append(candidates, tpl)
	}
	if len(candidates) == 0 {
		return nil
	}
	fightable := make([]*models.QuestTemplate, 0, len(candidates))
	for _, tpl := range candidates {
		if s.loopChildIsFightable(tpl) {
			fightable = append(fightable, tpl)
		}
	}
	if len(fightable) > 0 {
		candidates = fightable
	}
	if len(candidates) > 1 && excludeQuestID > 0 {
		filtered := make([]*models.QuestTemplate, 0, len(candidates))
		for _, tpl := range candidates {
			if int(tpl.ID) != excludeQuestID {
				filtered = append(filtered, tpl)
			}
		}
		if len(filtered) > 0 {
			candidates = filtered
		}
	}
	idx := 0
	if len(candidates) > 1 {
		idx = int(nowMs() % int64(len(candidates)))
		if idx < 0 {
			idx = -idx
		}
	}
	return candidates[idx]
}

func (s *Service) loopChildIsFightable(tpl *models.QuestTemplate) bool {
	if s.gameDataManager == nil || tpl == nil {
		return true
	}
	reqs := s.gameDataManager.GetQuestRequire(int(tpl.ID))
	for _, req := range reqs {
		if int(req.Kind) != 2 || int(req.ItemID) <= 0 {
			continue
		}
		if !s.gameDataManager.CreatureHasMapSpawn(int(req.ItemID)) {
			return false
		}
	}
	return true
}

func (s *Service) grantLoopChild(ctx context.Context, charID int64, questID int) (*quest.QuestProgress, error) {
	if existing, err := s.questRepo.FindByCharacterAndQuest(ctx, charID, questID); err == nil && existing != nil {
		_ = s.questRepo.Delete(ctx, existing.ID)
	}
	qp := quest.NewQuestProgress(charID, questID, s.GetInitialObjectives(questID))
	if err := s.questRepo.Save(ctx, qp); err != nil {
		return nil, err
	}
	return qp, nil
}

func (s *Service) completeLoopChildQuest(ctx context.Context, charID int64, questID int) (*quest.QuestProgress, map[string]interface{}, error) {
	unlock := s.lockChar(charID)
	defer unlock()
	return s.completeLoopChildQuestUnlocked(ctx, charID, questID, 0)
}

func (s *Service) completeLoopChildQuestUnlocked(ctx context.Context, charID int64, questID int, selectedAwardID int) (*quest.QuestProgress, map[string]interface{}, error) {
	if s.loopRepo == nil || s.gameDataManager == nil {
		return nil, nil, errors.New("loop system not configured")
	}

	qp, err := s.questRepo.FindByCharacterAndQuest(ctx, charID, questID)
	if err != nil {
		if pkgerrors.Is(err, pkgerrors.ErrNotFound) {
			return nil, nil, &QuestRuleError{Message: MsgQuestNotReady}
		}
		return nil, nil, err
	}
	if qp == nil || qp.Status != quest.QuestStatusActive {
		return nil, nil, &QuestRuleError{Message: MsgQuestNotReady}
	}
	if err := s.syncCollectObjectives(ctx, qp); err != nil {
		return nil, nil, err
	}
	if !qp.CanComplete() {
		return nil, nil, &QuestRuleError{Message: MsgQuestNotReady}
	}

	states, err := s.loopRepo.GetAll(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	var state *quest.LoopState
	for _, st := range states {
		if st.Active && st.ActiveQuestID == questID {
			state = st
			break
		}
	}
	if state == nil {
		return nil, nil, &QuestRuleError{Message: MsgQuestNotReady}
	}
	loopTpl := s.gameDataManager.GetQuestLoop(state.LoopID)
	if loopTpl == nil {
		return nil, nil, &QuestRuleError{Message: MsgQuestNotReady}
	}

	prevState := *state
	newFt := state.Ft + 1

	questTpl := s.gameDataManager.GetQuest(questID)
	allAwards := s.gameDataManager.GetQuestAwards(questID)
	var char *character.Character
	var charSnap character.Character
	if s.charRepo != nil {
		char, err = s.charRepo.FindByID(ctx, charID)
		if err != nil {
			return nil, nil, err
		}
		if char != nil {
			charSnap = *char
		}
	}
	classID := 0
	if char != nil {
		classID = char.ClassID
	}
	selectedAwards, err := s.selectAwardsForQuest(questTpl, allAwards, classID, selectedAwardID)
	if err != nil {
		return nil, nil, err
	}
	grants, err := s.precheckQuestRewards(ctx, char, qp, selectedAwards)
	if err != nil {
		return nil, nil, err
	}
	charLevel := 0
	if char != nil {
		charLevel = char.Level
	}
	milestoneGrants, milestoneMedalID := rollLoopMilestoneDrops(state.LoopID, newFt, charLevel, s.gameDataManager, s.roll)
	milestoneGrants = append(milestoneGrants, skyParkNoteDrop(state.LoopID, newFt, s.now(), s.roll)...)
	if len(milestoneGrants) > 0 {
		grants = append(grants, milestoneGrants...)
	}
	victimPetIDs, err := s.selectSubmitPetVictims(ctx, qp)
	if err != nil {
		return nil, nil, err
	}

	var ledger *item.Ledger
	if s.itemService != nil {
		ledger = s.itemService.OpenLedger(charID)
	}
	consumedItems, err := s.takeCollectItemsWithLedger(ctx, ledger, qp)
	if err != nil {
		return nil, nil, err
	}
	if ledger != nil && len(grants) > 0 {
		if err := ledger.Room(ctx, grants...); err != nil {
			_ = ledger.Undo(ctx)
			return nil, nil, wrapRollbackErr(&QuestRuleError{Message: MsgBagFull}, ledger)
		}
	}

	var grantedPetIDs []int64
	var grantedMedal *GrantedMedalEntry
	var activePetSnap *domainpet.Pet
	rollbackAll := func(restoreLoop bool, deleteNextQPID int64) {
		if deleteNextQPID > 0 {
			_ = s.questRepo.Delete(ctx, deleteNextQPID)
		}
		if ledger != nil {
			_ = ledger.Undo(ctx)
		}
		if s.petService != nil {
			for _, pid := range grantedPetIDs {
				_ = s.petService.DeletePet(ctx, charID, pid)
			}
			if activePetSnap != nil {
				_ = s.petService.RestorePetState(ctx, charID, activePetSnap)
			}
		}
		if grantedMedal != nil && s.medalGranter != nil {
			_ = s.medalGranter.RemoveMedalFromBag(ctx, charID, grantedMedal.TemplateID, 1)
		}
		if s.charRepo != nil && char != nil {
			restore := charSnap
			_ = s.charRepo.Update(ctx, &restore)
		}
		if restoreLoop {
			stCopy := prevState
			_, _ = s.loopRepo.Upsert(ctx, &stCopy)
		}
	}

	rewards, grantedPetIDs, err := s.applySelectedRewardsWithLedger(ctx, ledger, charID, questID, qp.CompletionCount, selectedAwards)
	if err != nil {
		rollbackAll(false, 0)
		return nil, nil, wrapRollbackErr(err, ledger)
	}
	if rewards == nil {
		rewards = make(map[string]interface{})
	}
	updatedChar, petSnap, err := s.applyLoopRoundRewards(ctx, charID, state.LoopID, charLevel, newFt, rewards)
	activePetSnap = petSnap
	if updatedChar != nil {
		char = updatedChar
	}
	if err != nil {
		rollbackAll(false, 0)
		return nil, nil, wrapRollbackErr(err, ledger)
	}
	grantedMedal, err = s.applyLoopMilestoneBonusWithLedger(ctx, ledger, charID, milestoneGrants, milestoneMedalID, rewards)
	if err != nil {
		rollbackAll(false, 0)
		return nil, nil, wrapRollbackErr(err, ledger)
	}

	npcIDs := make([]int, 0, 3)
	if int(loopTpl.Nid) > 0 {
		npcIDs = append(npcIDs, int(loopTpl.Nid))
	}
	if questTpl != nil && int(questTpl.FinishNPC) > 0 {
		npcIDs = append(npcIDs, int(questTpl.FinishNPC))
	}

	var nextQP *quest.QuestProgress
	var createdNextQPID int64
	reusedSameRow := false
	if newFt < int(loopTpl.Num) {
		child := s.pickNextChild(ctx, charID, state.LoopID, questID)
		if child == nil {
			s.logger.Warn("No eligible next loop child; ending cycle early",
				zap.Int64("character_id", charID), zap.Int("loop_id", state.LoopID))
			if _, err := s.loopRepo.Deactivate(ctx, charID, state.LoopID); err != nil {
				rollbackAll(false, 0)
				return nil, nil, wrapRollbackErr(err, ledger)
			}
		} else {
			state.Ft = newFt
			state.ActiveQuestID = int(child.ID)
			if _, err := s.loopRepo.Upsert(ctx, state); err != nil {
				rollbackAll(false, 0)
				return nil, nil, wrapRollbackErr(err, ledger)
			}
			if int(child.ID) == questID {
				resetQP := quest.NewQuestProgress(charID, int(child.ID), s.GetInitialObjectives(int(child.ID)))
				resetQP.ID = qp.ID
				if err := s.questRepo.Update(ctx, resetQP); err != nil {
					rollbackAll(true, 0)
					return nil, nil, wrapRollbackErr(err, ledger)
				}
				nextQP = resetQP
				reusedSameRow = true
			} else {
				nextQP, err = s.grantLoopChild(ctx, charID, int(child.ID))
				if err != nil {
					rollbackAll(true, 0)
					return nil, nil, wrapRollbackErr(err, ledger)
				}
				if nextQP != nil {
					createdNextQPID = nextQP.ID
				}
			}
			if int(child.FinishNPC) > 0 {
				npcIDs = append(npcIDs, int(child.FinishNPC))
			}
		}
	} else {
		if _, err := s.loopRepo.Deactivate(ctx, charID, state.LoopID); err != nil {
			rollbackAll(false, 0)
			return nil, nil, wrapRollbackErr(err, ledger)
		}
	}

	if !reusedSameRow {
		if err := s.questRepo.Delete(ctx, qp.ID); err != nil {
			rollbackAll(true, createdNextQPID)
			return nil, nil, wrapRollbackErr(err, ledger)
		}
	}

	s.ClearLoopBossSummonWithContext(ctx, charID)
	deletedPetIDs := make([]int64, 0, len(victimPetIDs))
	if s.petService != nil {
		for _, pid := range victimPetIDs {
			if err := s.petService.DeletePet(ctx, charID, pid); err == nil {
				deletedPetIDs = append(deletedPetIDs, pid)
			}
		}
	}
	if state.LoopID == loopGuildLid && s.guildMembership != nil {
		gr := LookupGuildLoopReward(newFt)
		if gr.GuildExp > 0 || gr.GuildFunds > 0 || gr.PersonalContrib > 0 {
			res, grErr := s.guildMembership.GrantGuildLoopReward(ctx, charID, gr.GuildExp, gr.GuildFunds, gr.PersonalContrib)
			if grErr != nil {
				s.logger.Warn("Failed to grant guild loop reward",
					zap.Int64("character_id", charID),
					zap.Int("round", newFt),
					zap.Error(grErr))
			} else if res != nil {
				rewards["guildLoopReward"] = res
			}
		}
	}

	if len(consumedItems) > 0 {
		rewards["consumedItems"] = consumedItems
	}
	if len(deletedPetIDs) > 0 {
		rewards["consumedPets"] = deletedPetIDs
	}
	rewards["loop"] = map[string]interface{}{"id": state.LoopID, "ft": newFt}
	rewards["loopNextQuest"] = nextQP
	rewards["loopNpcIDs"] = dedupeInts(npcIDs)

	s.logger.Info("Loop child completed",
		zap.Int64("character_id", charID), zap.Int("loop_id", state.LoopID),
		zap.Int("quest_id", questID), zap.Int("ft", newFt))
	return qp, rewards, nil
}

func dedupeInts(ids []int) []int {
	seen := make(map[int]bool, len(ids))
	result := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}
	return result
}
