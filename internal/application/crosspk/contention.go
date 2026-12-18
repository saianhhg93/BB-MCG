// Cross Contention application logic: daily PVE/PVP quotas, 10m cooldown, linked-list members DTO, and awards.
package crosspk

import (
	"context"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	ContentionPVEMax      = 20
	ContentionPVPMax      = 25
	ContentionCooldownMs  = int64(600000)
	ContentionBuyCountGld = int64(200)
	ContentionClearCDGold = int64(10)
	ContentionMaxAreas    = 100
	ContentionWinActGrant = 5
	ContentionServerOSID  = 1
)

func BuildMembersLinkedList(members []domainpk.ContentionMember) interface{} {
	if len(members) == 0 {
		return nil
	}
	var head map[string]interface{}
	for i := len(members) - 1; i >= 0; i-- {
		m := members[i]
		head = map[string]interface{}{
			"obj":      m.CID,
			"cname":    m.CName,
			"level":    m.Level,
			"iconCode": m.IconCode,
			"next":     head,
		}
	}
	return map[string]interface{}{
		"head": head,
		"tail": nil,
		"len":  len(members),
	}
}

func (s *Service) ContentionFlagDTO(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossContention)
	today := gametime.DayKey(s.nowFn())
	ensureMode := func(prefix string, baseValid int) map[string]interface{} {
		day, _ := st[prefix+"_day"].(string)
		validNum := intFromState(st, prefix+"_valid", baseValid)
		fightNum := intFromState(st, prefix+"_fight", 0)
		cdNum := intFromState(st, prefix+"_cdnum", 1)
		fightTime := int64FromState(st, prefix+"_ftime", 0)
		if day != today {
			validNum = baseValid
			fightNum = 0
			cdNum = 1
			fightTime = 0
		}
		return map[string]interface{}{
			"timenow":   today,
			"timestr":   today,
			"validnum":  validNum,
			"fightnum":  fightNum,
			"cdnum":     cdNum,
			"fighttime": float64(fightTime),
		}
	}
	return map[string]interface{}{
		"PVE": ensureMode("pve", ContentionPVEMax),
		"PVP": ensureMode("pvp", ContentionPVPMax),
	}
}

func (s *Service) FightContentionPoint(ctx context.Context, charID int64, mapID, areaID int, isPVE, isBoss bool) (*domainchar.Character, map[string]interface{}, map[string]interface{}, bool) {
	if s.charRepo == nil || charID <= 0 || mapID <= 0 || areaID < 1 || areaID > ContentionMaxAreas {
		return nil, nil, nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, nil, false
	}
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossContention)
	today := gametime.DayKey(s.nowFn())
	prefix := "pvp"
	baseMax := ContentionPVPMax
	if isPVE {
		prefix = "pve"
		baseMax = ContentionPVEMax
	}
	if day, _ := st[prefix+"_day"].(string); day != today {
		st[prefix+"_day"] = today
		st[prefix+"_valid"] = baseMax
		st[prefix+"_fight"] = 0
		st[prefix+"_cdnum"] = 1
		st[prefix+"_ftime"] = int64(0)
	}
	validNum := intFromState(st, prefix+"_valid", baseMax)
	fightNum := intFromState(st, prefix+"_fight", 0)
	if fightNum >= validNum {
		return char, nil, nil, false
	}
	nowMs := s.nowFn().UnixMilli()
	cdNum := intFromState(st, prefix+"_cdnum", 1)
	lastFight := int64FromState(st, prefix+"_ftime", 0)
	if cdNum == 0 && lastFight > 0 && nowMs < lastFight+ContentionCooldownMs {
		return char, nil, nil, false
	}

	st[prefix+"_fight"] = fightNum + 1
	st[prefix+"_cdnum"] = 0
	st[prefix+"_ftime"] = nowMs

	playerPower := char.Level*100 + char.Attack + char.Defense + char.MagicAttack + char.MagicDefense
	defenderPower := areaID * 100
	if isBoss {
		defenderPower += 3000
	}
	won := char.Level >= 50 && playerPower >= defenderPower

	if won {
		if !isBoss {
			st["score_win"] = intFromState(st, "score_win", 0) + 1
			st["first_available"] = true
			st["score_available"] = true
			st["time_available"] = true
		}
		_ = char.AddCurrency(domainchar.CurrencyGroupPvpMedal, ContentionWinActGrant)
	}
	_ = s.charRepo.Update(ctx, char)
	s.saveFeature(ctx, charID, domainfeature.FeatureCrossContention, st)

	if won {
		pt := domainpk.CrossContentionPoint{
			MapID:  mapID,
			AreaID: areaID,
			OSID:   ContentionServerOSID,
			State1: 1,
			State2: 0,
			Members: []domainpk.ContentionMember{{
				CID:   charID,
				CName: char.Name,
				Level: char.Level,
			}},
			OccupiedAt: s.nowFn(),
		}
		if s.repo != nil {
			_ = s.repo.UpsertCrossContentionPoint(ctx, pt)
		}
	}
	battleInfo := map[string]interface{}{
		"om":    map[string]interface{}{"leader": char.Name, "members": []string{char.Name}},
		"bm":    map[string]interface{}{"leader": char.Name},
		"t":     float64(nowMs),
		"mid":   mapID,
		"rid":   areaID,
		"bosid": ContentionServerOSID,
		"win":   won,
	}
	s.mu.Lock()
	s.battleLogs = append(s.battleLogs, battleInfo)
	if len(s.battleLogs) > 50 {
		s.battleLogs = s.battleLogs[len(s.battleLogs)-50:]
	}
	s.mu.Unlock()
	return char, battleInfo, s.ContentionSingleStateDTO(ctx, mapID), won
}

