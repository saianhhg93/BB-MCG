// Trials (Vùng Đất Rèn Luyện) constants, weekly/first-kill atomic awards, and legacy wrapper entry points.
package instance

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/rewards"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"
)

const (
	TrialsMaxAttempts  = 5
	TrialsLivesDefault = 3
	TrialsTimerMs      = int64(900000)
	NineFloorMinLevel  = 130
	NineFloorMax       = 9
	NineFloorDailyMax  = 1
	NineFloorClaimGold = 20
)

var (
	trialsWeeklyMap = map[int][]AwardPair{
		1: {{4730, 1}, {4724, 3}, {4674, 1}, {4673, 1}, {4740, 1}},
		2: {{4731, 1}, {4591, 1}, {4674, 2}, {4741, 1}},
		3: {{4732, 1}, {4591, 1}, {4724, 2}, {4674, 4}, {4742, 1}},
		4: {{4733, 1}, {4591, 1}, {4724, 4}, {4674, 5}, {4743, 1}},
		5: {{4734, 1}, {4591, 2}, {4724, 2}, {4674, 6}, {4744, 1}},
	}
	trialsFirstKillMap = map[int][]AwardPair{
		1: {{4725, 1}, {4591, 1}, {4674, 4}, {4735, 1}},
		2: {{4726, 1}, {4591, 2}, {4674, 5}, {4736, 1}},
		3: {{4727, 1}, {4592, 1}, {4674, 8}, {4737, 1}},
		4: {{4728, 1}, {4592, 1}, {4674, 9}, {4738, 1}},
		5: {{4729, 1}, {4592, 2}, {4674, 10}, {4739, 1}},
	}
)

type TrialsAwardResult struct {
	OK      bool
	WeekKey string
	Patch   map[string]interface{}
	Changes appitem.LedgerChanges
	Notice  string
}

func (s *Service) TrialsWeekKey() string {
	mon := gametime.StartOfWeekMonday(s.nowFn())
	return fmt.Sprintf("%d|%d|1", int(mon.Month())-1, mon.Day())
}

func (s *Service) TrialsStart(ctx context.Context, charID int64, floor int) (int, map[string]interface{}, map[string]interface{}, bool) {
	if charID <= 0 || s.charRepo == nil {
		return 0, nil, nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 0, nil, nil, false
	}
	res, err := s.EnterTrialsFloor(ctx, []*domainchar.Character{char}, floor, nil)
	if err != nil || !res.OK {
		return 0, nil, nil, false
	}
	return res.TargetMap, res.Patches[charID], res.HUD, true
}

func (s *Service) TrialsOut(ctx context.Context, charID int64) {
	if charID <= 0 {
		return
	}
	_, _ = s.stateStore.Update(ctx, charID, domainfeature.FeatureTrials, func(st map[string]interface{}) (bool, error) {
		delete(st, "run")
		delete(st, "endAt")
		delete(st, "life")
		return true, nil
	})
	sx, sy := s.safePoint(SafeReturnMapID)
	s.MoveCharacterMap(ctx, charID, SafeReturnMapID, sx, sy)
}

func (s *Service) toRewardGrants(pairs []AwardPair) []stagerun.RewardGrant {
	grants := make([]stagerun.RewardGrant, 0, len(pairs))
	for _, p := range pairs {
		if p.TemplateID > 0 && p.Qty > 0 {
			grants = append(grants, stagerun.RewardGrant{TemplateID: p.TemplateID, Qty: p.Qty})
		}
	}
	return grants
}

func (s *Service) TrialsAwardTakeDetailed(ctx context.Context, charID int64) *TrialsAwardResult {
	out := &TrialsAwardResult{}
	if !TrialsOpen() {
		out.Notice = FeatureNotOpenMessage
		return out
	}
	now := s.nowFn()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()
	out.WeekKey = weekKey

	_ = s.stateStore.WithLock(charID, func() error {
		st, err := s.stateStore.Load(ctx, charID, domainfeature.FeatureTrials)
		if err != nil {
			out.Notice = "Không thể đọc dữ liệu Thí Luyện."
			return err
		}
		dirty := s.normalizeTrialsState(st, today, weekKey)
		if dirty {
			_ = s.stateStore.Save(ctx, charID, domainfeature.FeatureTrials, st)
		}
		if stagerun.ReadString(st, "at") == weekKey {
			out.Notice = "Bạn đã nhận thưởng tuần Thí Luyện này rồi."
			return nil
		}
		kt := stagerun.ReadStrMap(st, "kt")
		topFloor := 0
		for f := 5; f >= 1; f-- {
			if v, ok := kt[strconv.Itoa(f)].(string); ok && v == weekKey {
				topFloor = f
				break
			}
		}
		if topFloor == 0 {
			out.Notice = "Tuần này bạn chưa vượt qua ải Thí Luyện nào."
			return nil
		}
		if s.itemSvc == nil {
			old, had := st["at"]
			st["at"] = weekKey
			if err := s.payTrials(ctx, charID, st, trialsWeeklyMap[topFloor], func() {
				if delete(st, "at"); had {
					st["at"] = old
				}
			}); err != nil {
				out.Notice = "Không thể nhận thưởng tuần Thí Luyện."
				return err
			}
			out.OK = true
			out.Notice = "Đã nhận phần thưởng tuần Thí Luyện."
			return nil
		}
		changes, gErr := stagerun.GrantAtomic(ctx, s.itemSvc, charID, s.toRewardGrants(trialsWeeklyMap[topFloor]), func() error {
			st["at"] = weekKey
			return s.stateStore.Save(ctx, charID, domainfeature.FeatureTrials, st)
		})
		if gErr != nil {
			if errors.Is(gErr, pkgerrors.ErrInventoryFull) {
				out.Notice = "Túi đồ đã đầy, không thể nhận thưởng tuần."
				return nil
			}
			out.Notice = "Không thể nhận thưởng tuần Thí Luyện."
			return gErr
		}
		out.Changes = changes
		out.OK = true
		out.Notice = "Đã nhận phần thưởng tuần Thí Luyện."
		return nil
	})
	return out
}

