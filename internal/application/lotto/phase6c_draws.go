// Phase 6C Lottery, DoubleEleven, LuckDraw, Boast, and Dialkey RPC logic (6 RPCs).
package lotto

import (
	"context"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const defaultDialChances = 5

func (s *Service) rollAndDeposit(ctx context.Context, charID int64, bagKind string, drawType, spins int, poolType int, goldCost int64) (int64, int, int, map[string]any, *domainchar.Character, []any) {
	if s.gameData == nil {
		return -1, 0, 0, nil, nil, nil
	}
	pool := s.gameData.PlansByType(poolType)
	if len(pool) == 0 {
		pool = s.gameData.PlansByType(1)
	}
	if len(pool) == 0 {
		return -1, 0, 0, nil, nil, nil
	}
	if spins <= 0 {
		spins = 1
	}
	if spins > 50 {
		spins = 50
	}

	unlock := s.lockChar(charID)
	defer unlock()

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return -1, 0, 0, nil, nil, nil
	}
	bag := state.bag(bagKind)
	if len(*bag)+spins > lottoBagCap {
		return -1, 0, 0, nil, nil, nil
	}

	var lastPlan *models.PlanTemplate
	for i := 0; i < spins; i++ {
		lastPlan = s.rollPlan(pool)
		*bag = append(*bag, planToEntry(lastPlan))
	}
	save := func() error { return s.saveState(ctx, charID, state) }
	var char *domainchar.Character
	if s.chars != nil {
		char, err = s.chars.FindByID(ctx, charID)
	}
	if goldCost > 0 && s.chars != nil {
		if err != nil || char == nil {
			return -1, 0, 0, nil, nil, nil
		}
		err = rewards.Settle(ctx, s.chars, char, func(c *domainchar.Character) error {
			_, payErr := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, goldCost*int64(spins))
			return payErr
		}, save)
	} else {
		err = save()
	}
	if err != nil {
		if !errors.Is(err, rewards.ErrCannotPay) {
			s.logger.Error("lottery draw refunded", zap.Int64("char_id", charID), zap.Error(err))
		}
		return -1, 0, 0, nil, char, nil
	}

	charName := ""
	classID := 0
	if char != nil {
		charName = char.Name
		classID = char.ClassID
	}
	boast := map[string]any{
		"c":    charID,
		"name": charName,
		"ti":   int(lastPlan.Ti),
		"ii":   int(lastPlan.Ii),
		"n":    maxOne(int(lastPlan.N)),
		"q":    int(lastPlan.Q),
		"p":    int(lastPlan.P),
		"cl":   classID,
	}
	s.saveDrawMeta(ctx, charID, bagKind, boast)
	return lastPlan.ID, 10, 10, boast, char, entriesToList(*bag)
}

func maxOne(v int) int {
	if v <= 0 {
		return 1
	}
	return v
}

func (s *Service) saveDrawMeta(ctx context.Context, charID int64, bagKind string, boast map[string]any) {
	if s.featureRepo == nil || charID <= 0 {
		return
	}
	meta := s.loadDrawMeta(ctx, charID)
	meta["boast_"+bagKind] = boast
	if rewards.Savable(meta) != nil {
		return
	}
	_ = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureEventsPhase6C,
		State:       meta,
	})
}

func (s *Service) loadDrawMeta(ctx context.Context, charID int64) map[string]any {
	if s.featureRepo == nil || charID <= 0 {
		return map[string]any{}
	}
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return rewards.Unread(nil)
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureEventsPhase6C && st.State != nil {
			return st.State
		}
	}
	return map[string]any{}
}

func (s *Service) FLotteryDraw(ctx context.Context, charID int64) (map[string]any, *domainchar.Character, []any) {
	val, tickets, _, _, char, bag := s.rollAndDeposit(ctx, charID, BagLottery, 0, 1, 1, 20)
	if val < 0 {
		return nil, char, nil
	}
	return map[string]any{"val": val, "ticketnum": tickets}, char, bag
}

