// Open-sourced by BaoLT

// Pet PVE panel operations beyond floor progression: panel init (with daily
// reset), pet-group config persistence, gold-purchased extra challenges, and the
// free / gold KP exchanges. All non-challenge mutations persist the full feature
// state via UpsertCharacterFeatureState; the challengeNextFloor path stays on the
// atomic player.ppve_challenge_next_floor DB function, which shallow-merges so
// these fields survive a floor advance. Currency (gold / vàng) is mutated directly
// on the character (char.Gold) + chars.Update, matching the codebase pattern.
//
// Daily counters reset off two independent day markers so a reset is applied no
// matter which path (panel open vs. challenge) runs first on a new day:
//   - lastResetDay  governs freeTime / todayFloor (also managed by the DB function)
//   - lastDailyDay  governs goldTime / goldClgTime / awardTime / gold4awardTimeDaily
//
// Free-exchange KP magnitude is game-data driven: TBL_CARVE_AWARD row (PPVEFloor+1,
// clamped to 150) freeExchagne, mirroring the client setPPFloorAward(ppvefloor+1)
// lookup; freeKPAward falls back to ppveFreeKPAward when gameData is unwired or the
// row is missing. The gold exchange (25 vàng -> 50 KP) and the extra-challenge cost
// tiers (10, 20, then 50 for every later purchase, no daily cap) are confirmed from the
// client. Gold exchanges per day = PayExchangeTime of the current floor's row (0 below
// floor 5, +1 per 5 floors); the client shows and gates on the remaining count.
// state.freeTime counts bought turns too, so the panel gets freeTime - goldClgTime.
//
// FIX_26: PPVEData always ships p.s0..p.s7, each holding icon keys "0".."5" (carve
// id, 0 = not carved). PetPVESystem.updatePPVEPanel / pppeClick alert
// PET_PVE_PANEL[13] ("Lỗi dữ liệu, vui lòng đóng bảng mở lại") whenever
// ppveData.p["s"+index] is missing, which happened for every fresh state (p = {}).
package pet

import (
	"context"
	"errors"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	ppveKPByGoldCost  = 25
	ppveKPByGoldYield = 50
	ppveFreeKPAward   = 50
)

var ppveAddtionCost = [3]int{10, 20, 50}

var (
	ErrPPVENoGoldExchange   = errors.New("ppve: no paid exchange remaining")
	ErrPPVEInsufficientGold = errors.New("ppve: not enough gold")
	ErrPPVENoFreeExchange   = errors.New("ppve: no free exchange remaining")
	ErrPPVEServiceConfig    = errors.New("ppve: service not configured")
)

func ppveToday() string {
	return gametime.DayKey(gametime.Now())
}

type PPVEGameData interface {
	GetCarveAward(id int) *models.CarveAwardTemplate
}

func (s *PPVEService) SetGameData(g PPVEGameData) {
	if s == nil {
		return
	}
	s.gameData = g
}

func (s *PPVEService) freeKPAward(state *PPVEState) int {
	if s == nil || s.gameData == nil || state == nil {
		return ppveFreeKPAward
	}
	id := state.PPVEFloor + 1
	if id > PPVEMaxFloor {
		id = PPVEMaxFloor
	}
	if id < 1 {
		id = 1
	}
	row := s.gameData.GetCarveAward(id)
	if row == nil {
		return ppveFreeKPAward
	}
	return int(row.FreeExchagne)
}

func (s *PPVEService) saveState(ctx context.Context, charID int64, state *PPVEState) error {
	if s == nil || s.repo == nil {
		return ErrPPVEServiceConfig
	}
	return s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeaturePetPVE,
		State:       encodePPVEState(state),
	})
}

func (s *PPVEService) logRefund(charID, cost int64, err error) {
	if s == nil || s.logger == nil {
		return
	}
	s.logger.Error("ppve: gold refund failed after the panel state could not be saved",
		zap.Int64("character_id", charID),
		zap.Int64("gold", cost),
		zap.Error(err))
}

func applyPPVEDailyReset(state *PPVEState, today string) bool {
	changed := false
	if state.LastResetDay != today {
		state.FreeTime = PPVEFreeChallenges
		state.TodayFloor = -1
		state.LastResetDay = today
		changed = true
	}
	if state.LastDailyDay != today {
		state.GoldTime = 0
		state.GoldClgTime = 0
		state.AwardTime = PPVEFreeExchanges
		state.Gold4AwardTimeDaily = 0
		state.LastDailyDay = today
		changed = true
	}
	return changed
}

