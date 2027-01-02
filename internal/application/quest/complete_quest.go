package quest

import (
	"context"

	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) CompleteQuestWithChoice(ctx context.Context, charID int64, questID int, selectedAwardID int) (*quest.QuestProgress, map[string]interface{}, error) {
	unlock := s.lockChar(charID)
	defer unlock()

	if IsLockedTetQuest(questID) {
		return nil, nil, &QuestRuleError{Message: MsgTetQuestLocked}
	}
	if IsLockedZombieLairQuest(questID) {
		return nil, nil, &QuestRuleError{Message: MsgZombieLairQuestLocked}
	}

	if s.IsLoopChild(questID) {
		return s.completeLoopChildQuestUnlocked(ctx, charID, questID, selectedAwardID)
	}

	qp, err := s.questRepo.FindByCharacterAndQuest(ctx, charID, questID)
	if err != nil {
		if pkgerrors.Is(err, pkgerrors.ErrNotFound) {
			return nil, nil, &QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}
		}
		return nil, nil, err
	}
	if qp == nil || qp.Status != quest.QuestStatusActive {
		return nil, nil, &QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}
	}
	if err := s.syncCollectObjectives(ctx, qp); err != nil {
		return nil, nil, err
	}
	if !qp.CanComplete() {
		return nil, nil, &QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}
	}

	var questTpl *models.QuestTemplate
	var allAwards []*models.QuestAwardTemplate
	if s.gameDataManager != nil {
		questTpl = s.gameDataManager.GetQuest(questID)
		allAwards = s.gameDataManager.GetQuestAwards(questID)
	}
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
	var extraGrants []item.BagGrant
	isCallBoard := questTpl != nil && int(questTpl.Type) == predef.QuestTypeCallboard
	if isCallBoard {
		color := s.GetCallBoardColorOrDefault(charID, questID, 0)
		extraGrants = append(extraGrants, rollCallBoardExtraGrants(color, s.roll)...)
	}
	if questTpl != nil && int(questTpl.Type) == predef.QuestTypeAngel {
		extraGrants = append(extraGrants, angelExtraGrants(questTpl.SubType)...)
	}
	if len(extraGrants) > 0 {
		grants = append(grants, extraGrants...)
	}
	isClassQuest := questTpl != nil && int(questTpl.Type) == predef.QuestTypeClass
	var classQuestSt *classQuestState
	var prevClassQuestSt classQuestState
	classDoneBefore := 0
	if isClassQuest {
		var cqErr error
		classQuestSt, cqErr = s.loadClassQuestState(ctx, charID)
		if cqErr != nil {
			return nil, nil, cqErr
		}
		prevClassQuestSt = *classQuestSt
		classDoneBefore = classQuestSt.D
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

	prevStatus := qp.Status
	prevCount := qp.CompletionCount
	qp.Complete()
	if err := s.questRepo.Update(ctx, qp); err != nil {
		qp.Status = prevStatus
		qp.CompletionCount = prevCount
		if ledger != nil {
			_ = ledger.Undo(ctx)
		}
		return nil, nil, wrapRollbackErr(err, ledger)
	}

	var activePetSnap *domainpet.Pet
	if s.petService != nil {
		if ap, pErr := s.petService.GetActivePet(ctx, charID); pErr == nil && ap != nil {
			cp := *ap
			activePetSnap = &cp
		}
	}

	rewards, grantedPetIDs, err := s.applySelectedRewardsWithLedger(ctx, ledger, charID, questID, classDoneBefore, selectedAwards)
	if err != nil {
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
		if s.charRepo != nil && char != nil {
			restore := charSnap
			_ = s.charRepo.Update(ctx, &restore)
		}
		qp.Status = prevStatus
		qp.CompletionCount = prevCount
		_ = s.questRepo.Update(ctx, qp)
		return nil, nil, wrapRollbackErr(err, ledger)
	}

	if len(extraGrants) > 0 && ledger != nil && s.itemService != nil {
		if _, err := s.applyLoopMilestoneBonusWithLedger(ctx, ledger, charID, extraGrants, 0, rewards); err != nil {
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
			if s.charRepo != nil && char != nil {
				restore := charSnap
				_ = s.charRepo.Update(ctx, &restore)
			}
			qp.Status = prevStatus
			qp.CompletionCount = prevCount
			_ = s.questRepo.Update(ctx, qp)
			return nil, nil, wrapRollbackErr(err, ledger)
		}
	}

	if isClassQuest && classQuestSt != nil {
		classQuestSt.D++
		if err := s.saveClassQuestState(ctx, charID, classQuestSt); err != nil {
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
			if s.charRepo != nil && char != nil {
				restore := charSnap
				_ = s.charRepo.Update(ctx, &restore)
			}
			qp.Status = prevStatus
			qp.CompletionCount = prevCount
			_ = s.questRepo.Update(ctx, qp)
			_ = s.saveClassQuestState(ctx, charID, &prevClassQuestSt)
			return nil, nil, wrapRollbackErr(err, ledger)
		}
	}

	deletedPetIDs := make([]int64, 0, len(victimPetIDs))
	if s.petService != nil {
		for _, pid := range victimPetIDs {
			if err := s.petService.DeletePet(ctx, charID, pid); err != nil {
				s.logger.Warn("Failed to delete submitted quest pet", zap.Int64("pet_id", pid), zap.Error(err))
			} else {
				deletedPetIDs = append(deletedPetIDs, pid)
			}
		}
	}

	if rewards == nil {
		rewards = make(map[string]interface{})
	}
	if len(consumedItems) > 0 {
		rewards["consumedItems"] = consumedItems
	}
	if len(deletedPetIDs) > 0 {
		rewards["consumedPets"] = deletedPetIDs
	}
	history := &quest.QuestHistory{
		CharacterID:    charID,
		QuestID:        questID,
		CompletedAt:    s.now(),
		RewardsClaimed: rewards,
	}
	if err := s.questRepo.RecordHistory(ctx, history); err != nil && s.logger != nil {
		s.logger.Warn("Failed to record quest history", zap.Error(err))
	}
	if questTpl != nil && (isDailyResetQuestType(int(questTpl.Type)) || int(questTpl.Type) == predef.QuestTypeAngel) {
		if err := s.questRepo.Delete(ctx, qp.ID); err != nil && s.logger != nil {
			s.logger.Warn("Failed to reset daily quest for re-take",
				zap.Int64("character_id", charID), zap.Int("quest_id", questID), zap.Error(err))
		}
	}
	if isCallBoard {
		_ = s.clearCallBoardActive(ctx, charID, questID)
	}
	return qp, rewards, nil
}
