package quest

import (
	"context"
	"math"

	"mcgame-server/internal/domain/character"
)

const TaskSweepDailyLimit = 5

var autoTaskCatalog = map[int]AutoTaskSpec{
	1:   {1, "Mê Huyễn Động", 1, 6, 180000, 100000, 9, 45000, 15000},
	2:   {2, "Kho Báu Đại Mạc", 1, 6, 180000, 100000, 9, 50000, 16000},
	3:   {3, "Lục Tiên Cảnh", 1, 6, 180000, 120000, 9, 55000, 18000},
	4:   {4, "Liệt Diễm (Dễ)", 1, 7, 180000, 150000, 10, 65000, 20000},
	5:   {5, "Liệt Diễm (Thường)", 1, 7, 180000, 150000, 10, 75000, 22000},
	6:   {6, "Liệt Diễm (Khó)", 1, 8, 180000, 200000, 12, 90000, 25000},
	7:   {7, "Lang Huyệt (Dễ)", 1, 7, 180000, 150000, 10, 85000, 22000},
	8:   {8, "Lang Huyệt (Thường)", 1, 7, 180000, 180000, 10, 95000, 24000},
	9:   {9, "Lang Huyệt (Khó)", 1, 8, 180000, 220000, 12, 110000, 28000},
	10:  {10, "Quỷ Hút Máu (Dễ)", 1, 7, 180000, 150000, 10, 100000, 24000},
	11:  {11, "Quỷ Hút Máu (Thường)", 1, 7, 180000, 180000, 10, 115000, 26000},
	12:  {12, "Quỷ Hút Máu (Khó)", 1, 8, 180000, 220000, 12, 130000, 30000},
	13:  {13, "Thế Giới Số (Dễ)", 1, 7, 180000, 180000, 10, 120000, 26000},
	14:  {14, "Thế Giới Số (Thường)", 1, 7, 180000, 200000, 10, 135000, 28000},
	15:  {15, "Thế Giới Số (Khó)", 1, 8, 180000, 250000, 12, 150000, 32000},
	16:  {16, "Thám Hiểm Di Tích", 1, 8, 180000, 250000, 12, 165000, 35000},
	51:  {51, "NV Thần Tu", 2, 20, 90000, 200000, 20, 180000, 30000},
	52:  {52, "NV Thần Tu VIP", 2, 10, 90000, 200000, 20, 220000, 40000},
	101: {101, "Tinh Giới Cung 1", 3, 5, 180000, 0, 15, 120000, 20000},
	102: {102, "Tinh Giới Cung 2", 3, 5, 180000, 0, 15, 125000, 20000},
	103: {103, "Tinh Giới Cung 3", 3, 5, 180000, 0, 15, 130000, 20000},
	104: {104, "Tinh Giới Cung 4", 3, 5, 180000, 0, 15, 135000, 20000},
	105: {105, "Tinh Giới Cung 5", 3, 5, 180000, 0, 15, 140000, 20000},
	106: {106, "Tinh Giới Cung 6", 3, 5, 180000, 0, 15, 145000, 20000},
	107: {107, "Tinh Giới Cung 7", 3, 5, 180000, 0, 15, 150000, 20000},
	108: {108, "Tinh Giới Cung 8", 3, 5, 180000, 0, 15, 155000, 20000},
	109: {109, "Tinh Giới Cung 9", 3, 5, 180000, 0, 15, 160000, 20000},
	110: {110, "Tinh Giới Cung 10", 3, 5, 180000, 0, 15, 165000, 20000},
	111: {111, "Tinh Giới Cung 11", 3, 5, 180000, 0, 15, 170000, 20000},
	112: {112, "Tinh Giới Cung 12", 3, 5, 180000, 0, 15, 180000, 25000},
}

func LookupAutoTaskSpecStrict(taskID int) (AutoTaskSpec, bool) {
	sp, ok := autoTaskCatalog[taskID]
	return sp, ok
}

func LookupTaskSpec(taskID int) AutoTaskSpec {
	return autoTaskCatalog[taskID]
}

func CalcSweepGold(spec AutoTaskSpec, rounds int) int {
	if spec.Type == 3 {
		if rounds <= 0 {
			rounds = spec.BattleCount
		}
		gold := int(math.Ceil((float64(spec.DurationMs*int64(rounds)) / 60000.0) * 0.5))
		if gold < 1 {
			return 1
		}
		return gold
	}
	if spec.GoldCost < 1 {
		return 1
	}
	return int(spec.GoldCost)
}

