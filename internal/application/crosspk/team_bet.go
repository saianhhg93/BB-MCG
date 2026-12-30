// Team Cross PK panel state builder and spectator betting flows (ID 32).
package crosspk

import (
	"context"
	"errors"
	"strconv"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

const teamServerOSID = 1

func (s *Service) GetTeamPanelData(ctx context.Context, charID int64) map[string]interface{} {
	s.mu.RLock()
	team := s.localTeams[charID]
	s.mu.RUnlock()

	enroll := map[string]interface{}{"type": 0, "tName": ""}
	if team != nil {
		enroll["type"] = team.Status
		enroll["tName"] = team.TeamName
	}

	awards := make([]interface{}, 0, 8)
	for idx := 1; idx <= 8; idx++ {
		itemIdx := 0
		if idx <= 2 {
			itemIdx = 2
		} else if idx <= 5 {
			itemIdx = 1
		}
		awards = append(awards, map[string]interface{}{
			strconv.Itoa(WorshipAwardItems[itemIdx]): 1,
		})
	}

	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossPK)
	votes := s.ListVotes(ctx)
	betData := s.GetBetData(ctx)
	groupMap := map[string]interface{}{}
	if s.repo != nil {
		if rows, err := s.repo.ListCrossPKVotes(ctx, s.SeasonKey()); err == nil {
			for _, r := range rows {
				g := r.GroupCode
				if g == "" {
					g = "A"
				}
				arr, _ := groupMap[g].([]interface{})
				arr = append(arr, map[string]interface{}{
					"tid":   r.TeamID,
					"tName": r.TeamName,
					"votes": r.Votes,
				})
				groupMap[g] = arr
			}
		}
	}

	return map[string]interface{}{
		"oid":      teamServerOSID,
		"nextb":    s.nowFn().UnixMilli() + 3600000,
		"betOpen":  true,
		"awards":   awards,
		"awardMap": []interface{}{1, 3, 4, 9},
		"betAwardsItems": []interface{}{
			[]interface{}{1000, 3980},
			[]interface{}{5000, 3981},
			[]interface{}{10000, 3982},
		},
		"group":      "A",
		"groupVotes": groupMap,
		"state":      1,
		"enroll":     enroll,
		"pk":         map[string]interface{}{},
		"finalPk":    map[string]interface{}{},
		"votes":      votes,
		"betData":    betData,
		"basicGet":   st["bet_basic_"+s.SeasonKey()] == true,
	}
}

func (s *Service) TeamCrossPKBetOne(ctx context.Context, charID int64, bid, num int, targetTeamID int64) (*domainchar.Character, map[string]interface{}) {
	if s.charRepo == nil || charID <= 0 || num <= 0 || targetTeamID <= 0 {
		return nil, map[string]interface{}{"flag": false, "data": 1}
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, map[string]interface{}{"flag": false, "data": 1}
	}
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossPK)
	bets := mapFromCrossState(st, "bets_"+s.SeasonKey())
	key := strconv.FormatInt(targetTeamID, 10)
	bets[key] = intFromState(bets, key, 0) + num
	st["bet_bid"] = bid
	err = rewards.Settle(ctx, s.charRepo, char, paySilver(int64(num)*10000), func() error {
		return s.saveFeature(ctx, charID, domainfeature.FeatureCrossPK, st)
	})
	switch {
	case errors.Is(err, rewards.ErrCannotPay):
		return char, map[string]interface{}{"flag": false, "data": 2}
	case err != nil:
		s.logger.Error("cross pk bet refunded", zap.Int64("char_id", charID), zap.Error(err))
		return char, map[string]interface{}{"flag": false, "data": 1}
	}
	return char, map[string]interface{}{"flag": true, "tid": targetTeamID, "num": bets[key]}
}

func (s *Service) TeamCrossPKGetTeamBetData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossPK)
	bets := mapFromCrossState(st, "bets_"+s.SeasonKey())
	bet := s.GetBetData(ctx)
	bet["data"] = bets
	bet["basicGet"] = st["bet_basic_"+s.SeasonKey()] == true
	bet["finalGet"] = st["bet_final_"+s.SeasonKey()] == true
	return bet
}

func (s *Service) TeamCrossPKBetClaimBasic(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	return s.claimTeamBetAward(ctx, charID, "bet_basic_", 20000, WorshipAwardItems[0])
}

func (s *Service) TeamCrossPKBetClaimFinal(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	return s.claimTeamBetAward(ctx, charID, "bet_final_", 50000, WorshipAwardItems[1])
}

func (s *Service) claimTeamBetAward(ctx context.Context, charID int64, prefix string, silver int64, itemID int) (*domainchar.Character, map[string]interface{}) {
	if s.charRepo == nil || charID <= 0 {
		return nil, map[string]interface{}{"flag": false}
	}
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossPK)
	bets := mapFromCrossState(st, "bets_"+s.SeasonKey())
	if len(bets) == 0 {
		return nil, map[string]interface{}{"flag": false}
	}
	claimKey := prefix + s.SeasonKey()
	if claimed, _ := st[claimKey].(bool); claimed {
		return nil, map[string]interface{}{"flag": false}
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, map[string]interface{}{"flag": false}
	}
	err = s.payClaim(ctx, char, st, claimKey, itemID, func(c *domainchar.Character) error {
		c.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, silver)
		return nil
	})
	if err != nil {
		return nil, map[string]interface{}{"flag": false}
	}
	return char, map[string]interface{}{"flag": true}
}

func mapFromCrossState(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
		return sub
	}
	sub := map[string]interface{}{}
	m[key] = sub
	return sub
}

func intFromState(m map[string]interface{}, key string, def int) int {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	return def
}