func (s *Service) payTrials(ctx context.Context, charID int64, st map[string]interface{}, pairs []AwardPair, unmark func()) error {
	save := func() error { return s.stateStore.Save(ctx, charID, domainfeature.FeatureTrials, st) }
	return rewards.Claim(save, func() error { return s.grantPairs(ctx, charID, pairs) }, func() error {
		unmark()
		return save()
	})
}

func (s *Service) TrialsAwardTake(ctx context.Context, charID int64) (string, bool) {
	res := s.TrialsAwardTakeDetailed(ctx, charID)
	return res.WeekKey, res.OK
}

func (s *Service) TrialsFirstKillAwardTakeDetailed(ctx context.Context, charID int64, floor int) *TrialsAwardResult {
	out := &TrialsAwardResult{}
	if !TrialsOpen() {
		out.Notice = FeatureNotOpenMessage
		return out
	}
	if floor < 1 || floor > 5 || charID <= 0 {
		out.Notice = "Ải Thí Luyện không hợp lệ."
		return out
	}
	now := s.nowFn()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()
	fKey := strconv.Itoa(floor)

	_ = s.stateStore.WithLock(charID, func() error {
		st, err := s.stateStore.Load(ctx, charID, domainfeature.FeatureTrials)
		if err != nil {
			out.Notice = "Không thể đọc dữ liệu Thí Luyện."
			return err
		}
		if s.normalizeTrialsState(st, today, weekKey) {
			_ = s.stateStore.Save(ctx, charID, domainfeature.FeatureTrials, st)
		}
		kt := stagerun.ReadStrMap(st, "kt")
		if kt[fKey] == nil {
			out.Notice = "Bạn chưa vượt qua ải Thí Luyện này."
			return nil
		}
		claimed := stagerun.ReadStrMap(st, "a")
		if claimed[fKey] != nil {
			out.Notice = "Bạn đã nhận thưởng vượt ải lần đầu rồi."
			return nil
		}
		if s.itemSvc == nil {
			claimed[fKey] = 1
			st["a"] = claimed
			st["nf"] = floor
			if err := s.payTrials(ctx, charID, st, trialsFirstKillMap[floor], func() { delete(claimed, fKey) }); err != nil {
				out.Notice = "Không thể nhận thưởng vượt ải lần đầu."
				return err
			}
		} else {
			changes, gErr := stagerun.GrantAtomic(ctx, s.itemSvc, charID, s.toRewardGrants(trialsFirstKillMap[floor]), func() error {
				claimed[fKey] = 1
				st["a"] = claimed
				st["nf"] = floor
				return s.stateStore.Save(ctx, charID, domainfeature.FeatureTrials, st)
			})
			if gErr != nil {
				if errors.Is(gErr, pkgerrors.ErrInventoryFull) {
					out.Notice = "Túi đồ đã đầy, không thể nhận thưởng."
					return nil
				}
				out.Notice = "Không thể nhận thưởng vượt ải lần đầu."
				return gErr
			}
			out.Changes = changes
		}
		out.Patch = map[string]interface{}{
			"nf": floor,
			"a":  map[string]interface{}{fKey: 1},
		}
		out.OK = true
		out.Notice = "Đã nhận thưởng qua ải lần đầu."
		return nil
	})
	return out
}

func (s *Service) TrialsFirstKillAwardTake(ctx context.Context, charID int64, floor int) (map[string]interface{}, bool) {
	res := s.TrialsFirstKillAwardTakeDetailed(ctx, charID, floor)
	return res.Patch, res.OK
}

func (s *Service) TrialsTimerAward(ctx context.Context, charID int64) map[string]interface{} {
	st, err := s.stateStore.Load(ctx, charID, domainfeature.FeatureTrials)
	if err != nil {
		return map[string]interface{}{"num": float64(0), "life": 0}
	}
	run := stagerun.ReadInt(st, "run", 0)
	endAt := stagerun.ReadInt64(st, "endAt", 0)
	if run <= 0 || endAt <= 0 {
		return map[string]interface{}{"num": float64(0), "life": 0}
	}
	rem := endAt - s.nowFn().UnixMilli()
	if rem <= 0 {
		return map[string]interface{}{"num": float64(0), "life": 0}
	}
	return map[string]interface{}{
		"num":  float64(rem),
		"life": stagerun.ReadInt(st, "life", TrialsLivesDefault),
	}
}

func (s *Service) buildNineFloorPayload(topFloor, claimed int, digits string) map[string]interface{} {
	return map[string]interface{}{
		"f": topFloor,
		"df": map[string]interface{}{
			"1": claimed,
			"2": digits,
			"3": NineFloorDailyMax,
		},
	}
}
