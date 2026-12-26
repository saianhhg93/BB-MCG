package quest

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	pkgitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) selectAwardsForQuest(questTpl *models.QuestTemplate, awards []*models.QuestAwardTemplate, charClassID int, selectedAwardID int) ([]*models.QuestAwardTemplate, error) {
	if questTpl == nil || len(awards) == 0 {
		return awards, nil
	}
	switch int(questTpl.At) {
	case 2:
		if selectedAwardID <= 0 {
			return nil, &QuestRuleError{Message: MsgChooseOneReward}
		}
		for _, a := range awards {
			if a != nil && int(a.ID) == selectedAwardID {
				return []*models.QuestAwardTemplate{a}, nil
			}
		}
		return nil, &QuestRuleError{Message: MsgChooseOneReward}
	case 3:
		token := fmt.Sprintf("|%d|", charClassID)
		filtered := make([]*models.QuestAwardTemplate, 0, len(awards))
		for _, a := range awards {
			if a == nil {
				continue
			}
			if int(a.Type) == 12 {
				filtered = append(filtered, a)
				continue
			}
			reqClass := s.awardReqClass(a)
			if strings.Contains(reqClass, token) {
				filtered = append(filtered, a)
			}
		}
		return filtered, nil
	default:
		return awards, nil
	}
}

func (s *Service) awardReqClass(a *models.QuestAwardTemplate) string {
	if a == nil || s.gameDataManager == nil || a.ItemID <= 0 {
		return ""
	}
	if int(a.Type) == int(creature.TypeEquiptTemplate) {
		if eq := s.gameDataManager.GetEquipment(int(a.ItemID)); eq != nil {
			return eq.ReqClass
		}
		return ""
	}
	if it := s.gameDataManager.GetItem(int(a.ItemID)); it != nil {
		return it.ReqClass
	}
	return ""
}

func (s *Service) precheckQuestRewards(ctx context.Context, char *character.Character, qp *quest.QuestProgress, selected []*models.QuestAwardTemplate) ([]item.BagGrant, error) {
	grants := make([]item.BagGrant, 0, len(selected))
	incomingPets := 0
	for _, award := range selected {
		if award == nil {
			continue
		}
		if int(award.Type) == 12 {
			if s.gameDataManager != nil && s.gameDataManager.GetCreature(int(award.ItemID)) == nil {
				return nil, &QuestRuleError{Message: "Dữ liệu phần thưởng thú cưng không hợp lệ."}
			}
			incomingPets++
			continue
		}
		if award.ItemID <= 0 {
			continue
		}
		tid := int(award.ItemID)
		qty := int(award.Num)
		if qty <= 0 {
			qty = 1
		}
		var itemType pkgitem.ItemType
		colorCode := 0
		if int(award.Type) == int(creature.TypeEquiptTemplate) {
			itemType = pkgitem.ItemTypeEquipment
			if s.gameDataManager != nil && s.gameDataManager.GetEquipment(tid) == nil {
				return nil, &QuestRuleError{Message: "Dữ liệu trang bị phần thưởng không hợp lệ."}
			}
			colorCode = pkgitem.QuestRewardEquipmentColorCodeFromQuality(int(award.Q))
		} else {
			itemType = pkgitem.ItemTypeConsumable
			if s.gameDataManager != nil && s.gameDataManager.GetItem(tid) == nil {
				return nil, &QuestRuleError{Message: "Dữ liệu vật phẩm phần thưởng không hợp lệ."}
			}
		}
		grants = append(grants, item.BagGrant{
			TemplateID: tid,
			ItemType:   itemType,
			Count:      qty,
			IsBound:    true,
			ColorCode:  colorCode,
		})
	}

	if incomingPets > 0 && s.petService != nil && char != nil && char.PetMaxNum > 0 {
		pets, err := s.petService.GetPetList(ctx, char.ID)
		if err != nil {
			return nil, err
		}
		submitCount := 0
		for _, obj := range qp.Objectives {
			if obj.Type == quest.ObjectiveSubmitPet && obj.Required > 0 {
				submitCount += obj.Required
			}
		}
		if len(pets)+incomingPets-submitCount > char.PetMaxNum {
			return nil, &QuestRuleError{Message: MsgPetSlotsFull}
		}
	}

	if s.petService != nil && qp != nil {
		var pets []*domainpet.Pet
		for _, obj := range qp.Objectives {
			if obj.Type != quest.ObjectiveSubmitPet || obj.Required <= 0 {
				continue
			}
			if pets == nil {
				var err error
				pets, err = s.petService.GetPetList(ctx, qp.CharacterID)
				if err != nil {
					return nil, err
				}
			}
			if s.countQualifyingPets(pets, &obj) < obj.Required {
				return nil, &QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}
			}
		}
	}

	return grants, nil
}

