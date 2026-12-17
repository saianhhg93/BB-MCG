// Equipment QiLing (getQiLingProp/updateQiLingProp) and ChongZhu (updateChongZhu) service logic.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/rand"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

const (
	QiLingStoneTID       = 5974
	QiLingStoneGoldPrice = 6
)

type QiLingResult struct {
	Equip     *domainitem.Item
	Props     map[string]interface{}
	Char      *character.Character
	Consumed  []MaterialDelta
	GoldSpent int64
}

type qiLingPoolEntry struct {
	PropID int
	MaxVal float64
	Dec    int
}

var qiLingPool = []qiLingPoolEntry{
	{1, 3000, 0},
	{4, 600, 0},
	{5, 600, 0},
	{6, 600, 0},
	{7, 600, 0},
	{11, 120, 0},
	{8, 20, 2},
	{9, 20, 2},
	{13, 10, 2},
	{14, 10, 2},
	{31, 10, 2},
	{32, 10, 2},
	{58, 10, 2},
	{61, 10, 2},
	{71, 20, 2},
	{72, 10, 2},
	{59, 0.05, 4},
	{60, 0.05, 4},
	{62, 0.05, 4},
	{63, 0.05, 4},
}

func (s *Service) GetQiLingProp(ctx context.Context, charID, equipID int64) (map[string]interface{}, error) {
	if s.itemRepo == nil {
		return nil, nil
	}
	equip, err := s.GetItemByID(ctx, charID, equipID)
	if err != nil || equip == nil {
		return nil, err
	}
	rawFlag2, ok := equip.Properties["flag2"].(string)
	if !ok || rawFlag2 == "" {
		return nil, nil
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(rawFlag2), &parsed); err != nil || len(parsed) == 0 {
		return nil, nil
	}
	return parsed, nil
}

func (s *Service) UpdateQiLingProp(ctx context.Context, charID, equipID int64, autoBuy bool) (*QiLingResult, error) {
	return s.rollQiLingSlots(ctx, charID, equipID, [3]bool{}, false, autoBuy)
}

func (s *Service) UpdateChongZhu(ctx context.Context, charID, equipID int64, locks [3]bool, autoBuy bool) (*QiLingResult, error) {
	return s.rollQiLingSlots(ctx, charID, equipID, locks, true, autoBuy)
}

func (s *Service) rollQiLingSlots(ctx context.Context, charID, equipID int64, locks [3]bool, requireExisting, autoBuy bool) (*QiLingResult, error) {
	if s.itemRepo == nil || s.charRepo == nil {
		return nil, errors.New("item service dependencies not initialized")
	}
	equip, err := s.GetItemByID(ctx, charID, equipID)
	if err != nil || equip == nil || equip.ItemType != domainitem.ItemTypeEquipment {
		return nil, errors.New("equipment not found")
	}
	tpl := s.GetEquipmentTemplate(equip.TemplateID)
	if tpl == nil || int(tpl.ReqLevel) <= 150 || int(tpl.Kind) < 1 || int(tpl.Kind) > 4 {
		return nil, errors.New("equipment not eligible for qiling")
	}

	existing, _ := s.GetQiLingProp(ctx, charID, equipID)
	if requireExisting && len(existing) == 0 {
		return nil, errors.New("equipment has no qiling attributes")
	}

	stoneCost := 4
	if requireExisting {
		lockedCount := 0
		for _, l := range locks {
			if l {
				lockedCount++
			}
		}
		stoneCost = 6 + lockedCount*5
	}

	avail, stones := s.findMaterialsByTID(ctx, charID, QiLingStoneTID, 0)
	missing := stoneCost - avail
	if missing > 0 && !autoBuy {
		return nil, errors.New("insufficient qiling stones")
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.New("character not found")
	}
	goldCost := int64(0)
	if missing > 0 {
		goldCost = int64(missing) * QiLingStoneGoldPrice
		if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, goldCost); err != nil {
			return nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	}

	consumed, _, err := s.consumeMaterialPool(ctx, charID, stones, minInt(stoneCost, avail), 0)
	if err != nil {
		return nil, err
	}

	nextProps := buildRolledQiLingProps(existing, locks)
	rawFlag2, _ := json.Marshal(nextProps)
	if equip.Properties == nil {
		equip.Properties = make(map[string]interface{})
	}
	equip.Properties["flag2"] = string(rawFlag2)
	if err := s.itemRepo.Update(ctx, equip); err != nil {
		return nil, err
	}

	return &QiLingResult{
		Equip:     equip,
		Props:     nextProps,
		Char:      char,
		Consumed:  consumed,
		GoldSpent: goldCost,
	}, nil
}

func buildRolledQiLingProps(existing map[string]interface{}, locks [3]bool) map[string]interface{} {
	out := make(map[string]interface{}, 3)
	usedProps := make(map[int]bool, 3)
	keys := [3]string{"0", "1", "2"}
	for i, k := range keys {
		if locks[i] && existing != nil {
			if slot, ok := existing[k].(map[string]interface{}); ok {
				t := equipPropertyInt(slot, "t")
				if t > 0 {
					usedProps[t] = true
				}
				out[k] = slot
			}
		}
	}
	perm := rand.Perm(len(qiLingPool))
	pIdx := 0
	for i, k := range keys {
		if _, set := out[k]; set {
			continue
		}
		var chosen qiLingPoolEntry
		for pIdx < len(perm) {
			cand := qiLingPool[perm[pIdx]]
			pIdx++
			if !usedProps[cand.PropID] {
				chosen = cand
				usedProps[cand.PropID] = true
				break
			}
		}
		if chosen.PropID == 0 {
			chosen = qiLingPool[i%len(qiLingPool)]
		}
		minV := chosen.MaxVal / 10.0
		val := minV + rand.Float64()*(chosen.MaxVal-minV)
		factor := math.Pow10(chosen.Dec)
		val = math.Round(val*factor) / factor
		out[k] = map[string]interface{}{
			"t":   chosen.PropID,
			"v":   val,
			"max": chosen.MaxVal,
		}
	}
	return out
}