func (s *Service) LotteryDraw(ctx context.Context, charID int64, drawType, num int) (map[string]any, *domainchar.Character, []any) {
	spins := 1
	if drawType == 2 {
		spins = 10
		if num > 0 && num < 10 {
			spins = num
		}
	}
	cost := int64(20)
	poolType := 1
	if drawType >= 1 {
		cost = 50
		poolType = 2
	}
	val, tickets, _, _, char, bag := s.rollAndDeposit(ctx, charID, BagLottery, drawType, spins, poolType, cost)
	if val < 0 {
		return nil, char, nil
	}
	return map[string]any{"val": val, "ticketnum": tickets}, char, bag
}

func (s *Service) LuckDraw(ctx context.Context, charID int64, drawType, num int) (map[string]any, *domainchar.Character, []any) {
	spins := 1
	if drawType == 2 {
		spins = 10
		if num > 0 && num < 10 {
			spins = num
		}
	}
	val, points, allNum, _, char, bag := s.rollAndDeposit(ctx, charID, BagLuckDraw, drawType, spins, 3, 25)
	if val < 0 {
		return nil, char, nil
	}
	return map[string]any{"val": val, "ticketnum": points, "allNum": allNum}, char, bag
}

func (s *Service) GetLastBoast(ctx context.Context, charID int64, bagKind string) map[string]any {
	meta := s.loadDrawMeta(ctx, charID)
	if m, ok := meta["boast_"+bagKind].(map[string]any); ok {
		return m
	}
	return nil
}

func (s *Service) GetDialKey(ctx context.Context, charID int64) map[string]any {
	meta := s.loadDrawMeta(ctx, charID)
	keys := asInt(meta["dialKeys"])
	chances := asInt(meta["dialChances"])
	if meta["dialInit"] == nil {
		meta["dialInit"] = true
		keys = 1
		chances = defaultDialChances
	} else if chances > 0 {
		keys++
		chances--
	}
	meta["dialKeys"] = keys
	meta["dialChances"] = chances
	if s.featureRepo != nil && charID > 0 && rewards.Savable(meta) == nil {
		_ = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureEventsPhase6C,
			State:       meta,
		})
	}
	return map[string]any{
		"type": 1,
		"ln":   keys,
		"lp":   chances,
		"sp":   keys * 10,
		"sk":   keys,
	}
}

func (s *Service) planIDList(planType int, count int) []any {
	out := make([]any, 0, count)
	if s.gameData != nil {
		pool := s.gameData.PlansByType(planType)
		if len(pool) == 0 && planType != 1 {
			pool = s.gameData.PlansByType(1)
		}
		if len(pool) > 0 {
			for i := 0; i < count; i++ {
				out = append(out, pool[i%len(pool)].ID)
			}
			return out
		}
	}
	for i := 1; i <= count; i++ {
		out = append(out, int64(i))
	}
	return out
}

func (s *Service) GetLotteryData(_ context.Context, _ int64) map[string]any {
	normal := s.planIDList(1, 12)
	vip := s.planIDList(2, 12)
	return map[string]any{
		"chanceCount":                  10,
		"lotteryAward":                 []any{normal, vip},
		"highestAwardArrLotteryNormal": []any{},
		"highestAwardArrLotteryVip":    []any{},
	}
}

func (s *Service) GetLuckDrawData(_ context.Context, _ int64) map[string]any {
	planIDs := s.planIDList(3, 10)
	return map[string]any{
		"chanceCount":             10,
		"allNum":                  10,
		"luckDrawAward":           []any{[]any{}, planIDs},
		"highestAwardArrLuckDraw": []any{},
	}
}

func (s *Service) GetFLottData(ctx context.Context, charID int64) map[string]any {
	meta := s.loadDrawMeta(ctx, charID)
	keys := asInt(meta["dialKeys"])
	chances := asInt(meta["dialChances"])
	if meta["dialInit"] == nil {
		keys = 1
		chances = defaultDialChances
	}
	if chances < 0 {
		chances = 0
	}
	planIDs := s.planIDList(1, 10)
	return map[string]any{
		"lp":           chances,
		"sp":           keys * 10,
		"sk":           keys,
		"chanceCount":  10,
		"lotteryAward": []any{planIDs},
		"hAwardLott":   []any{},
	}
}
