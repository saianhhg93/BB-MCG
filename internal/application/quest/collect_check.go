package quest

import (
	"context"

	"mcgame-server/internal/domain/quest"
)

func CollectObjectiveColorFilter(obj *quest.Objective) int {
	return collectObjectiveColorFilter(obj)
}

func HasCollectObjective(qp *quest.QuestProgress) bool {
	if qp == nil {
		return false
	}
	for _, obj := range qp.Objectives {
		if obj.Type == quest.ObjectiveCollectItem {
			return true
		}
	}
	return false
}

func (s *Service) EvaluateQuestCompleteInMemory(ctx context.Context, qp *quest.QuestProgress) bool {
	if qp == nil || qp.Status != quest.QuestStatusActive {
		return false
	}
	if len(qp.Objectives) == 0 {
		return true
	}
	type itemKey struct {
		templateID int
		tableType  int
		colorCode  int
	}
	itemCounts := make(map[itemKey]int)
	for i := range qp.Objectives {
		obj := &qp.Objectives[i]
		switch obj.Type {
		case quest.ObjectiveCollectItem:
			if s.itemService == nil {
				if obj.Current < obj.Required {
					return false
				}
				continue
			}
			key := itemKey{
				templateID: obj.Target,
				tableType:  obj.ItemTableType,
				colorCode:  collectObjectiveColorFilter(obj),
			}
			count, ok := itemCounts[key]
			if !ok {
				current, err := s.itemService.CountCarriedItemsByTemplate(ctx, qp.CharacterID, key.templateID, key.tableType, key.colorCode)
				if err != nil {
					return false
				}
				count = current
				itemCounts[key] = count
			}
			if count < obj.Required {
				return false
			}
		case quest.ObjectiveSubmitPet:
			if s.petService == nil {
				if obj.Current < obj.Required {
					return false
				}
				continue
			}
			pets, err := s.petService.GetPetList(ctx, qp.CharacterID)
			if err != nil {
				return false
			}
			if s.countQualifyingPets(pets, obj) < obj.Required {
				return false
			}
		default:
			if obj.Current < obj.Required {
				return false
			}
		}
	}
	return true
}
