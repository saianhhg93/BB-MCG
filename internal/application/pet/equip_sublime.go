// Pet equipment Sublimation (sublimePetEquip/onValidateSublimePet) and Restrain (restrainPetEquip/onValidateRestrainPet).
package pet

import (
	"context"
	"encoding/json"
	"math/rand"
	"sort"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	petSublimeDustTID  = 4841
	petRestrainDustTID = 4842
	petSublimeGoldUnit = int64(5)
	petSublimeMax      = 50
)

type PetSublimeResult struct {
	NeedConfirmGold int64
	ItemID          int64
	FlagStr         string
	DustRemaining   *int
	DustItemID      int64
	DustDeleted     bool
	Char            *character.Character
	GoldSpent       int64
}

func isPetAttackEquipPos(pos int) bool {
	switch pos {
	case 50, 51, 52, 56:
		return true
	default:
		return false
	}
}

func parsePetFlagMap(raw interface{}) map[string]interface{} {
	out := make(map[string]interface{})
	str, ok := raw.(string)
	if !ok || str == "" {
		return out
	}
	_ = json.Unmarshal([]byte(str), &out)
	return out
}

func (s *Service) findPetDustPool(ctx context.Context, charID int64, tid int, preferID int64) (int, []*domainitem.Item) {
	if s.itemService == nil {
		return 0, nil
	}
	items, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return 0, nil
	}
	total := 0
	var matched []*domainitem.Item
	for _, it := range items {
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == tid && it.StackCount > 0 {
			total += it.StackCount
			matched = append(matched, it)
		}
	}
	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].ID == preferID {
			return true
		}
		if matched[j].ID == preferID {
			return false
		}
		return matched[i].SlotIndex < matched[j].SlotIndex
	})
	return total, matched
}

func (s *Service) SublimePetEquip(ctx context.Context, charID, equID, dustID int64, autoBuy bool) (*PetSublimeResult, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) || !equ.IsBound || petEquDisplayColor(equ) < 3 {
		return nil, pkgerrors.ErrInvalidInput
	}

	flagMap := parsePetFlagMap(equ.Properties["flag"])
	curID := petEquipPropInt(flagMap, "sublimeId")
	curAdd := petEquipPropInt(flagMap, "sublimeAdd")
	curElem := petEquipPropInt(flagMap, "sublimeElement")
	if curID >= petSublimeMax {
		return nil, pkgerrors.ErrInvalidInput
	}
	nextTier := s.gameDataManager.GetSublimationPet(curID + 1)
	if nextTier == nil {
		return nil, pkgerrors.ErrNotFound
	}

	needDust := int(nextTier.ItemNum2)
	if isPetAttackEquipPos(int(tpl.Position)) {
		needDust = int(nextTier.ItemNum1)
	}
	if needDust <= 0 {
		needDust = 1
	}

	availDust, dustItems := s.findPetDustPool(ctx, charID, petSublimeDustTID, dustID)
	missing := needDust - availDust
	if missing > 0 && !autoBuy {
		return &PetSublimeResult{NeedConfirmGold: int64(missing) * petSublimeGoldUnit}, nil
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}
	var goldSpent int64
	if missing > 0 {
		goldSpent = int64(missing) * petSublimeGoldUnit
		if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, goldSpent); err != nil {
			return nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	}

	var remPtr *int
	var usedID int64
	var dustDeleted bool
	if availDust > 0 && len(dustItems) > 0 && s.itemService != nil {
		left := needDust
		if left > availDust {
			left = availDust
		}
		for _, it := range dustItems {
			if left <= 0 {
				break
			}
			take := left
			if it.StackCount < take {
				take = it.StackCount
			}
			updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, take)
			if consErr != nil {
				return nil, consErr
			}
			rem := 0
			if !deleted && updated != nil {
				rem = updated.StackCount
			}
			if dustID <= 0 || it.ID == dustID || usedID == 0 {
				usedID = it.ID
				dustDeleted = deleted
				r := rem
				remPtr = &r
			}
			left -= take
		}
	}

	chance := int(nextTier.Rate) + curAdd*5
	if rand.Intn(100) < chance {
		flagMap["sublimeId"] = curID + 1
		flagMap["sublimeAdd"] = 0
		if curElem <= 0 {
			flagMap["sublimeElement"] = 1
		}
	} else {
		flagMap["sublimeAdd"] = curAdd + 1
	}
	rawFlag, _ := json.Marshal(flagMap)
	flagStr := string(rawFlag)
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	equ.Properties["flag"] = flagStr
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return nil, err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}

	return &PetSublimeResult{
		ItemID:        equ.ID,
		FlagStr:       flagStr,
		DustRemaining: remPtr,
		DustItemID:    usedID,
		DustDeleted:   dustDeleted,
		Char:          char,
		GoldSpent:     goldSpent,
	}, nil
}