func (s *Service) collectItemsToConsume(ctx context.Context, qp *quest.QuestProgress) ([]*pkgitem.Item, int, error) {
	if s.itemService == nil || qp == nil {
		return nil, 0, nil
	}
	type itemKey struct {
		templateID int
		tableType  int
		colorCode  int
	}
	requiredByKey := make(map[itemKey]int)
	for _, obj := range qp.Objectives {
		if obj.Type != quest.ObjectiveCollectItem || obj.Required <= 0 {
			continue
		}
		key := itemKey{
			templateID: obj.Target,
			tableType:  obj.ItemTableType,
			colorCode:  collectObjectiveColorFilter(&obj),
		}
		requiredByKey[key] += obj.Required
	}
	if len(requiredByKey) == 0 {
		return nil, 0, nil
	}
	for key, need := range requiredByKey {
		have, err := s.itemService.CountCarriedItemsByTemplate(ctx, qp.CharacterID, key.templateID, key.tableType, key.colorCode)
		if err != nil {
			return nil, 0, err
		}
		if have < need {
			return nil, 0, &QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}
		}
	}
	return nil, len(requiredByKey), nil
}

func (s *Service) selectSubmitPetVictims(ctx context.Context, qp *quest.QuestProgress) ([]int64, error) {
	if s.petService == nil || qp == nil {
		return nil, nil
	}
	hasPetObj := false
	for _, obj := range qp.Objectives {
		if obj.Type == quest.ObjectiveSubmitPet && obj.Required > 0 {
			hasPetObj = true
			break
		}
	}
	if !hasPetObj {
		return nil, nil
	}
	pets, err := s.petService.GetPetList(ctx, qp.CharacterID)
	if err != nil {
		return nil, err
	}
	victims := make([]int64, 0)
	used := make(map[int64]bool)
	for _, obj := range qp.Objectives {
		if obj.Type != quest.ObjectiveSubmitPet || obj.Required <= 0 {
			continue
		}
		templateName := s.creatureTemplateName(obj.Target)
		candidates := make([]*domainpet.Pet, 0)
		for _, p := range pets {
			if p == nil || used[p.ID] {
				continue
			}
			if petQualifiesForQuestSubmit(p, &obj, templateName) {
				candidates = append(candidates, p)
			}
		}
		if len(candidates) < obj.Required {
			return nil, &QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}
		}
		sort.Slice(candidates, func(i, j int) bool {
			if candidates[i].GrowRate != candidates[j].GrowRate {
				return candidates[i].GrowRate < candidates[j].GrowRate
			}
			return candidates[i].ID < candidates[j].ID
		})
		for i := 0; i < obj.Required; i++ {
			used[candidates[i].ID] = true
			victims = append(victims, candidates[i].ID)
		}
	}
	return victims, nil
}

