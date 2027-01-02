package quest

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	pkgitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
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
			if strings.Contains(s.awardReqClass(a), token) {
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
		if len(pets)+incomingPets > char.PetMaxNum {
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

func (s *Service) takeCollectItemsWithLedger(ctx context.Context, ledger *item.Ledger, qp *quest.QuestProgress) ([]map[string]interface{}, error) {
	if s.itemService == nil || ledger == nil || qp == nil || showOnlyItemQuestIDs[qp.QuestID] {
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
	if len(requiredByKey) == 0 {
		return nil, nil
	}
	consumed := make([]map[string]interface{}, 0)
	for key, need := range requiredByKey {
		carried, err := s.itemService.FindCarriedItemsByTemplate(ctx, qp.CharacterID, key.templateID, key.tableType, key.colorCode)
		if err != nil {
			_ = ledger.Undo(ctx)
			return nil, wrapRollbackErr(err, ledger)
		}
		remaining := need
		for _, it := range carried {
			if remaining <= 0 || it == nil || it.StackCount <= 0 {
				continue
			}
			takeQty := it.StackCount
			if takeQty > remaining {
				takeQty = remaining
			}
			if err := ledger.Take(ctx, it.ID, takeQty); err != nil {
				_ = ledger.Undo(ctx)
				return nil, wrapRollbackErr(err, ledger)
			}
			left := it.StackCount - takeQty
			entry := map[string]interface{}{
				"deleted": left <= 0,
				"id":      it.ID,
				"sid":     it.CalculateSID(),
			}
			if left > 0 {
				clone := it.Clone()
				clone.StackCount = left
				entry["item"] = clone.ToDTO()
			}
			consumed = append(consumed, entry)
			remaining -= takeQty
		}
		if remaining > 0 {
			_ = ledger.Undo(ctx)
			return nil, wrapRollbackErr(&QuestRuleError{Message: MsgQuestNotReady, Err: pkgerrors.ErrInvalidInput}, ledger)
		}
	}
	return consumed, nil
}
