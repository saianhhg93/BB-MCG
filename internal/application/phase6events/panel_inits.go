// Panel initialization state builders for Phase 6C events, reading persisted FeatureEventsPhase6C state.
package phase6events

import (
	"context"
	"fmt"

	"mcgame-server/pkg/gametime"
)

func (s *Service) dayStamp() string {
	now := gametime.InICT(s.nowFn())
	return fmt.Sprintf("%d|%d|%d", int(now.Month()), now.Day(), now.Year()%10)
}

func (s *Service) InitPlayerWaWaData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	ww := s.ensureWaWa(st)
	return map[string]interface{}{
		"coin":    intFromMap(ww, "coin", 0),
		"freeNum": intFromMap(ww, "freeNum", 0),
		"buyNum":  intFromMap(ww, "buyNum", 0),
		"score":   intFromMap(ww, "score", 0),
		"times":   intFromMap(ww, "times", 0),
		"exp":     intFromMap(ww, "exp", 0),
		"items":   ww["items"],
		"machine": intFromMap(ww, "machine", 0),
	}
}

func (s *Service) InitMonthWelfarePanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mw := s.ensureMonthWelfare(st)
	bought := 0
	if boolFromMap(mw, "gained", false) {
		bought = 1
	}
	return map[string]interface{}{
		"buy":       bought,
		"day":       s.dayStamp(),
		"bag":       decodeBag(mw["bag"]),
		"totalCost": intFromMap(mw, "totalCost", 0),
		"zk":        s.buildMonthWelfareZK(mw),
	}
}

func (s *Service) InitStoneToGoldActData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	stg := mapFromState(st, "stoneToGold")
	left := intFromMap(stg, "left", 5)
	flag := 0
	if left > 0 {
		flag = 1
	}
	return map[string]interface{}{
		"day":  s.dayStamp(),
		"flag": flag,
		"num":  left,
	}
}

func (s *Service) InitMoJinActData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mj := mapFromState(st, "moJin")
	return map[string]interface{}{
		"day":  s.dayStamp(),
		"flag": intFromMap(mj, "flag", 1),
		"num":  intFromMap(mj, "chip", 0),
	}
}

func (s *Service) InitManJiuJianPanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mjj := mapFromState(st, "mjj")
	return map[string]interface{}{
		"day":   s.dayStamp(),
		"time":  intFromMap(mjj, "time", 0),
		"items": mapFromState(mjj, "items"),
	}
}

func (s *Service) InitJuHuaSuanData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	jhs := mapFromState(st, "jhs")
	return map[string]interface{}{
		"day":    s.dayStamp(),
		"buyNum": len(jhs),
		"items":  jhs,
	}
}

func (s *Service) InitRebateEverydayPanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	reb := mapFromState(st, "rebate")
	return map[string]interface{}{
		"v":    intFromMap(reb, "v", 0),
		"day":  s.dayStamp(),
		"flag": intFromMap(reb, "flag", 0),
	}
}

func (s *Service) InitHappyFrontLineData(ctx context.Context, charID int64) int {
	st := s.loadState(ctx, charID)
	fl := mapFromState(st, "frontline")
	return intFromMap(fl, "score", 0)
}

func (s *Service) InitNineFloorPanel(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	nf := mapFromState(st, "nineFloor")
	lastDay := stringFromMap(nf, "lastGetTime")
	if lastDay == "" {
		lastDay = s.dayStamp()
	}
	return map[string]interface{}{
		"floor":       intFromMap(nf, "floor", 0),
		"currentF":    intFromMap(nf, "currentF", 0),
		"lastGetTime": lastDay,
	}
}

func (s *Service) InitCardPlayPanel(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	cp := mapFromState(st, "cardPlay")
	return map[string]interface{}{
		"day":  s.dayStamp(),
		"time": intFromMap(cp, "time", 0),
		"max":  intFromMap(cp, "max", 3),
	}
}

func (s *Service) ExtractCardActivityGetData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	ec := mapFromState(st, "extractCard")
	return map[string]interface{}{
		"day":  s.dayStamp(),
		"left": intFromMap(ec, "left", 10),
		"data": ec,
	}
}

func (s *Service) UpdateAnniversaryCrossRank(ctx context.Context) map[string]interface{} {
	out := map[string]interface{}{}
	if s.eventRepo == nil {
		return out
	}
	if rows, err := s.eventRepo.ListEventBroadcasts(ctx, "anni", 10); err == nil {
		list := make([]interface{}, 0, len(rows))
		for _, r := range rows {
			list = append(list, map[string]interface{}{"c": r.CharName, "i": r.II})
		}
		out["list"] = list
	}
	return out
}

func (s *Service) GetGrouponInfo(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	gr := mapFromState(st, "groupon")
	conf := map[string]interface{}{"day": s.dayStamp()}
	return conf, gr
}

func (s *Service) GetReturnRewardInfo(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	ret := mapFromState(st, "return")
	flag := 0
	if boolFromMap(ret, "rewardClaimed", false) {
		flag = 1
	}
	return map[string]interface{}{
		"flag": flag,
		"data": ret,
		"time": s.nowFn().UnixMilli(),
	}
}

func (s *Service) GetWelfareData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mw := s.ensureMonthWelfare(st)
	return map[string]interface{}{
		"day":       s.dayStamp(),
		"totalCost": intFromMap(mw, "totalCost", 0),
		"bag":       decodeBag(mw["bag"]),
	}
}

func (s *Service) TrialsPanelInit(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	tr := mapFromState(st, "trials")
	return map[string]interface{}{
		"n":  intFromMap(tr, "n", 0),
		"t":  s.nowFn().UnixMilli(),
		"m":  intFromMap(tr, "m", 0),
		"ut": s.dayStamp(),
		"a":  mapFromState(tr, "a"),
		"kt": mapFromState(tr, "kt"),
		"at": s.dayStamp(),
		"sc": mapFromState(tr, "sc"),
		"nf": intFromMap(tr, "nf", 0),
	}
}

func (s *Service) GetWorldCupShopLimitDataTcn(ctx context.Context, charID int64) int {
	st := s.loadState(ctx, charID)
	wc := mapFromState(st, "worldCup")
	return intFromMap(wc, "freeShopLimit", 0)
}

func (s *Service) GetWeightMasterData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	return mapFromState(st, "weightMaster")
}
