// Return Reward (ID 42) and New Server Activity (ID 9) domain logic with real timestamps, state keys, and rankings.
package phase6events

import (
	"context"
	"strings"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/pkg/gametime"
)

var newServerFieldLabels = map[int]string{
	0:  "exp",
	1:  "exp",
	2:  "actPoint",
	3:  "memberNum",
	4:  "pet",
	5:  "achPoint",
	6:  "money",
	7:  "expBattle",
	8:  "totalBp",
	9:  "pop",
	13: "exp",
}

func (s *Service) ensureReturnBucket(st map[string]interface{}) map[string]interface{} {
	ret := mapFromState(st, "return")
	mapFromState(ret, "returner")
	mapFromState(ret, "inviter")
	if legacyRet, ok := st["return_returner"].(map[string]interface{}); ok {
		retSub := mapFromState(ret, "returner")
		if boolFromMap(legacyRet, "giftClaimed", false) && intFromMap(retSub, "gift", 0) == 0 {
			retSub["gift"] = 1
		}
		delete(st, "return_returner")
	}
	if legacyInv, ok := st["return_inviter"].(map[string]interface{}); ok {
		invSub := mapFromState(ret, "inviter")
		if boolFromMap(legacyInv, "giftClaimed", false) && intFromMap(invSub, "gift", 0) == 0 {
			invSub["gift"] = 1
		}
		delete(st, "return_inviter")
	}
	return ret
}

func (s *Service) RecordLoginActivity(ctx context.Context, charID int64, prevLastActive time.Time) {
	if s == nil || charID <= 0 || prevLastActive.IsZero() {
		return
	}
	now := s.nowFn()
	if now.Sub(prevLastActive) < 7*24*time.Hour {
		return
	}
	st := s.loadState(ctx, charID)
	ret := s.ensureReturnBucket(st)
	retSub := mapFromState(ret, "returner")
	retSub["isReturner"] = true
	retSub["lastLoginTime"] = prevLastActive.UnixMilli()
	s.saveState(ctx, charID, st)
}

func (s *Service) GetReturnRewardConfig() map[string]interface{} {
	now := s.nowFn()
	return map[string]interface{}{
		"end":           now.Add(30 * 24 * time.Hour).UnixMilli(),
		"lastLoginTime": now.Add(-7 * 24 * time.Hour).UnixMilli(),
		"rPerPay":       100,
		"rPerReward":    20,
		"rItemId":       4724,
		"maxInvite":     5,
		"iPerPay":       100,
		"iPerReward":    10,
		"iItemId":       4725,
	}
}

func (s *Service) GetReturnRewardPayloads(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	ret := s.ensureReturnBucket(st)
	retSub := mapFromState(ret, "returner")
	invSub := mapFromState(ret, "inviter")

	isReturner := boolFromMap(retSub, "isReturner", false)
	if !isReturner {
		if char := s.loadChar(ctx, charID); char != nil && !char.LastActive.IsZero() && s.nowFn().Sub(char.LastActive) >= 7*24*time.Hour {
			isReturner = true
		}
	}

	invNum := intFromMap(invSub, "num", 0)
	if s.inviterRepo != nil {
		if cnt, err := s.inviterRepo.GetSocialInviterCount(ctx, charID); err == nil && cnt > invNum {
			invNum = cnt
		}
	}

	returnerPayload := map[string]interface{}{
		"type":       "returner",
		"isReturner": isReturner,
		"gift":       intFromMap(retSub, "gift", 0),
		"iServerId":  intFromMap(retSub, "iServerId", 1),
		"iName":      stringFromMap(retSub, "iName"),
		"pay":        intFromMap(retSub, "pay", 0),
		"gold":       intFromMap(retSub, "gold", 0),
		"serverList": []int{1},
	}
	inviterPayload := map[string]interface{}{
		"type": "inviter",
		"num":  invNum,
		"gift": intFromMap(invSub, "gift", 0),
		"pay":  intFromMap(invSub, "pay", 0),
		"gold": intFromMap(invSub, "gold", 0),
	}
	return s.GetReturnRewardConfig(), returnerPayload, inviterPayload
}