func (s *PPVEService) KPData(state *PPVEState) map[string]interface{} {
	return map[string]interface{}{
		"ppvefloor":           state.PPVEFloor,
		"kp":                  state.KP,
		"freeTime":            max(state.FreeTime-state.GoldClgTime, 0),
		"goldTime":            state.GoldTime,
		"goldClgTime":         state.GoldClgTime,
		"awardTime":           state.AwardTime,
		"gold4awardTimeDaily": s.goldExchangesLeft(state),
	}
}

func (s *PPVEService) goldExchangesLeft(state *PPVEState) int {
	if s == nil || s.gameData == nil || state == nil || state.PPVEFloor <= 0 {
		return 0
	}
	row := s.gameData.GetCarveAward(min(state.PPVEFloor, PPVEMaxFloor))
	if row == nil {
		return 0
	}
	return max(int(row.PayExchangeTime)-state.Gold4AwardTimeDaily, 0)
}

func (s *PPVEService) payGold(ctx context.Context, charID, cost int64) (func(), error) {
	char, err := s.chars.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char == nil {
		return nil, ErrPPVEServiceConfig
	}
	if char.Gold < cost {
		return nil, ErrPPVEInsufficientGold
	}
	char.Gold -= cost
	if err := s.chars.Update(ctx, char); err != nil {
		return nil, err
	}
	return func() {
		char.Gold += cost
		if err := s.chars.Update(ctx, char); err != nil {
			s.logRefund(charID, cost, err)
		}
	}, nil
}

func (s *PPVEService) PPVEData(state *PPVEState) map[string]interface{} {
	p := normalizePPVEParts(state.P)
	config := state.PPVEConfig
	if config == nil {
		config = map[string]interface{}{}
	}
	return map[string]interface{}{
		"p":          p,
		"mlv":        state.MasterLevel,
		"ppveConfig": config,
	}
}

func (s *PPVEService) todayState(ctx context.Context, charID int64) (*PPVEState, bool, error) {
	state, err := s.LoadState(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	return state, applyPPVEDailyReset(state, ppveToday()), nil
}

func (s *PPVEService) InitPanel(ctx context.Context, charID int64) (*PPVEState, error) {
	defer s.lockCharacter(charID)()
	state, reset, err := s.todayState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if reset {
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, err
		}
	}
	return state, nil
}

func (s *PPVEService) SaveConfig(ctx context.Context, charID int64, config map[string]interface{}) (*PPVEState, error) {
	defer s.lockCharacter(charID)()
	state, _, err := s.todayState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if config == nil {
		config = map[string]interface{}{}
	}
	if len(config) > 0 && s.teams != nil {
		rules, err := s.duelRules(ctx, charID)
		if err != nil {
			return nil, err
		}
		if err := s.teams.CheckDuelFormation(ctx, charID, config, rules); err != nil {
			return nil, err
		}
	}
	state.PPVEConfig = config
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *PPVEService) IncreaseChallengeTime(ctx context.Context, charID int64) (*PPVEState, error) {
	defer s.lockCharacter(charID)()
	state, _, err := s.todayState(ctx, charID)
	if err != nil {
		return nil, err
	}
	state.GoldTime = max(state.GoldTime, 0)
	cost := ppveAddtionCost[min(state.GoldTime, len(ppveAddtionCost)-1)]
	refund, err := s.payGold(ctx, charID, int64(cost))
	if err != nil {
		return nil, err
	}
	state.GoldTime++
	state.GoldClgTime++
	state.FreeTime++
	if err := s.saveState(ctx, charID, state); err != nil {
		refund()
		return nil, err
	}
	return state, nil
}

func (s *PPVEService) ExchangeKPFree(ctx context.Context, charID int64) (*PPVEState, error) {
	defer s.lockCharacter(charID)()
	state, _, err := s.todayState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if state.AwardTime <= 0 {
		return nil, ErrPPVENoFreeExchange
	}
	state.AwardTime--
	state.KP += s.freeKPAward(state)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *PPVEService) ExchangeKPByGold(ctx context.Context, charID int64) (*PPVEState, error) {
	defer s.lockCharacter(charID)()
	state, _, err := s.todayState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if s.goldExchangesLeft(state) <= 0 {
		return nil, ErrPPVENoGoldExchange
	}
	refund, err := s.payGold(ctx, charID, ppveKPByGoldCost)
	if err != nil {
		return nil, err
	}
	state.Gold4AwardTimeDaily++
	state.KP += ppveKPByGoldYield
	if err := s.saveState(ctx, charID, state); err != nil {
		refund()
		return nil, err
	}
	return state, nil
}
