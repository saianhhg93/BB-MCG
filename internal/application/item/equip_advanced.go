// Equipment Sublimation (sublimeEquip/onValidateSublime) and Restrain (restrainEquip/onValidateRestrain) service logic.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"sort"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

const (
	SublimeDustTID        = 4841
	RestrainDustTID       = 4842
	SublimeDustGoldPrice  = 5
	RestrainDustGoldPrice = 5
	MaxSublimeLevel       = 50
)

type MaterialDelta struct {
	Item      *domainitem.Item
	Deleted   bool
	Remaining int
}

type SublimeResult struct {
	Equip         *domainitem.Item
	FlagStr       string
	DustRemaining *int
	NeedConfirm   int64
	Char          *character.Character
	Consumed      []MaterialDelta
	GoldSpent     int64
}

func (s *Service) SublimeEquip(ctx context.Context, charID, equipID, dustID int64, autoBuy bool) (*SublimeResult, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataRec == nil {
		return nil, errors.New("item service dependencies not initialized")
	}
	equip, err := s.GetItemByID(ctx, charID, equipID)
	if err != nil || equip == nil || equip.ItemType != domainitem.ItemTypeEquipment {
		return nil, errors.New("equipment not found")
	}
	tpl := s.GetEquipmentTemplate(equip.TemplateID)
	if tpl == nil || int(tpl.ReqLevel) < 50 {
		return nil, errors.New("equipment not eligible for sublimation")
	}
	flagMap := parseFlagStringMap(equip.Properties["flag"])
	curID := equipPropertyInt(flagMap, "sublimeId")
	curAdd := equipPropertyInt(flagMap, "sublimeAdd")
	curElem := equipPropertyInt(flagMap, "sublimeElement")
	if curID >= MaxSublimeLevel {
		return nil, errors.New("sublimation already at max level")
	}
	nextTier := s.gameDataRec.GetSublimation(curID + 1)
	if nextTier == nil {
		return nil, errors.New("sublimation tier not found")
	}
	needDust := int(nextTier.ItemNum2)
	if isAttackEquipPosition(int(tpl.Position)) {
		needDust = int(nextTier.ItemNum1)
	}
	if needDust <= 0 {
		needDust = 1
	}

	availDust, dustItems := s.findMaterialsByTID(ctx, charID, SublimeDustTID, dustID)
	missing := needDust - availDust
	if missing > 0 && !autoBuy {
		return &SublimeResult{NeedConfirm: int64(missing) * SublimeDustGoldPrice}, nil
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.New("character not found")
	}
	goldCost := int64(0)
	if missing > 0 {
		goldCost = int64(missing) * SublimeDustGoldPrice
		if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, goldCost); err != nil {
			return nil, err
		}
	}

	consumed, remainingFirst, err := s.consumeMaterialPool(ctx, charID, dustItems, minInt(needDust, availDust), dustID)
	if err != nil {
		return nil, err
	}
	if goldCost > 0 {
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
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
	if equip.Properties == nil {
		equip.Properties = make(map[string]interface{})
	}
	equip.Properties["flag"] = flagStr
	if err := s.itemRepo.Update(ctx, equip); err != nil {
		return nil, err
	}

	return &SublimeResult{
		Equip:         equip,
		FlagStr:       flagStr,
		DustRemaining: remainingFirst,
		Char:          char,
		Consumed:      consumed,
		GoldSpent:     goldCost,
	}, nil
}

func (s *Service) RestrainEquip(ctx context.Context, charID, equipID, dustID int64, element int, autoBuy bool) (*SublimeResult, error) {
	if element < 1 || element > 6 {
		return nil, errors.New("invalid element")
	}
	if s.itemRepo == nil || s.charRepo == nil {
		return nil, errors.New("item service dependencies not initialized")
	}
	equip, err := s.GetItemByID(ctx, charID, equipID)
	if err != nil || equip == nil || equip.ItemType != domainitem.ItemTypeEquipment {
		return nil, errors.New("equipment not found")
	}
	flagMap := parseFlagStringMap(equip.Properties["flag"])
	if equipPropertyInt(flagMap, "sublimeId") <= 0 || equipPropertyInt(flagMap, "sublimeElement") == element {
		return nil, errors.New("equipment cannot change restrain element")
	}

	availDust, dustItems := s.findMaterialsByTID(ctx, charID, RestrainDustTID, dustID)
	if availDust < 1 && !autoBuy {
		return &SublimeResult{NeedConfirm: RestrainDustGoldPrice}, nil
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.New("character not found")
	}
	goldCost := int64(0)
	if availDust < 1 {
		goldCost = RestrainDustGoldPrice
		if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, goldCost); err != nil {
			return nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	}

	consumed, remainingFirst, err := s.consumeMaterialPool(ctx, charID, dustItems, minInt(1, availDust), dustID)
	if err != nil {
		return nil, err
	}

	flagMap["sublimeElement"] = element
	rawFlag, _ := json.Marshal(flagMap)
	flagStr := string(rawFlag)
	if equip.Properties == nil {
		equip.Properties = make(map[string]interface{})
	}
	equip.Properties["flag"] = flagStr
	if err := s.itemRepo.Update(ctx, equip); err != nil {
		return nil, err
	}

	return &SublimeResult{
		Equip:         equip,
		FlagStr:       flagStr,
		DustRemaining: remainingFirst,
		Char:          char,
		Consumed:      consumed,
		GoldSpent:     goldCost,
	}, nil
}

func parseFlagStringMap(raw interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	str, ok := raw.(string)
	if !ok || str == "" {
		return out
	}
	_ = json.Unmarshal([]byte(str), &out)
	return out
}

func (s *Service) findMaterialsByTID(ctx context.Context, charID int64, tid int, preferID int64) (int, []*domainitem.Item) {
	items, err := s.GetAllItems(ctx, charID)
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

func (s *Service) consumeMaterialPool(ctx context.Context, charID int64, pool []*domainitem.Item, need int, preferID int64) ([]MaterialDelta, *int, error) {
	left := need
	var deltas []MaterialDelta
	var preferRem *int
	for _, it := range pool {
		if left <= 0 {
			break
		}
		take := minInt(left, it.StackCount)
		updated, deleted, err := s.ConsumeItemStackByID(ctx, charID, it.ID, take)
		if err != nil {
			return nil, nil, err
		}
		rem := 0
		if !deleted && updated != nil {
			rem = updated.StackCount
		}
		if it.ID == preferID {
			v := rem
			preferRem = &v
		}
		deltas = append(deltas, MaterialDelta{Item: it, Deleted: deleted, Remaining: rem})
		left -= take
	}
	return deltas, preferRem, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
