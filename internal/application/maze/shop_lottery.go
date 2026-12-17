// Maze shop offers, item purchase, lottery draw, and seat drop helpers.
package maze

import (
	"context"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) GetShopItems(_ context.Context) map[string]interface{} {
	return map[string]interface{}{
		"item1": map[string]interface{}{"itemId": 4724, "sid": 1, "goldBefore": 20, "goldAfter": 10},
		"item2": map[string]interface{}{"itemId": 4674, "sid": 2, "goldBefore": 30, "goldAfter": 15},
	}
}

func (s *Service) BuyShopItem(ctx context.Context, charID int64, sid, index int) (*domainchar.Character, int) {
	if (index != 1 && index != 2) || s.charRepo == nil || charID <= 0 {
		return nil, 0
	}
	cost := int64(10)
	tid := 4724
	if index == 2 || sid == 2 {
		cost = 15
		tid = 4674
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return char, 0
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return char, 0
	}
	if s.items != nil {
		_ = s.items.GrantItem(ctx, charID, tid, 1)
	}
	return char, index
}

func (s *Service) LotteryDraw(ctx context.Context, charID int64) int {
	st := s.loadDayState(ctx, charID)
	if !boolFromMap(st, "lotteryPending") {
		return 0
	}
	st["lotteryPending"] = false
	s.saveState(ctx, charID, st)
	dropped := mapFromState(st, "dropped")
	var avail []int
	for i := 1; i <= 5; i++ {
		if dropped[strconv.Itoa(i)] == nil {
			avail = append(avail, i)
		}
	}
	if len(avail) == 0 {
		avail = []int{1}
	}
	pick := avail[s.rngFn(len(avail))]
	if s.items != nil && charID > 0 {
		_ = s.items.GrantItem(ctx, charID, 4724, 1)
	}
	return pick
}

func (s *Service) DropLotterySeat(ctx context.Context, charID int64, index int) (*domainchar.Character, int, bool) {
	if index < 1 || index > 5 || s.charRepo == nil || charID <= 0 {
		return nil, 0, false
	}
	st := s.loadDayState(ctx, charID)
	dropNum := intFromMap(st, "dropNum", 0)
	if dropNum >= 4 {
		return nil, dropNum, false
	}
	dropped := mapFromState(st, "dropped")
	key := strconv.Itoa(index)
	if dropped[key] != nil {
		return nil, dropNum, false
	}
	cost := int64((dropNum + 1) * 5)
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, dropNum, false
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return char, dropNum, false
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return char, dropNum, false
	}
	dropNum++
	dropped[key] = true
	st["dropNum"] = dropNum
	st["dropped"] = dropped
	s.saveState(ctx, charID, st)
	return char, dropNum, true
}