func CalcSweepRemainingGold(spec AutoTaskSpec, rounds int, elapsedMs int64) int {
	baseGold := CalcSweepGold(spec, rounds)
	totalMs := spec.DurationMs * int64(rounds)
	if totalMs <= 0 {
		return 1
	}
	if elapsedMs < 0 {
		elapsedMs = 0
	}
	remainingMs := totalMs - elapsedMs
	if remainingMs <= 0 {
		return 1
	}
	gold := int(math.Ceil(float64(baseGold) * float64(remainingMs) / float64(totalMs)))
	if gold < 1 {
		return 1
	}
	return gold
}

func resolveSweepRoundsAndQuota(spec AutoTaskSpec, requested int) (rounds int, quotaCost int, ok bool) {
	if spec.Type == 3 {
		if requested <= 0 || requested > TaskSweepDailyLimit {
			return 0, 0, false
		}
		return requested, requested, true
	}
	return spec.BattleCount, 1, true
}

func scaleSweepReward(base int64, spec AutoTaskSpec, rounds int) int64 {
	if spec.BattleCount <= 0 || rounds <= 0 {
		return base
	}
	return base * int64(rounds) / int64(spec.BattleCount)
}

func (s *AutoTaskSweepService) InitSweepPanel(taskIndex, subID, taskType int) map[string]interface{} {
	return s.InitSweepPanelForChar(context.Background(), 0, taskIndex, subID, taskType)
}

func (s *AutoTaskSweepService) InitSweepPanelForChar(ctx context.Context, charID int64, taskIndex, subID, taskType int) map[string]interface{} {
	taskID := subID
	if taskType == 3 && subID < 100 {
		taskID = 100 + subID
	}
	spec, ok := LookupAutoTaskSpecStrict(taskID)
	if !ok {
		taskID = 1
		spec = autoTaskCatalog[1]
	}
	usedToday := 0
	elapsedMs := int64(0)
	displayRounds := spec.BattleCount
	if charID > 0 {
		unlock := s.lockChar(charID)
		st := s.loadDayState(ctx, charID, 120)
		usedToday = atInt(st, "sweepUsedToday", 0)
		if atInt(st, "sweepTaskId", 0) == taskID {
			if savedRounds := atInt(st, "sweepRounds", 0); savedRounds > 0 {
				displayRounds = savedRounds
			}
			totalMs := spec.DurationMs * int64(displayRounds)
			if startMs := atInt64(st, "sweepStartMs", 0); startMs > 0 {
				elapsedMs = s.nowFn().UnixMilli() - startMs
				if elapsedMs <= 0 {
					elapsedMs = 1
				}
				if maxSt := totalMs - 2000; maxSt > 0 && elapsedMs > maxSt {
					elapsedMs = maxSt
				}
			}
		}
		unlock()
	}
	return map[string]interface{}{
		"id":          taskID,
		"taskId":      taskID,
		"taskName":    spec.Name,
		"taskType":    taskType,
		"taskIndex":   taskIndex,
		"battleCount": displayRounds,
		"time":        spec.DurationMs,
		"st":          float64(elapsedMs),
		"needBagNum":  1,
		"money":       spec.SilverCost,
		"gold":        int64(CalcSweepGold(spec, displayRounds)),
		"smax":        TaskSweepDailyLimit,
		"snum":        usedToday,
		"type":        subID,
		"exp":         spec.ExpReward,
		"num":         20,
	}
}

