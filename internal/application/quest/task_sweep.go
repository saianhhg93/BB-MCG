// Task catalog specs and Task Sweep init, start, cancel, and finish/gold buyout methods.
package quest

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/character"
)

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

func LookupTaskSpec(taskID int) AutoTaskSpec {
	if sp, ok := autoTaskCatalog[taskID]; ok {
		return sp
	}
	return AutoTaskSpec{
		ID:          taskID,
		Name:        fmt.Sprintf("Nhiệm Vụ %d", taskID),
		Type:        1,
		BattleCount: 6,
		DurationMs:  AutoTaskDefaultDuration,
		SilverCost:  100000,
		GoldCost:    10,
		ExpReward:   50000,
		MoneyReward: 15000,
	}
}

func (s *AutoTaskSweepService) InitSweepPanel(taskIndex, subID, taskType int) map[string]interface{} {
	taskID := subID
	if taskType == 3 && subID < 100 {
		taskID = 100 + subID
	}
	if taskID <= 0 {
		taskID = 1
	}
	spec := LookupTaskSpec(taskID)
	return map[string]interface{}{
		"id":          taskID,
		"taskId":      taskID,
		"taskName":    spec.Name,
		"taskType":    taskType,
		"taskIndex":   taskIndex,
		"battleCount": spec.BattleCount,
		"time":        spec.DurationMs,
		"st":          0,
		"needBagNum":  1,
		"money":       spec.SilverCost,
		"gold":        spec.GoldCost,
		"smax":        5,
		"snum":        5,
		"type":        subID,
		"exp":         spec.ExpReward,
		"num":         20,
	}
}

func (s *AutoTaskSweepService) StartSweep(ctx context.Context, charID int64, taskID int, useBook bool, count, taskIndex int) (map[string]interface{}, *character.Character) {
	spec := LookupTaskSpec(taskID)
	if count <= 0 {
		count = spec.BattleCount
	}
	var char *character.Character
	if s.charRepo != nil && charID > 0 {
		if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil {
			if spec.SilverCost > 0 && !deductAutoSilver(c, spec.SilverCost) {
				return map[string]interface{}{"taskId": 0}, c
			}
			if useBook && s.itemConsumer != nil {
				_ = s.itemConsumer.ConsumeBagTemplate(ctx, charID, AutoTaskItemTemplateID, 1)
			}
			_ = s.charRepo.Update(ctx, c)
			char = c
		}
	}
	st := s.loadDayState(ctx, charID, 120)
	st["sweepTaskId"] = taskID
	st["sweepCount"] = count
	st["sweepIndex"] = taskIndex
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"taskId":   taskID,
		"id":       taskID,
		"taskName": spec.Name,
		"st":       0,
	}, char
}

func (s *AutoTaskSweepService) CancelSweep(ctx context.Context, charID int64, taskID int) map[string]interface{} {
	spec := LookupTaskSpec(taskID)
	st := s.loadDayState(ctx, charID, 120)
	st["sweepTaskId"] = 0
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":   true,
		"taskId": taskID,
		"id":     taskID,
		"type":   spec.Type,
	}
}

func (s *AutoTaskSweepService) FinishSweep(ctx context.Context, charID int64, taskID int, goldBuyout bool) (map[string]interface{}, *character.Character, bool) {
	spec := LookupTaskSpec(taskID)
	var char *character.Character
	if s.charRepo != nil && charID > 0 {
		if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil {
			if goldBuyout {
				if _, err := c.DeductBasicCurrency(character.BasicCurrencyGold, spec.GoldCost); err != nil {
					return map[string]interface{}{"flag": false}, c, false
				}
			}
			c.GainExperience(spec.ExpReward)
			_, _ = c.AddBasicCurrency(character.BasicCurrencyMoneyBind, spec.MoneyReward)
			_ = s.charRepo.Update(ctx, c)
			char = c
		}
	}
	st := s.loadDayState(ctx, charID, 120)
	st["sweepTaskId"] = 0
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":     true,
		"taskId":   taskID,
		"id":       taskID,
		"type":     spec.Type,
		"expAdd":   spec.ExpReward,
		"moneyAdd": spec.MoneyReward,
	}, char, true
}