func (s *Service) GetReturnGift(ctx context.Context, charID int64, role string) (*domainchar.Character, int) {
	if role != "returner" && role != "inviter" {
		role = "returner"
	}
	st := s.loadState(ctx, charID)
	ret := s.ensureReturnBucket(st)
	char := s.loadChar(ctx, charID)
	if role == "returner" {
		retSub := mapFromState(ret, "returner")
		if !boolFromMap(retSub, "isReturner", false) || char == nil || char.Level < 50 {
			return nil, 0
		}
		if intFromMap(retSub, "gift", 0) > 0 {
			return nil, 0
		}
		retSub["gift"] = 1
		s.saveState(ctx, charID, st)
		s.grantItem(ctx, charID, 4753, 1)
		c := s.grantRewards(ctx, charID, 30000, 30000, 0, 0)
		return c, 1
	}

	invSub := mapFromState(ret, "inviter")
	num := intFromMap(invSub, "num", 0)
	if s.inviterRepo != nil {
		if cnt, err := s.inviterRepo.GetSocialInviterCount(ctx, charID); err == nil && cnt > num {
			num = cnt
		}
	}
	gift := intFromMap(invSub, "gift", 0)
	if gift >= num || gift >= 5 {
		return nil, 0
	}
	gift++
	invSub["gift"] = gift
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4725, 1)
	c := s.grantRewards(ctx, charID, 30000, 30000, 0, 0)
	return c, gift
}

func (s *Service) GetReturnReward(ctx context.Context, charID int64, role string) (*domainchar.Character, int) {
	if role != "returner" && role != "inviter" {
		role = "returner"
	}
	st := s.loadState(ctx, charID)
	ret := s.ensureReturnBucket(st)
	char := s.loadChar(ctx, charID)
	if role == "returner" {
		retSub := mapFromState(ret, "returner")
		if !boolFromMap(retSub, "isReturner", false) || char == nil || char.Level < 50 {
			return nil, 0
		}
		pay := intFromMap(retSub, "pay", 0)
		claimedGold := intFromMap(retSub, "gold", 0)
		claimable := (pay/100)*20 - claimedGold
		if claimable <= 0 {
			return nil, 0
		}
		retSub["gold"] = claimedGold + claimable
		s.saveState(ctx, charID, st)
		c := s.grantGold(ctx, charID, int64(claimable))
		return c, claimable
	}

	invSub := mapFromState(ret, "inviter")
	pay := intFromMap(invSub, "pay", 0)
	claimedGold := intFromMap(invSub, "gold", 0)
	claimable := (pay/100)*10 - claimedGold
	if claimable <= 0 {
		return nil, 0
	}
	invSub["gold"] = claimedGold + claimable
	s.saveState(ctx, charID, st)
	c := s.grantGold(ctx, charID, int64(claimable))
	return c, claimable
}

func (s *Service) serverOpenStart() time.Time {
	nowICT := gametime.InICT(s.nowFn())
	if s.configStore != nil {
		raw := strings.TrimSpace(s.configStore.ServerOpenDate())
		if raw != "" {
			if t, err := time.ParseInLocation("2006-01-02", raw, gametime.ICT); err == nil {
				return t
			}
			if t, err := time.Parse(time.RFC3339, raw); err == nil {
				return gametime.InICT(t)
			}
		}
	}
	return time.Date(nowICT.Year(), nowICT.Month(), nowICT.Day(), 0, 0, 0, 0, gametime.ICT)
}

func (s *Service) resolveNewServerMetric(ctx context.Context, char *domainchar.Character, actType int) (string, int64, int, []RankEntry) {
	label, ok := newServerFieldLabels[actType]
	if !ok {
		label = "exp"
	}
	var point int64
	rank := 0
	var top []RankEntry

	if char != nil {
		switch actType {
		case 0, 1, 13:
			point = int64(char.Level)
		case 2:
			if s.dailyActRepo != nil {
				if st, err := s.dailyActRepo.GetState(ctx, char.ID); err == nil {
					point = int64(intFromMap(st, "act", 0))
				}
			}
		case 6:
			point = char.Money + char.MoneyBind
		case 7:
			point = int64(char.Strength + char.Agility + char.Stamina + char.Intelligence + char.Spirit)
		case 8:
			point = int64(char.Attack + char.Defense + char.MagicAttack + char.MagicDefense + char.MaxHP/10 + char.MaxMP/10)
		case 9:
			point = char.Pop
		}
	}

	if s.rankingRepo != nil {
		category := label
		switch category {
		case "exp", "expBattle", "money", "pop", "totalBp", "achPoint":
			if rows, err := s.rankingRepo.ListCharacterRankings(ctx, category, 50); err == nil {
				top = rows
				if char != nil {
					for _, row := range rows {
						if row.CharacterID == char.ID {
							rank = row.Rank
							if point <= 0 && row.Score > 0 {
								point = row.Score
							}
							break
						}
					}
				}
			}
		}
	}
	return label, point, rank, top
}