func (s *AutoTaskSweepService) StartSweep(ctx context.Context, charID int64, taskID int, useBook bool, count, taskIndex int) (map[string]interface{}, *character.Character) {
	spec, ok := LookupAutoTaskSpecStrict(taskID)
	if !ok || charID <= 0 {
		return map[string]interface{}{"taskId": 0}, nil
	}
	rounds, quotaCost, ok := resolveSweepRoundsAndQuota(spec, count)
	if !ok {
		return map[string]interface{}{"taskId": 0}, nil
	}

	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	if atInt(st, "sweepTaskId", 0) > 0 {
		return map[string]interface{}{"taskId": 0}, nil
	}
	usedToday := atInt(st, "sweepUsedToday", 0)
	if usedToday+quotaCost > TaskSweepDailyLimit {
		return map[string]interface{}{"taskId": 0}, nil
	}

	var char *character.Character
	if s.charRepo != nil {
		c, err := s.charRepo.FindByID(ctx, charID)
		if err != nil || c == nil {
			return map[string]interface{}{"taskId": 0}, nil
		}
		if spec.SilverCost > 0 && c.MoneyBind+c.Money < spec.SilverCost {
			return map[string]interface{}{"taskId": 0}, c
		}
		if useBook {
			if s.itemConsumer == nil || !s.itemConsumer.ConsumeBagTemplate(ctx, charID, AutoTaskItemTemplateID, 1) {
				return map[string]interface{}{"taskId": 0}, c
			}
		}
		if spec.SilverCost > 0 && !deductAutoSilver(c, spec.SilverCost) {
			return map[string]interface{}{"taskId": 0}, c
		}
		if err := s.charRepo.Update(ctx, c); err != nil {
			return map[string]interface{}{"taskId": 0}, c
		}
		char = c
	}

	startMs := s.nowFn().UnixMilli()
	st["sweepTaskId"] = taskID
	st["sweepRounds"] = rounds
	st["sweepCount"] = rounds
	st["sweepIndex"] = taskIndex
	st["sweepStartMs"] = startMs
	st["sweepUseBook"] = useBook
	st["sweepUsedToday"] = usedToday + quotaCost
	s.saveState(ctx, charID, st)

	return map[string]interface{}{
		"taskId":      taskID,
		"id":          taskID,
		"taskName":    spec.Name,
		"battleCount": rounds,
		"st":          float64(1),
	}, char
}

func (s *AutoTaskSweepService) CancelSweep(ctx context.Context, charID int64, taskID int) map[string]interface{} {
	unlock := s.lockChar(charID)
	defer unlock()

	spec := LookupTaskSpec(taskID)
	st := s.loadDayState(ctx, charID, 120)
	if atInt(st, "sweepTaskId", 0) == taskID {
		s.clearActiveSweep(st)
		s.saveState(ctx, charID, st)
	}
	return map[string]interface{}{
		"flag":   true,
		"taskId": taskID,
		"id":     taskID,
		"type":   spec.Type,
	}
}

func (s *AutoTaskSweepService) FinishSweep(ctx context.Context, charID int64, taskID int, goldBuyout bool) (map[string]interface{}, *character.Character, bool) {
	if goldBuyout {
		return s.TaskFinishByGold(ctx, charID, taskID, 1, 0, 0, false)
	}
	spec, ok := LookupAutoTaskSpecStrict(taskID)
	if !ok || charID <= 0 {
		return map[string]interface{}{"flag": false}, nil, false
	}

	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	if atInt(st, "sweepTaskId", 0) != taskID {
		return map[string]interface{}{"flag": false}, nil, false
	}
	rounds := atInt(st, "sweepRounds", spec.BattleCount)
	startMs := atInt64(st, "sweepStartMs", 0)
	needMs := spec.DurationMs * int64(rounds)
	if startMs <= 0 || s.nowFn().UnixMilli()-startMs < needMs-AutoTaskTimeToleranceMs {
		return map[string]interface{}{"flag": false}, nil, false
	}

	expAdd := scaleSweepReward(spec.ExpReward, spec, rounds)
	moneyAdd := scaleSweepReward(spec.MoneyReward, spec, rounds)
	var char *character.Character
	if s.charRepo != nil {
		c, err := s.charRepo.FindByID(ctx, charID)
		if err != nil || c == nil {
			return map[string]interface{}{"flag": false}, nil, false
		}
		c.GainExperience(expAdd)
		_, _ = c.AddBasicCurrency(character.BasicCurrencyMoneyBind, moneyAdd)
		if err := s.charRepo.Update(ctx, c); err != nil {
			return map[string]interface{}{"flag": false}, c, false
		}
		char = c
	}

	s.clearActiveSweep(st)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":     true,
		"taskId":   taskID,
		"id":       taskID,
		"type":     spec.Type,
		"expAdd":   expAdd,
		"moneyAdd": moneyAdd,
	}, char, true
}

