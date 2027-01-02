// Equipment QiLing (getQiLingProp/updateQiLingProp) and ChongZhu (updateChongZhu) service logic.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/rand"

	domainitem "mcgame-server/internal/domain/item"
)

const (
	QiLingStoneTID       = 5974
	QiLingStoneGoldPrice = 6
)

type QiLingResult struct {
	Equip  *domainitem.Item
	Props  map[string]interface{}
	Ledger *Ledger
	Wallet map[string]interface{}
}

type qiLingPoolEntry struct {
	PropID int
	MaxVal float64
	Dec    int
}

var qiLingPropSpecs = map[int]qiLingPoolEntry{
	1:  {1, 3000, 0},
	4:  {4, 600, 0},
	5:  {5, 600, 0},
	6:  {6, 600, 0},
	7:  {7, 600, 0},
	11: {11, 120, 0},
	8:  {8, 20, 2},
	9:  {9, 20, 2},
	13: {13, 10, 2},
	14: {14, 10, 2},
	31: {31, 10, 2},
	32: {32, 10, 2},
	58: {58, 10, 2},
	61: {61, 10, 2},
	71: {71, 20, 2},
	72: {72, 10, 2},
	59: {59, 0.05, 4},
	60: {60, 0.05, 4},
	62: {62, 0.05, 4},
	63: {63, 0.05, 4},
}

var qiLingGroupProps = map[int][]int{
	0: {32, 71, 62, 63, 1, 58, 9, 6, 7},
	1: {62, 63, 11, 72, 59, 60, 31, 9, 6, 7},
	2: {32, 13, 4, 5, 72, 58, 6, 7},
	3: {14, 32, 4, 5, 8, 59, 60, 6, 7},
	4: {14, 32, 4, 5, 8, 58, 61, 31, 6, 7},
	5: {71, 13, 11, 1, 58, 61, 6, 7},
}

func qiLingGroupIndex(kind, equipType int) int {
	if kind == 1 || kind == 2 {
		return 0
	}
	if kind == 3 {
		switch equipType {
		case 300, 301:
			return 3
		case 302, 303:
			return 4
		case 304, 305:
			return 5
		}
		return -1
	}
	if kind == 4 {
		switch equipType {
		case 400, 401:
			return 1
		case 402, 403:
			return 2
		}
		return -1
	}
	return -1
}

func qiLingPoolForGroup(group int) []qiLingPoolEntry {
	propIDs, ok := qiLingGroupProps[group]
	if !ok {
		return nil
	}
	pool := make([]qiLingPoolEntry, 0, len(propIDs))
	for _, propID := range propIDs {
		if spec, exists := qiLingPropSpecs[propID]; exists {
			pool = append(pool, spec)
		}
	}
	return pool
}

func cloneQiLingSlot(src map[string]interface{}) map[string]interface{} {
	cp := make(map[string]interface{}, len(src))
	for k, v := range src {
		cp[k] = v
	}
	return cp
}

func isValidQiLingProps(parsed map[string]interface{}) bool {
	if len(parsed) == 0 {
		return false
	}
	keys := [3]string{"0", "1", "2"}
	for _, k := range keys {
		slot, ok := parsed[k].(map[string]interface{})
		if !ok || slot == nil {
			return false
		}
		if equipPropertyInt(slot, "t") <= 0 {
			return false
		}
		if _, okV := floatFromAny(slot["v"]); !okV {
			return false
		}
		maxV, okM := floatFromAny(slot["max"])
		if !okM || maxV <= 0 {
			return false
		}
	}
	return true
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
	if err := json.Unmarshal([]byte(rawFlag2), &parsed); err != nil || !isValidQiLingProps(parsed) {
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
	bench, err := s.OpenBench(ctx, charID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	equip, err := bench.Gear(ctx, equipID)
	if err != nil {
		return nil, errors.New("equipment not found")
	}
	tpl := s.GetEquipmentTemplate(equip.TemplateID)
	if tpl == nil || int(tpl.ReqLevel) <= 150 {
		return nil, errors.New("equipment not eligible for qiling")
	}
	group := qiLingGroupIndex(int(tpl.Kind), int(tpl.Type))
	if group < 0 {
		return nil, errors.New("equipment not eligible for qiling")
	}
	pool := qiLingPoolForGroup(group)
	if len(pool) < 3 {
		return nil, errors.New("qiling group pool unavailable")
	}
	if requireExisting && locks[0] && locks[1] && locks[2] {
		return nil, errors.New("cannot lock all three qiling attributes")
	}

	existing, _ := s.GetQiLingProp(ctx, charID, equipID)
	if requireExisting && len(existing) == 0 {
		return nil, errors.New("equipment has no qiling attributes")
	}

	next, err := buildRolledQiLingProps(pool, existing, locks)
	if err != nil {
		return nil, err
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

	res := &QiLingResult{Ledger: bench.Ledger}
	have, stacks, err := bench.Stock(ctx, QiLingStoneTID, 0)
	if err != nil {
		return nil, err
	}
	missing := max(stoneCost-have, 0)
	if missing > 0 && !autoBuy {
		return nil, errors.New("insufficient qiling stones")
	}
	if err := bench.PayUnboundGold(ctx, int64(missing)*QiLingStoneGoldPrice); err != nil {
		return nil, bench.Cancel(ctx, err)
	}
	if err := bench.TakeStacks(ctx, stacks, min(stoneCost, have)); err != nil {
		return res, bench.Cancel(ctx, err)
	}
	raw, err := json.Marshal(next)
	if err == nil {
		if equip.Properties == nil {
			equip.Properties = make(map[string]interface{})
		}
		equip.Properties["flag2"] = string(raw)
		err = bench.Save(ctx, equip)
	}
	if err != nil {
		return res, bench.Cancel(ctx, err)
	}
	res.Equip, res.Props, res.Wallet = equip, next, bench.Wallet()
	return res, nil
}

func buildRolledQiLingProps(pool []qiLingPoolEntry, existing map[string]interface{}, locks [3]bool) (map[string]interface{}, error) {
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
				out[k] = cloneQiLingSlot(slot)
			}
		}
	}
	perm := rand.Perm(len(pool))
	pIdx := 0
	for _, k := range keys {
		if _, set := out[k]; set {
			continue
		}
		var chosen qiLingPoolEntry
		for pIdx < len(perm) {
			cand := pool[perm[pIdx]]
			pIdx++
			if !usedProps[cand.PropID] {
				chosen = cand
				usedProps[cand.PropID] = true
				break
			}
		}
		if chosen.PropID == 0 {
			return nil, errors.New("insufficient distinct qiling attributes in group pool")
		}
		minV := chosen.MaxVal / 10.0
		val := minV + rand.Float64()*(chosen.MaxVal-minV)
		factor := math.Pow10(chosen.Dec)
		val = math.Round(val*factor) / factor
		if val < minV {
			val = minV
		}
		if val > chosen.MaxVal {
			val = chosen.MaxVal
		}
		out[k] = map[string]interface{}{
			"t":   chosen.PropID,
			"v":   val,
			"max": chosen.MaxVal,
		}
	}
	return out, nil
}