func (s *Service) GiveUpContentionPoint(ctx context.Context, charID int64, mapID, areaID int) (map[string]interface{}, bool) {
	if s.repo == nil || mapID <= 0 || areaID <= 0 {
		return map[string]interface{}{"flag": true}, true
	}
	pts, err := s.repo.ListCrossContentionMap(ctx, mapID)
	if err != nil {
		return map[string]interface{}{"flag": false, "data": 138}, false
	}
	for _, pt := range pts {
		if pt.AreaID != areaID {
			continue
		}
		kept := make([]domainpk.ContentionMember, 0, len(pt.Members))
		for _, m := range pt.Members {
			if m.CID != charID {
				kept = append(kept, m)
			}
		}
		pt.Members = kept
		if len(kept) == 0 {
			pt.OSID = 0
			pt.State1 = 0
		}
		_ = s.repo.UpsertCrossContentionPoint(ctx, pt)
		return map[string]interface{}{"flag": true}, true
	}
	return map[string]interface{}{"flag": true}, true
}

func (s *Service) ContentionSingleStateDTO(ctx context.Context, mapID int) map[string]interface{} {
	mData := map[string]interface{}{
		"osid":  ContentionServerOSID,
		"fosid": ContentionServerOSID,
	}
	if s.repo != nil && mapID > 0 {
		if pts, err := s.repo.ListCrossContentionMap(ctx, mapID); err == nil {
			for _, pt := range pts {
				ll := BuildMembersLinkedList(pt.Members)
				mData[strconv.Itoa(pt.AreaID)] = map[string]interface{}{
					"state1":   pt.State1,
					"state2":   pt.State2,
					"members":  ll,
					"osid":     pt.OSID,
					"bmembers": nil,
					"bosid":    0,
					"ptime":    float64(pt.OccupiedAt.UnixMilli()),
					"btime":    0,
					"pnid":     pt.AreaID,
					"rid":      map[string]interface{}{"nid": pt.AreaID, "p": 1},
				}
			}
		}
	}
	return map[string]interface{}{
		"mid":                mapID,
		"osid":               ContentionServerOSID,
		"lvlType":            4,
		"original_server_id": ContentionServerOSID,
		"mData":              mData,
	}
}

func (s *Service) ClaimContentionAward(ctx context.Context, charID int64, kind string, failCode int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossContention)
	flagKey := kind + "_available"
	if avail, _ := st[flagKey].(bool); !avail {
		return nil, map[string]interface{}{"flag": false, "data": failCode}
	}
	if s.charRepo == nil {
		return nil, map[string]interface{}{"flag": false, "data": failCode}
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, map[string]interface{}{"flag": false, "data": failCode}
	}
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, 25000)
	_ = char.AddCurrency(domainchar.CurrencyGroupPvpMedal, 5)
	_ = s.charRepo.Update(ctx, char)
	st[flagKey] = false
	s.saveFeature(ctx, charID, domainfeature.FeatureCrossContention, st)
	return char, map[string]interface{}{"flag": true}
}

func (s *Service) MinusMoneyForContention(ctx context.Context, charID int64, opType int, isPVE bool) (*domainchar.Character, map[string]interface{}, bool) {
	if s.charRepo == nil || charID <= 0 {
		return nil, nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, false
	}
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossContention)
	prefix := "pvp"
	baseMax := ContentionPVPMax
	if isPVE {
		prefix = "pve"
		baseMax = ContentionPVEMax
	}
	today := gametime.DayKey(s.nowFn())
	if day, _ := st[prefix+"_day"].(string); day != today {
		st[prefix+"_day"] = today
		st[prefix+"_valid"] = baseMax
		st[prefix+"_fight"] = 0
		st[prefix+"_cdnum"] = 1
		st[prefix+"_ftime"] = int64(0)
	}
	if opType == -1 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, ContentionBuyCountGld); err != nil {
			return char, nil, false
		}
		st[prefix+"_valid"] = intFromState(st, prefix+"_valid", baseMax) + 1
	} else if opType == -2 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, ContentionClearCDGold); err != nil {
			return char, nil, false
		}
		st[prefix+"_cdnum"] = 1
		st[prefix+"_ftime"] = int64(0)
	} else {
		return char, nil, false
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return char, nil, false
	}
	s.saveFeature(ctx, charID, domainfeature.FeatureCrossContention, st)
	return char, s.ContentionFlagDTO(ctx, charID), true
}

func (s *Service) ContentionBattleLogs() []interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]interface{}, 0, len(s.battleLogs))
	for _, entry := range s.battleLogs {
		out = append(out, entry)
	}
	return out
}

func (s *Service) ContentionTotalStateDTO(ctx context.Context, charID int64) map[string]interface{} {
	flag := s.ContentionFlagDTO(ctx, charID)
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossContention)
	return map[string]interface{}{
		"own":                []interface{}{},
		"ownInfo":            map[string]interface{}{},
		"my":                 map[string]interface{}{"score": intFromState(st, "score_win", 0)},
		"boss":               map[string]interface{}{},
		"born":               ContentionServerOSID,
		"unit":               1,
		"lvlType":            4,
		"originalServerId":   ContentionServerOSID,
		"original_server_id": ContentionServerOSID,
		"open":               true,
		"giveup":             map[string]interface{}{},
		"flag":               flag,
		"bf":                 map[string]interface{}{},
	}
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

func int64FromState(m map[string]interface{}, key string, def int64) int64 {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	}
	return def
}
