// Anniversary Sign-In (ASI) application logic for getASIInfo, ASISignIn, ASIReSignIn, and getASIBigAward.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/pkg/gametime"
)

const (
	asiDayCount       = 6
	asiDailyItemID    = 7247
	asiBigItemID      = 7242
	asiReSignGoldCost = 100
)

var asiDateList = [asiDayCount]string{"0919", "0920", "0921", "0922", "0923", "0924"}

func (s *Service) ensureASICycleLocked(asi map[string]interface{}) {
	yearKey := gametime.InICT(s.nowFn()).Format("2006")
	if stringFromMap(asi, "yearKey") != yearKey {
		asi["yearKey"] = yearKey
		setASIDatesSlice(asi, make([]int, asiDayCount))
		asi["isGetBigAward"] = 0
	}
}

func (s *Service) GetASIInfo(ctx context.Context, charID int64) map[string]interface{} {
	state := s.loadState(ctx, charID)
	asi := mapFromState(state, "asi")
	s.ensureASICycleLocked(asi)
	return s.buildASIResponse(asi)
}

func (s *Service) ASISignIn(ctx context.Context, charID int64, dayIdx int) map[string]interface{} {
	state := s.loadState(ctx, charID)
	asi := mapFromState(state, "asi")
	s.ensureASICycleLocked(asi)
	dates := asiDatesSlice(asi)
	todayMMDD := gametime.InICT(s.nowFn()).Format("0102")
	if dayIdx >= 0 && dayIdx < asiDayCount && asiDateList[dayIdx] == todayMMDD && dates[dayIdx] == 0 {
		dates[dayIdx] = 1
		setASIDatesSlice(asi, dates)
		s.saveState(ctx, charID, state)
		s.grantItem(ctx, charID, asiDailyItemID, 1)
	}
	return s.buildASIResponse(asi)
}

func (s *Service) ASIReSignIn(ctx context.Context, charID int64, dayIdx int) (*domainchar.Character, map[string]interface{}) {
	state := s.loadState(ctx, charID)
	asi := mapFromState(state, "asi")
	s.ensureASICycleLocked(asi)
	dates := asiDatesSlice(asi)
	todayMMDD := gametime.InICT(s.nowFn()).Format("0102")
	if dayIdx < 0 || dayIdx >= asiDayCount || todayMMDD <= asiDateList[dayIdx] || dates[dayIdx] != 0 {
		return nil, s.buildASIResponse(asi)
	}
	char, ok := s.deductGold(ctx, charID, asiReSignGoldCost)
	if !ok {
		return char, s.buildASIResponse(asi)
	}
	dates[dayIdx] = 1
	setASIDatesSlice(asi, dates)
	s.saveState(ctx, charID, state)
	s.grantItem(ctx, charID, asiDailyItemID, 1)
	return char, s.buildASIResponse(asi)
}

func (s *Service) GetASIBigAward(ctx context.Context, charID int64) map[string]interface{} {
	state := s.loadState(ctx, charID)
	asi := mapFromState(state, "asi")
	s.ensureASICycleLocked(asi)
	dates := asiDatesSlice(asi)
	bigTaken := intFromMap(asi, "isGetBigAward", 0)
	if bigTaken == 0 && allASIDaysSigned(dates) {
		asi["isGetBigAward"] = 1
		setASIDatesSlice(asi, dates)
		s.saveState(ctx, charID, state)
		s.grantItem(ctx, charID, asiBigItemID, 1)
	}
	return s.buildASIResponse(asi)
}

func (s *Service) buildASIResponse(asi map[string]interface{}) map[string]interface{} {
	dates := asiDatesSlice(asi)
	dateResp := make([]int, asiDayCount)
	copy(dateResp, dates)
	return map[string]interface{}{
		"today":         gametime.InICT(s.nowFn()).Format("0102"),
		"date":          dateResp,
		"isGetBigAward": intFromMap(asi, "isGetBigAward", 0),
	}
}

func asiDatesSlice(asi map[string]interface{}) []int {
	res := make([]int, asiDayCount)
	switch raw := asi["date"].(type) {
	case []int:
		for i := 0; i < asiDayCount && i < len(raw); i++ {
			if raw[i] != 0 {
				res[i] = 1
			}
		}
	case []interface{}:
		for i := 0; i < asiDayCount && i < len(raw); i++ {
			if intFromAny(raw[i], 0) != 0 {
				res[i] = 1
			}
		}
	}
	return res
}

func setASIDatesSlice(asi map[string]interface{}, dates []int) {
	stored := make([]interface{}, asiDayCount)
	for i := 0; i < asiDayCount && i < len(dates); i++ {
		stored[i] = dates[i]
	}
	asi["date"] = stored
}

func allASIDaysSigned(dates []int) bool {
	if len(dates) < asiDayCount {
		return false
	}
	for i := 0; i < asiDayCount; i++ {
		if dates[i] == 0 {
			return false
		}
	}
	return true
}
