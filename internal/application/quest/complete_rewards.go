package quest

import (
	"context"
	"errors"

	appangel "mcgame-server/internal/application/angel"
	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/creature"
	pkgitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
)

func (s *Service) applySelectedRewardsWithLedger(ctx context.Context, ledger *item.Ledger, charID int64, questID int, completionCount int, awards []*models.QuestAwardTemplate) (map[string]interface{}, []int64, error) {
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
			roundIdx := completionCount
			if roundIdx > 9 {
				roundIdx = 9
			} else if roundIdx < 0 {
				roundIdx = 0
			}
			rewardLv := char.Level
			if rewardLv > 160 {
				rewardLv = 160
			}
			totalExp = predef.CalcClassQuestExp(rewardLv, roundIdx)
			totalMoney = predef.CalcClassQuestMoney(rewardLv, roundIdx)
		case predef.QuestTypeAngel:
			if reward, ok := appangel.CalcReward(questTpl.SubType, char.Level); ok {
				totalExp = reward.Exp
				totalMoney = reward.MoneyBind
			}
			if totalExp < 0 {
				totalExp = 0
			}
		default:
			totalExp = int64(questTpl.AwardExpRe)
		}
		if int(questTpl.Type) == predef.QuestTypeCallboard {
			color := s.GetCallBoardColorOrDefault(charID, int(questTpl.ID), 0)
			multiplier := predef.CallboardMultiplier(color)
			totalExp = int64(float64(totalExp) * multiplier)
			totalMoney = 0
		}
	}
	_ = completionCount

	itemsToGive := make([]map[string]interface{}, 0)
	notifiedItems := make([]map[string]interface{}, 0)
	petsToGive := make([]map[string]interface{}, 0)
	grantedPetIDs := make([]int64, 0)

	for _, award := range awards {
		if award == nil {
			continue
		}
		if int(award.Type) == 12 && s.petService != nil {
			pets, err := s.petService.ContractPetsWithQuality(ctx, charID, []int{int(award.ItemID)}, int(award.Q))
			if err != nil {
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
		if int(questTpl.Type) == predef.QuestTypeAngel {
			char.MoneyBind += moneyAmount
			currencyChanges["moneyBind"] += moneyAmount
		} else {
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
