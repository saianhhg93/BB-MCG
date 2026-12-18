// Secret Treasure Hunt board event resolution and auto-play execution.
package sth

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

type StopResolution struct {
	EventType int
	Param     int
	TrapType  int
	Char      *domainchar.Character
}

func (s *Service) ResolveStop(ctx context.Context, charID int64) StopResolution {
	st := s.loadDayState(ctx, charID)
	if !boolFromMap(st, "pendingStop") {
		return StopResolution{}
	}
	st["pendingStop"] = false
	grid := intFromMap(st, "atGridNum", 1)
	evType := s.resolveGridEventType(grid)
	res := StopResolution{EventType: evType}

	var char *domainchar.Character
	if s.charRepo != nil && charID > 0 {
		char, _ = s.charRepo.FindByID(ctx, charID)
		res.Char = char
	}

	scoreDelta := 10
	switch evType {
	case 14, 15, 16, 17:
		res.TrapType = evType
		st["canPlay"] = false
		st["trapType"] = evType
	case 4, 5, 6:
		tid := 5298
		if evType == 5 {
			tid = 5299
		} else if evType == 6 {
			tid = 5302
			scoreDelta = 100
		}
		if s.items != nil && charID > 0 {
			_ = s.items.GrantItem(ctx, charID, tid, 1)
		}
		res.Param = tid
	case 10:
		if char != nil {
			_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, 15000)
			_ = s.charRepo.Update(ctx, char)
		}
		res.Param = 15000
	case 12:
		if char != nil {
			char.GainExperience(20000)
			_ = s.charRepo.Update(ctx, char)
		}
		res.Param = 20000
	case 9:
		dest := grid + 4
		if dest > STHLastGrid {
			dest = STHLastGrid
		}
		st["atGridNum"] = dest
		res.Param = dest
	case 13:
		st["atGridNum"] = 1
		res.Param = 1
	}

	if grid >= STHLastGrid {
		st["atGridNum"] = 1
		st["haveGo"] = []int{}
		elapsedSec := int(s.nowFn().Unix()) - intFromMap(st, "startSec", int(s.nowFn().Unix()))
		if elapsedSec < 1 {
			elapsedSec = 1
		}
		st["startSec"] = int(s.nowFn().Unix())
		if s.repo != nil && char != nil {
			_ = s.repo.UpsertSTHRanking(ctx, s.WeekKey(), charID, char.Name, scoreDelta, elapsedSec)
		}
	} else if s.repo != nil && char != nil {
		_ = s.repo.UpsertSTHRanking(ctx, s.WeekKey(), charID, char.Name, scoreDelta, 0)
	}
	s.saveState(ctx, charID, st)
	return res
}

func (s *Service) StartAutoPlay(ctx context.Context, charID int64, count int) (int, bool) {
	st := s.loadDayState(ctx, charID)
	pt := intFromMap(st, "ptSZnum", STHDefaultPTDice)
	if count <= 0 || count > pt {
		return 0, false
	}
	step := s.rngFn(6) + 1
	s.advanceGrid(st, step)
	st["ptSZnum"] = pt - 1
	st["autoPlay"] = true
	st["autoNum"] = count - 1
	s.saveState(ctx, charID, st)
	return step, true
}

func (s *Service) AutoStepComplete(ctx context.Context, charID int64) (int, bool) {
	st := s.loadDayState(ctx, charID)
	if !boolFromMap(st, "autoPlay") {
		return 0, false
	}
	rem := intFromMap(st, "autoNum", 0)
	pt := intFromMap(st, "ptSZnum", 0)
	if rem <= 0 || pt <= 0 {
		st["autoPlay"] = false
		st["autoNum"] = 0
		s.saveState(ctx, charID, st)
		return 0, false
	}
	step := s.rngFn(6) + 1
	s.advanceGrid(st, step)
	st["ptSZnum"] = pt - 1
	st["autoNum"] = rem - 1
	if rem-1 <= 0 {
		st["autoPlay"] = false
	}
	s.saveState(ctx, charID, st)
	return step, rem-1 > 0
}

func (s *Service) GetLiJiGold(ctx context.Context, charID int64) int {
	st := s.loadDayState(ctx, charID)
	rem := intFromMap(st, "autoNum", 0)
	if rem <= 0 {
		return STHLiJiGoldPerStep
	}
	return rem * STHLiJiGoldPerStep
}

func (s *Service) AutoLiJiFinish(ctx context.Context, charID int64) (*domainchar.Character, int, int) {
	if s.charRepo == nil || charID <= 0 {
		return nil, 0, 29
	}
	st := s.loadDayState(ctx, charID)
	cost := s.GetLiJiGold(ctx, charID)
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0, 29
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(cost)); err != nil {
		return char, 0, 29
	}
	rem := intFromMap(st, "autoNum", 0)
	pt := intFromMap(st, "ptSZnum", 0)
	stepsRun := rem
	if stepsRun > pt {
		stepsRun = pt
	}
	st["ptSZnum"] = pt - stepsRun
	st["autoPlay"] = false
	st["autoNum"] = 0
	st["canPlay"] = true
	st["trapType"] = 0
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, int64(stepsRun*5000))
	char.GainExperience(int64(stepsRun * 8000))
	_ = s.charRepo.Update(ctx, char)
	s.saveState(ctx, charID, st)
	if s.repo != nil {
		_ = s.repo.UpsertSTHRanking(ctx, s.WeekKey(), charID, char.Name, stepsRun*15, 0)
	}
	return char, stepsRun, 0
}

func (s *Service) StopAutoPlay(ctx context.Context, charID int64) {
	st := s.loadDayState(ctx, charID)
	st["autoPlay"] = false
	st["autoNum"] = 0
	s.saveState(ctx, charID, st)
}

func (s *Service) resolveGridEventType(grid int) int {
	if s.gameData != nil {
		if cell := s.gameData.GetMeventMap(grid); cell != nil {
			if mt := s.gameData.GetMeventType(int(cell.MeventID)); mt != nil && mt.Type > 0 {
				return int(mt.Type)
			}
		}
	}
	if grid >= STHLastGrid {
		return 6
	}
	switch grid {
	case 6:
		return 14
	case 18:
		return 15
	case 39:
		return 16
	case 88:
		return 17
	case 14, 34, 64, 90:
		return 13
	case 49, 57:
		return 9
	case 8, 24, 40, 62, 79, 95:
		return 4
	case 16, 32, 54, 76, 87:
		return 5
	default:
		return 3
	}
}