func (s *AutoTaskSweepService) TaskSweepLeftTimeCheck(ctx context.Context, charID int64) map[string]interface{} {
	if charID <= 0 {
		return map[string]interface{}{"gold": 0}
	}
	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	taskID := atInt(st, "sweepTaskId", 0)
	spec, ok := LookupAutoTaskSpecStrict(taskID)
	if !ok {
		return map[string]interface{}{"gold": 0}
	}
	rounds := atInt(st, "sweepRounds", spec.BattleCount)
	startMs := atInt64(st, "sweepStartMs", 0)
	elapsedMs := s.nowFn().UnixMilli() - startMs
	return map[string]interface{}{"gold": CalcSweepRemainingGold(spec, rounds, elapsedMs)}
}

func (s *AutoTaskSweepService) TaskFinishByGold(ctx context.Context, charID int64, taskID, mode, battleCount, taskIndex int, useBook bool) (map[string]interface{}, *character.Character, bool) {
	spec, ok := LookupAutoTaskSpecStrict(taskID)
	if !ok || charID <= 0 {
		return map[string]interface{}{"flag": false}, nil, false
	}
	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	var rounds, quotaCost, goldCost int
	switch mode {
	case 1:
		if atInt(st, "sweepTaskId", 0) != taskID {
			return map[string]interface{}{"flag": false}, nil, false
		}
		rounds = atInt(st, "sweepRounds", spec.BattleCount)
		elapsedMs := s.nowFn().UnixMilli() - atInt64(st, "sweepStartMs", 0)
		goldCost = CalcSweepRemainingGold(spec, rounds, elapsedMs)
	case 2:
		if atInt(st, "sweepTaskId", 0) > 0 {
			return map[string]interface{}{"flag": false}, nil, false
		}
		var okRounds bool
		rounds, quotaCost, okRounds = resolveSweepRoundsAndQuota(spec, battleCount)
		if !okRounds {
			return map[string]interface{}{"flag": false}, nil, false
		}
		usedToday := atInt(st, "sweepUsedToday", 0)
		if usedToday+quotaCost > TaskSweepDailyLimit {
			return map[string]interface{}{"flag": false}, nil, false
		}
		goldCost = CalcSweepGold(spec, rounds)
	default:
		return map[string]interface{}{"flag": false}, nil, false
	}

	expAdd := scaleSweepReward(spec.ExpReward, spec, rounds)
	moneyAdd := scaleSweepReward(spec.MoneyReward, spec, rounds)
	var char *character.Character
	if s.charRepo != nil {
		c, err := s.charRepo.FindByID(ctx, charID)
		if err != nil || c == nil {
			return map[string]interface{}{"flag": false}, nil, false
		}
		if c.Gold < int64(goldCost) {
			return map[string]interface{}{"flag": false}, c, false
		}
		if mode == 2 && useBook {
			if s.itemConsumer == nil || !s.itemConsumer.ConsumeBagTemplate(ctx, charID, AutoTaskItemTemplateID, 1) {
				return map[string]interface{}{"flag": false}, c, false
			}
		}
		if _, err := c.DeductBasicCurrency(character.BasicCurrencyGold, int64(goldCost)); err != nil {
			return map[string]interface{}{"flag": false}, c, false
		}
		c.GainExperience(expAdd)
		_, _ = c.AddBasicCurrency(character.BasicCurrencyMoneyBind, moneyAdd)
		if err := s.charRepo.Update(ctx, c); err != nil {
			return map[string]interface{}{"flag": false}, c, false
		}
		char = c
	}

	if mode == 2 {
		st["sweepUsedToday"] = atInt(st, "sweepUsedToday", 0) + quotaCost
		st["sweepIndex"] = taskIndex
	}
	s.clearActiveSweep(st)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":     true,
		"taskId":   taskID,
		"id":       taskID,
		"type":     spec.Type,
		"expAdd":   expAdd,
		"moneyAdd": moneyAdd,
		"goldCost": goldCost,
	}, char, true
}

func (s *AutoTaskSweepService) clearActiveSweep(st map[string]interface{}) {
	st["sweepTaskId"] = 0
	st["sweepRounds"] = 0
	st["sweepCount"] = 0
	st["sweepStartMs"] = int64(0)
	st["sweepUseBook"] = false
}