func (s *Service) CompleteQuestWithChoice(ctx context.Context, charID int64, questID int, selectedAwardID int) (*quest.QuestProgress, map[string]interface{}, error) {
	unlock := s.lockChar(charID)
	defer unlock()

	if s.IsLoopChild(questID) {
		return s.completeLoopChildQuestUnlocked(ctx, charID, questID, selectedAwardID)
	}

	qp, err := s.questRepo.FindByCharacterAndQuest(ctx, charID, questID)
	if err != nil {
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

	if _, _, err := s.collectItemsToConsume(ctx, qp); err != nil {
		return nil, nil, err
	}

	victimPetIDs, err := s.selectSubmitPetVictims(ctx, qp)
	if err != nil {
		return nil, nil, err
	}

	if s.itemService != nil && len(grants) > 0 {
		ledger := s.itemService.OpenLedger(charID)
		if err := ledger.Room(ctx, grants...); err != nil {
			return nil, nil, &QuestRuleError{Message: MsgBagFull}
		}
	}

	consumedItems, err := s.consumeCollectItemsOnly(ctx, qp)
	if err != nil {
		return nil, nil, err
	}

	prevStatus := qp.Status
	prevCount := qp.CompletionCount
	qp.Complete()
	if err := s.questRepo.Update(ctx, qp); err != nil {
		return nil, nil, err
	}

	rewards, grantedPetIDs, err := s.applySelectedRewards(ctx, charID, questID, qp.CompletionCount, selectedAwards)
	if err != nil {
		if s.petService != nil {
			for _, pid := range grantedPetIDs {
				_ = s.petService.DeletePet(ctx, charID, pid)
			}
		}
		if s.charRepo != nil && char != nil {
			restore := charSnap
			_ = s.charRepo.Update(ctx, &restore)
		}
		qp.Status = prevStatus
		qp.CompletionCount = prevCount
		_ = s.questRepo.Update(ctx, qp)
		return nil, nil, err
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
		CompletedAt:    time.Now(),
		RewardsClaimed: rewards,
	}
	if err := s.questRepo.RecordHistory(ctx, history); err != nil && s.logger != nil {
		s.logger.Warn("Failed to record quest history", zap.Error(err))
	}

	if questTpl != nil && int(questTpl.Type) == predef.QuestTypeDaily {
		if err := s.questRepo.Delete(ctx, qp.ID); err != nil && s.logger != nil {
			s.logger.Warn("Failed to reset daily quest for re-take",
				zap.Int64("character_id", charID), zap.Int("quest_id", questID), zap.Error(err))
		}
	}

	return qp, rewards, nil
}

func (s *Service) consumeCollectItemsOnly(ctx context.Context, qp *quest.QuestProgress) ([]map[string]interface{}, error) {
	if s.itemService == nil || qp == nil {
		return nil, nil
	}
	type itemKey struct {
		templateID int
		tableType  int
		colorCode  int
	}
	requiredByKey := make(map[itemKey]int)
	for _, obj := range qp.Objectives {
		if obj.Type != quest.ObjectiveCollectItem || obj.Required <= 0 {
			continue
		}
		key := itemKey{
			templateID: obj.Target,
			tableType:  obj.ItemTableType,
			colorCode:  collectObjectiveColorFilter(&obj),
		}
		requiredByKey[key] += obj.Required
	}
	consumed := make([]map[string]interface{}, 0)
	for key, count := range requiredByKey {
		changes, err := s.itemService.ConsumeCarriedItemsByTemplate(ctx, qp.CharacterID, key.templateID, count, key.tableType, key.colorCode)
		if err != nil {
			return nil, err
		}
		for _, change := range changes {
			if change.Item == nil {
				continue
			}
			entry := map[string]interface{}{
				"deleted": change.Deleted,
				"id":      change.Item.ID,
				"sid":     change.Item.CalculateSID(),
			}
			if !change.Deleted {
				entry["item"] = change.Item.ToDTO()
			}
			consumed = append(consumed, entry)
		}
	}
	return consumed, nil
}

func (s *Service) applySelectedRewards(ctx context.Context, charID int64, questID int, completionCount int, awards []*models.QuestAwardTemplate) (map[string]interface{}, []int64, error) {
	if s.gameDataManager == nil {
		return nil, nil, errors.New("game data manager not set")
	}
	if s.charRepo == nil {
		return nil, nil, errors.New("character repo not set")
	}
	questTpl := s.gameDataManager.GetQuest(questID)
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	oldLevel := char.Level

	totalExp := int64(0)
	totalMoney := int64(0)
	if questTpl != nil {
		switch int(questTpl.Type) {
		case predef.QuestTypeClass:
			totalExp = predef.CalcClassQuestExp(char.Level, char.QuestN)
			totalMoney = predef.CalcClassQuestMoney(char.Level, char.QuestN)
		default:
			totalExp = int64(questTpl.AwardExpRe)
		}
		if int(questTpl.Type) == predef.QuestTypeCallboard {
			color := s.GetCallBoardColorOrDefault(charID, int(questTpl.ID), int(questTpl.Color))
			multiplier := predef.CallboardMultiplier(color)
			totalExp = int64(float64(totalExp) * multiplier)
			totalMoney = int64(float64(questTpl.MoneyNum) * multiplier)
		}
	}
	_ = completionCount

	itemsToGive := make([]map[string]interface{}, 0)
	notifiedItems := make([]map[string]interface{}, 0)
	petsToGive := make([]map[string]interface{}, 0)
	grantedPetIDs := make([]int64, 0)

	var ledger *item.Ledger
	if s.itemService != nil {
		ledger = s.itemService.OpenLedger(charID)
	}

	rollbackItems := func() {
		if ledger != nil {
			_ = ledger.Undo(ctx)
		}
	}

	for _, award := range awards {
		if award == nil {
			continue
		}
		if int(award.Type) == 12 && s.petService != nil {
			pets, err := s.petService.ContractPetsWithQuality(ctx, charID, []int{int(award.ItemID)}, int(award.Q))
			if err != nil {
				rollbackItems()
				return nil, grantedPetIDs, err
			}
			for _, p := range pets {
				if p == nil {
					continue
				}
				grantedPetIDs = append(grantedPetIDs, p.ID)
				boundPet, bindErr := s.petService.BindPet(ctx, charID, p.ID)
				if bindErr != nil {
					boundPet = p
				}
				petsToGive = append(petsToGive, boundPet.ToDTO())
			}
			continue
		}

		if award.ItemID <= 0 || ledger == nil {
			continue
		}
		templateID := int(award.ItemID)
		rewardQuality := int(award.Q)
		var itemType pkgitem.ItemType
		var eqTpl *models.EquiptTemplateTemplate
		var itTpl *models.ItemTemplateTemplate
		if int(award.Type) == int(creature.TypeEquiptTemplate) {
			itemType = pkgitem.ItemTypeEquipment
			eqTpl = s.gameDataManager.GetEquipment(templateID)
			if eqTpl == nil {
				continue
			}
		} else {
			itemType = pkgitem.ItemTypeConsumable
			itTpl = s.gameDataManager.GetItem(templateID)
			if itTpl == nil {
				continue
			}
		}
		rewardColorCode := 0
		if itemType == pkgitem.ItemTypeEquipment {
			rewardColorCode = pkgitem.QuestRewardEquipmentColorCodeFromQuality(rewardQuality)
		}
		addedItem, err := ledger.Give(ctx, item.BagGrant{
			TemplateID: templateID,
			ItemType:   itemType,
			Count:      int(award.Num),
			IsBound:    true,
			ColorCode:  rewardColorCode,
		})
		if err != nil {
			rollbackItems()
			return nil, grantedPetIDs, err
		}
		if addedItem == nil {
			continue
		}
		if itemType == pkgitem.ItemTypeEquipment && rewardQuality > 0 {
			if updatedItem, updateErr := s.itemService.UpdateQuestRewardEquipmentQuality(ctx, addedItem.ID, rewardQuality); updateErr == nil {
				addedItem = updatedItem
			}
		}
		if itemType == pkgitem.ItemTypeEquipment {
			if updatedItem, updateErr := s.itemService.AssignRandomEquipmentElement(ctx, addedItem.ID); updateErr == nil {
				addedItem = updatedItem
			}
		}
		itemsToGive = append(itemsToGive, s.itemService.BuildClientItemDTO(addedItem))

		itemName := ""
		itemKind := 0
		itemTableType := 29
		notifyQ := int(award.Num)
		notifyColor := pkgitem.PopupNoticeColor(itemType, addedItem.ColorCode)
		if itemType == pkgitem.ItemTypeEquipment {
			itemTableType = 19
			if rewardQuality > 0 {
				itemName = pkgitem.FormatEquipmentDisplayNameFromQualityForKind(eqTpl.Name, rewardQuality, int(eqTpl.Kind))
				notifyQ = rewardQuality
			} else {
				itemName = pkgitem.FormatEquipmentDisplayNameForKind(eqTpl.Name, addedItem.ColorCode, int(eqTpl.Kind))
			}
			itemKind = int(eqTpl.Kind)
		} else {
			itemName = itTpl.Name
			itemKind = int(itTpl.Kind)
		}
		notifiedItems = append(notifiedItems, map[string]interface{}{
			"i":  templateID,
			"q":  notifyQ,
			"s":  "",
			"c":  notifyColor,
			"t":  itemTableType,
			"n":  itemName,
			"tt": itemKind,
		})
	}

	leveledUp := false
	if totalExp > 0 {
		leveledUp = char.GainExperience(totalExp)
	}
	currencyChanges := make(map[string]int64)
	moneyAmount := totalMoney
	if moneyAmount == 0 && questTpl != nil && questTpl.MoneyNum > 0 {
		moneyAmount = int64(questTpl.MoneyNum)
	}
	if moneyAmount > 0 && questTpl != nil {
		mType := int(questTpl.MoneyType)
		switch mType {
		case 1:
			char.MoneyBind += moneyAmount
			currencyChanges["moneyBind"] += moneyAmount
		case 2:
			char.Money += moneyAmount
			currencyChanges["money"] += moneyAmount
		case 3:
			char.GoldBind += moneyAmount
			currencyChanges["goldBind"] += moneyAmount
		case 4:
			char.Gold += moneyAmount
			currencyChanges["gold"] += moneyAmount
		default:
			if err := s.addCurrency(char, mType, int(moneyAmount)); err != nil {
				char.MoneyBind += moneyAmount
				currencyChanges["moneyBind"] += moneyAmount
			}
		}
	}

	oldClassRank := char.ClassRank
	char.QuestN++
	if targetRank, ok := classRankFromPromotionQuest(questTpl); ok && char.ClassRank < targetRank {
		if targetRank > classRankMax {
			targetRank = classRankMax
		}
		char.ClassRank = targetRank
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		rollbackItems()
		return nil, grantedPetIDs, err
	}

	var activePetReward map[string]interface{}
	activePetLeveledUp := false
	if totalExp > 0 && s.petService != nil {
		if activePet, err := s.petService.GetActivePet(ctx, charID); err == nil && activePet != nil {
			if updatedPet, petLeveledUp, err := s.petService.GainExperience(ctx, charID, activePet.ID, totalExp); err == nil && updatedPet != nil {
				activePetReward = updatedPet.ToDTO()
				activePetLeveledUp = petLeveledUp
			}
		}
	}

	rewards := map[string]interface{}{
		"exp":             totalExp,
		"money":           totalMoney,
		"currencyChanges": currencyChanges,
		"items":           itemsToGive,
		"notifiedItems":   notifiedItems,
		"pets":            petsToGive,
		"levelUp":         leveledUp,
		"oldLevel":        oldLevel,
		"newLevel":        char.Level,
		"char":            char,
		"questN":          char.QuestN,
	}
	if activePetReward != nil {
		rewards["activePet"] = activePetReward
		rewards["activePetLevelUp"] = activePetLeveledUp
	}
	if char.ClassRank != oldClassRank {
		rewards["classRankUp"] = char.ClassRank
	}
	return rewards, grantedPetIDs, nil
}