func sectionThreshold(actType, idx int) int64 {
	if actType == 13 {
		return int64(40 + idx*20)
	}
	return int64(100 * (idx + 1))
}

func (s *Service) GetActAwardInfo(ctx context.Context, charID int64, actType int) map[string]interface{} {
	st := s.loadState(ctx, charID)
	act := mapFromState(st, "actAward")
	taken := mapFromState(act, "taken_"+itoa(actType))
	char := s.loadChar(ctx, charID)
	label, point, rank, top := s.resolveNewServerMetric(ctx, char, actType)

	openStart := s.serverOpenStart()
	endTime := openStart.Add(7 * 24 * time.Hour)
	closeTime := openStart.Add(8 * 24 * time.Hour)
	inWindow := !s.nowFn().After(endTime)

	rows := map[string]interface{}{}
	for i := 0; i < 4; i++ {
		k := itoa(i)
		isTaken := boolFromMap(taken, k, false)
		limit := sectionThreshold(actType, i)
		rowKey := "Hạng " + itoa(i+1)
		rowVal := itoa(int(limit))
		if i < len(top) {
			rowKey = top[i].Name
			rowVal = itoa(int(top[i].Score))
		}
		canTake := !isTaken && inWindow && point >= limit
		rows[k] = map[string]interface{}{
			"limit":    limit,
			"value":    rowVal,
			"key":      rowKey,
			"remain":   1,
			"total":    1,
			"end":      endTime.UnixMilli(),
			"goldbind": 0,
			"isTaken":  isTaken,
			"canTake":  canTake,
			"award": []interface{}{
				map[string]interface{}{"itemId": 4724 + i, "itemType": 29, "stackNum": i + 1, "iconCode": 0},
			},
		}
	}
	rankTaken := boolFromMap(act, "rankTaken_"+itoa(actType), false)
	rankEligible := !rankTaken && inWindow && ((rank >= 1 && rank <= 10) || point >= 100)
	return map[string]interface{}{
		"type": actType,
		"myInfo": map[string]interface{}{
			"rank":      rank,
			"showRank":  true,
			"label":     label,
			"point":     point,
			"startTime": openStart.UnixMilli(),
			"endTime":   endTime.UnixMilli(),
			"awardTime": s.nowFn().UnixMilli(),
			"closeTime": closeTime.UnixMilli(),
			"isTaken":   rankTaken,
			"canTake":   rankEligible,
		},
		"actInfo": rows,
	}
}

func (s *Service) TakeActRankAward(ctx context.Context, charID int64, actType int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	act := mapFromState(st, "actAward")
	rankKey := "rankTaken_" + itoa(actType)
	if boolFromMap(act, rankKey, false) {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	char := s.loadChar(ctx, charID)
	_, point, rank, _ := s.resolveNewServerMetric(ctx, char, actType)
	inWindow := !s.nowFn().After(s.serverOpenStart().Add(7 * 24 * time.Hour))
	if !inWindow || ((rank < 1 || rank > 10) && point < 100) {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	act[rankKey] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4753, 2)
	c := s.grantRewards(ctx, charID, 50000, 30000, 0, 0)
	return c, s.GetActAwardInfo(ctx, charID, actType)
}

func (s *Service) TakeSectionAward(ctx context.Context, charID int64, actType, sectionIdx int) (*domainchar.Character, map[string]interface{}) {
	if sectionIdx < 0 || sectionIdx >= 4 {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	st := s.loadState(ctx, charID)
	act := mapFromState(st, "actAward")
	taken := mapFromState(act, "taken_"+itoa(actType))
	idxKey := itoa(sectionIdx)
	if boolFromMap(taken, idxKey, false) {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	char := s.loadChar(ctx, charID)
	_, point, _, _ := s.resolveNewServerMetric(ctx, char, actType)
	inWindow := !s.nowFn().After(s.serverOpenStart().Add(7 * 24 * time.Hour))
	if !inWindow || point < sectionThreshold(actType, sectionIdx) {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	taken[idxKey] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724+sectionIdx, sectionIdx+1)
	c := s.grantRewards(ctx, charID, 15000, 15000, 0, 0)
	return c, s.GetActAwardInfo(ctx, charID, actType)
}