func (s *Service) addPetSublimationBonus(bonuses *domainpet.EquipmentStatBonuses, item *domainitem.Item, template *models.EquiptTemplateTemplate) {
	if bonuses == nil || item == nil || template == nil || s.gameDataManager == nil {
		return
	}
	flagMap := parsePetFlagMap(item.Properties["flag"])
	subID := petEquipPropInt(flagMap, "sublimeId")
	if subID <= 0 {
		return
	}
	tier := s.gameDataManager.GetSublimationPet(subID)
	if tier == nil {
		return
	}
	if isPetAttackEquipPos(int(template.Position)) {
		addPetEquipmentPropBonus(bonuses, int(tier.Prop1), int(tier.PropNum1))
		addPetEquipmentPropBonus(bonuses, int(tier.Prop2), int(tier.PropNum2))
		return
	}
	addPetEquipmentPropBonus(bonuses, int(tier.Prop3), int(tier.PropNum3))
	addPetEquipmentPropBonus(bonuses, int(tier.Prop4), int(tier.PropNum4))
}

func (s *Service) RestrainPetEquip(ctx context.Context, charID, equID, dustID int64, element int, autoBuy bool) (*PetSublimeResult, error) {
	if element < 1 || element > 6 || s.itemRepo == nil || s.charRepo == nil {
		return nil, pkgerrors.ErrInvalidInput
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return nil, pkgerrors.ErrItemNotFound
	}
	flagMap := parsePetFlagMap(equ.Properties["flag"])
	if petEquipPropInt(flagMap, "sublimeId") <= 0 || petEquipPropInt(flagMap, "sublimeElement") == element {
		return nil, pkgerrors.ErrInvalidInput
	}

	availDust, dustItems := s.findPetDustPool(ctx, charID, petRestrainDustTID, dustID)
	if availDust < 1 && !autoBuy {
		return &PetSublimeResult{NeedConfirmGold: petSublimeGoldUnit}, nil
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}
	var goldSpent int64
	var remPtr *int
	var usedID int64
	var dustDeleted bool

	if availDust < 1 {
		goldSpent = petSublimeGoldUnit
		if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, goldSpent); err != nil {
			return nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	} else if len(dustItems) > 0 && s.itemService != nil {
		target := dustItems[0]
		updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, target.ID, 1)
		if consErr != nil {
			return nil, consErr
		}
		rem := 0
		if !deleted && updated != nil {
			rem = updated.StackCount
		}
		usedID = target.ID
		dustDeleted = deleted
		remPtr = &rem
	}

	flagMap["sublimeElement"] = element
	rawFlag, _ := json.Marshal(flagMap)
	flagStr := string(rawFlag)
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	equ.Properties["flag"] = flagStr
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return nil, err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}

	return &PetSublimeResult{
		ItemID:        equ.ID,
		FlagStr:       flagStr,
		DustRemaining: remPtr,
		DustItemID:    usedID,
		DustDeleted:   dustDeleted,
		Char:          char,
		GoldSpent:     goldSpent,
	}, nil
}

func (s *Service) SurePetEquModPre(ctx context.Context, charID int64, decision int) (map[string]interface{}, *domainitem.Item, error) {
	s.pendingEquipMu.Lock()
	pending := s.pendingPreRolls[charID]
	delete(s.pendingPreRolls, charID)
	s.pendingEquipMu.Unlock()

	if decision != 1 || pending == nil {
		return map[string]interface{}{"f": ""}, nil, nil
	}
	equ, err := s.itemRepo.FindByID(ctx, pending.EquipID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return map[string]interface{}{"f": ""}, nil, pkgerrors.ErrItemNotFound
	}
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	for k, v := range pending.NewProps {
		equ.Properties[k] = v
	}
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return map[string]interface{}{"f": ""}, nil, err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}
	dto := s.itemService.BuildClientItemDTO(equ)
	return map[string]interface{}{
		"f": "sure",
		"n": dto,
	}, equ, nil
}
