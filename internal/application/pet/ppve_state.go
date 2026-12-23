// Pet PVE feature state codec: defaults, jsonb decode/encode and numeric coercion.
package pet

func defaultPPVEState() *PPVEState {
	return &PPVEState{
		PPVEFloor:           0,
		TodayFloor:          -1,
		KP:                  0,
		FreeTime:            PPVEFreeChallenges,
		GoldTime:            0,
		GoldClgTime:         0,
		AwardTime:           PPVEFreeExchanges,
		Gold4AwardTimeDaily: 0,
		MasterLevel:         0,
		LastResetDay:        "",
		LastDailyDay:        "",
		P:                   map[string]interface{}{},
		PPVEConfig:          map[string]interface{}{},
	}
}

func decodePPVEState(m map[string]interface{}) *PPVEState {
	s := defaultPPVEState()
	if v, ok := m["ppvefloor"]; ok {
		if n, ok := toInt(v); ok {
			s.PPVEFloor = n
		}
	}
	if v, ok := m["todayFloor"]; ok {
		if n, ok := toInt(v); ok {
			s.TodayFloor = n
		}
	}
	if v, ok := m["kp"]; ok {
		if n, ok := toInt(v); ok {
			s.KP = n
		}
	}
	if v, ok := m["freeTime"]; ok {
		if n, ok := toInt(v); ok {
			s.FreeTime = n
		}
	}
	if v, ok := m["goldTime"]; ok {
		if n, ok := toInt(v); ok {
			s.GoldTime = n
		}
	}
	if v, ok := m["goldClgTime"]; ok {
		if n, ok := toInt(v); ok {
			s.GoldClgTime = n
		}
	}
	if v, ok := m["awardTime"]; ok {
		if n, ok := toInt(v); ok {
			s.AwardTime = n
		}
	}
	if v, ok := m["gold4awardTimeDaily"]; ok {
		if n, ok := toInt(v); ok {
			s.Gold4AwardTimeDaily = n
		}
	}
	if v, ok := m["mlv"]; ok {
		if n, ok := toInt(v); ok {
			s.MasterLevel = n
		}
	}
	if v, ok := m["lastResetDay"]; ok {
		if str, ok := v.(string); ok {
			s.LastResetDay = str
		}
	}
	if v, ok := m["lastDailyDay"]; ok {
		if str, ok := v.(string); ok {
			s.LastDailyDay = str
		}
	}
	if v, ok := m["p"]; ok {
		if mp, ok := v.(map[string]interface{}); ok {
			s.P = mp
		}
	}
	if v, ok := m["ppveConfig"]; ok {
		if mp, ok := v.(map[string]interface{}); ok {
			s.PPVEConfig = mp
		}
	}
	return s
}

func encodePPVEState(s *PPVEState) map[string]interface{} {
	p := s.P
	if p == nil {
		p = map[string]interface{}{}
	}
	config := s.PPVEConfig
	if config == nil {
		config = map[string]interface{}{}
	}
	return map[string]interface{}{
		"ppvefloor":           s.PPVEFloor,
		"todayFloor":          s.TodayFloor,
		"kp":                  s.KP,
		"freeTime":            s.FreeTime,
		"goldTime":            s.GoldTime,
		"goldClgTime":         s.GoldClgTime,
		"awardTime":           s.AwardTime,
		"gold4awardTimeDaily": s.Gold4AwardTimeDaily,
		"mlv":                 s.MasterLevel,
		"lastResetDay":        s.LastResetDay,
		"lastDailyDay":        s.LastDailyDay,
		"p":                   p,
		"ppveConfig":          config,
	}
}

func toInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	}
	return 0, false
}
