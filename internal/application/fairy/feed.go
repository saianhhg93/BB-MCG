// Cho ăn: fairyRaise (Độ no, one crafting material a time) and addFairyExp (Exp, Quả Tinh Linh).
//
// The Độ no tab takes the crafting materials, item types 601 to 605 (itemLimit in FairyItemCanvas.as, the same list in
// H5); any other item is answered with code "item" and is not used up. One material gives one point of satiety.
//
// addFairyExp(fairyId, slotIds, amount) eats `amount` fruits in total. Flash lists every stack it may take them from,
// bound stacks first, so the next stack is only opened when the one before is empty. Each fruit uses one daily feed.
// The answer's num is the number of fruits eaten for addFairyExp, but the number left in the stack for fairyRaise.
package fairy

import (
	"context"

	domainfairy "mcgame-server/internal/domain/fairy"
	domainitem "mcgame-server/internal/domain/item"
)

const (
	raiseSatietyGain = 100
	satietyMax       = domainfairy.MaxSatiety

	materialTypeFirst = 601
	materialTypeLast  = 605
)

type RaiseResult struct {
	F       bool
	Num     int
	Code    string
	Fairy   *Fairy
	Changed []*domainitem.Item
}

type AddExpResult struct {
	F       bool
	Num     int
	En      int
	Code    string
	Fairy   *Fairy
	Changed []*domainitem.Item
}

func (s *Service) isMaterial(templateID int) bool {
	if s.gameData == nil {
		return false
	}
	tpl := s.gameData.GetItem(templateID)
	return tpl != nil && int(tpl.Type) >= materialTypeFirst && int(tpl.Type) <= materialTypeLast
}

func (s *Service) bagItem(ctx context.Context, charID, itemID int64) *domainitem.Item {
	item, err := s.items.GetItemByID(ctx, charID, itemID)
	if err != nil || item == nil || item.SlotType != domainitem.SlotTypeBag {
		return nil
	}
	return item
}

func (s *Service) Raise(ctx context.Context, charID, fairyID, itemSlotID int64, qty int) (*RaiseResult, error) {
	defer s.lock(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return &RaiseResult{Code: "item"}, ErrFairyMissing
	}
	if f.Doh >= satietyMax {
		return &RaiseResult{Code: "full"}, ErrSatietyFull
	}
	item := s.bagItem(ctx, charID, itemSlotID)
	if item == nil || !s.isMaterial(item.TemplateID) {
		return &RaiseResult{Code: "item"}, ErrItemNotFound
	}
	needed := (satietyMax - f.Doh + raiseSatietyGain - 1) / raiseSatietyGain
	qty = clampInt(qty, 1, needed)
	if item.StackCount < qty {
		return &RaiseResult{Code: "num"}, ErrItemNotFound
	}
	rest, _, err := s.items.ConsumeItemStackByID(ctx, charID, itemSlotID, qty)
	if err != nil {
		return &RaiseResult{Code: "num"}, err
	}
	f.Doh = domainfairy.NormalizeSatiety(f.Doh + raiseSatietyGain*qty)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &RaiseResult{F: true, Num: stackCount(rest), Fairy: f, Changed: []*domainitem.Item{rest}}, nil
}

func (s *Service) AddExp(ctx context.Context, charID, fairyID int64, slotIDs []int64, qty int) (*AddExpResult, error) {
	defer s.lock(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return &AddExpResult{Code: "item"}, ErrFairyMissing
	}
	s.refreshDaily(f)
	if domainfairy.Level(f.Exp) >= FairyMaxLevel {
		return &AddExpResult{Code: "max"}, ErrMaxLevel
	}
	if f.En <= 0 {
		return &AddExpResult{Code: "out"}, ErrNoFeeds
	}

	result := &AddExpResult{Fairy: f}
	wanted := min(max(qty, 1), f.En)
	for _, slotID := range slotIDs {
		if result.Num >= wanted || domainfairy.Level(f.Exp) >= FairyMaxLevel {
			break
		}
		item := s.bagItem(ctx, charID, slotID)
		if item == nil || !isExpFruit(item.TemplateID) || item.StackCount <= 0 {
			continue
		}
		take := min(item.StackCount, wanted-result.Num)
		gain := fruitExpForTemplate(item.TemplateID)
		if left := FairyLevelExp[len(FairyLevelExp)-1] - f.Exp; gain*int64(take) > left {
			take = int((left + gain - 1) / gain)
		}
		rest, _, err := s.items.ConsumeItemStackByID(ctx, charID, slotID, take)
		if err != nil {
			continue
		}
		f.Exp = domainfairy.NormalizeExp(f.Exp + gain*int64(take))
		f.En -= take
		result.Num += take
		result.Changed = append(result.Changed, rest)
	}
	if result.Num == 0 {
		return &AddExpResult{Code: "item"}, ErrItemNotFound
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	result.F, result.En = true, f.En
	return result, nil
}

func stackCount(item *domainitem.Item) int {
	if item == nil {
		return 0
	}
	return max(item.StackCount, 0)
}

func clampInt(v, lo, hi int) int {
	return min(max(v, lo), hi)
}
