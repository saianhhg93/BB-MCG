// MCZD pet team arena (5 RPCs): a day has five fights, more can be bought, and a fight without a turn left pays nothing.
package phase6events

import (
	"context"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/pkg/gametime"
)

const (
	mczdStarted     = 1
	mczdNoTimesLeft = 2
)

func (s *Service) ensureMCZD(st map[string]interface{}, charID int64) map[string]interface{} {
	mz := mapFromState(st, "mczd")
	if mz["conf1"] == nil {
		conf1 := map[string]interface{}{}
		for pos := 5; pos <= 9; pos++ {
			conf1[itoa(pos)] = map[string]interface{}{
				"pid":     0,
				"pos":     pos,
				"cmdList": []interface{}{},
			}
		}
		mz["cid"] = charID
		mz["conf1"] = conf1
		mz["purchases"] = 0
		mz["myregion"] = 0
		mz["type"] = 1
		mz["allpnt"] = 0
		mz["alltimes"] = 5
		mz["totaltimes"] = 0
	}
	today := s.todayKey()
	if stringFromMap(mz, "dayKey") != today {
		mz["dayKey"] = today
		mz["todaypnt"] = 0
		mz["mytimes"] = 5
		mz["purchases"] = 0
	}
	return mz
}

func (s *Service) GetMCZDData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	had := st["mczd"] != nil
	mz := s.ensureMCZD(st, charID)
	if !had {
		s.saveState(ctx, charID, st)
	}
	now := gametime.InICT(s.nowFn())
	return map[string]interface{}{
		"start":         now.Format("2006-01-02 15:04:05"),
		"end":           now.Add(7 * 24 * time.Hour).Format("2006-01-02 15:04:05"),
		"mczdTodayRank": map[string]interface{}{},
		"mczdAllRank":   map[string]interface{}{},
		"todayMyRank":   -1,
		"allMyRank":     -1,
		"flag": map[string]interface{}{
			"myregion":        intFromMap(mz, "myregion", 0),
			"type":            intFromMap(mz, "type", 1),
			"todaypnt":        intFromMap(mz, "todaypnt", 0),
			"allpnt":          intFromMap(mz, "allpnt", 0),
			"mytimes":         intFromMap(mz, "mytimes", 5),
			"alltimes":        intFromMap(mz, "alltimes", 5),
			"myPurchaseTimes": intFromMap(mz, "purchases", 0),
			"totaltimes":      intFromMap(mz, "totaltimes", 0),
		},
	}
}

func (s *Service) GetMCZDConf(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mz := s.ensureMCZD(st, charID)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"cid":   charID,
		"conf1": mz["conf1"],
	}
}

func (s *Service) UpdateMCZDConf(ctx context.Context, charID int64, conf map[string]interface{}) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mz := s.ensureMCZD(st, charID)
	if conf != nil {
		mz["conf1"] = conf
		s.saveState(ctx, charID, st)
	}
	return map[string]interface{}{"f": true}
}

func (s *Service) StartFightMCZD(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, map[string]interface{}) {
	o := s.open(ctx, charID)
	mz := s.ensureMCZD(o.state, charID)
	times := intFromMap(mz, "mytimes", 5)
	if times <= 0 {
		return nil, map[string]interface{}{"r": mczdNoTimesLeft}, nil
	}
	mz["mytimes"] = times - 1
	roundNo := intFromMap(mz, "roundNo", 0) + 1
	mz["roundNo"] = roundNo
	charLevel := 50
	if ch := o.who(); ch != nil && ch.Level > 0 {
		charLevel = ch.Level
	}
	list := map[string]interface{}{}
	wins := 0
	for pos := 5; pos <= 9; pos++ {
		bid := "mczd-" + itoa(int(charID)) + "-" + itoa(roundNo) + "-" + itoa(pos)
		won := simulateMCZDRound(bid, charID, pos, charLevel)
		resCode := 2
		if won {
			resCode = 1
			wins++
		}
		list[itoa(pos)] = map[string]interface{}{
			"result": resCode,
			"bid":    bid,
		}
	}
	ptsGain := wins * 4
	if ptsGain <= 0 {
		ptsGain = 2
	}
	mz["todaypnt"] = intFromMap(mz, "todaypnt", 0) + ptsGain
	mz["allpnt"] = intFromMap(mz, "allpnt", 0) + ptsGain
	mz["totaltimes"] = intFromMap(mz, "totaltimes", 0) + 1
	o.earn(int64(wins)*5000, int64(wins)*4000, 0, 0)
	if !o.commit() {
		return o.char, map[string]interface{}{"r": mczdStarted}, nil
	}
	isWin := 0
	if wins >= 3 {
		isWin = 1
	}
	return o.char, map[string]interface{}{"r": mczdStarted}, map[string]interface{}{
		"cid":   charID,
		"cpt":   o.char.Name,
		"gname": "",
		"iswin": isWin,
		"list":  list,
	}
}

func (s *Service) ReplayMCZDFight(_ context.Context, bid string) bool {
	_, _, ok := s.GetMCZDReplay(bid)
	return ok
}

func (s *Service) MCZDAddMoreTime(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	if o.pay(50) {
		mz := s.ensureMCZD(o.state, charID)
		mz["purchases"] = intFromMap(mz, "purchases", 0) + 1
		mz["mytimes"] = intFromMap(mz, "mytimes", 0) + 5
		o.commit()
	}
	return o.char, map[string]interface{}{
		"cid":             charID,
		"myPurchaseTimes": intFromMap(s.ensureMCZD(o.state, charID), "purchases", 0),
	}
}
