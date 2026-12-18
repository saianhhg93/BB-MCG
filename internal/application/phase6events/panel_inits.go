// Panel initialization state builders for Phase 6C events, reading persisted FeatureEventsPhase6C state.
package phase6events

import (
	"context"
	"fmt"

	domainchar "mcgame-server/internal/domain/character"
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
	had := st["stoneToGold"] != nil
	stg := s.ensureStoneToGold(st)
	if !had {
		s.saveState(ctx, charID, st)
	}
	return s.stoneToGoldPayload(stg)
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
	if stringFromMap(reb, "dayKey") != s.todayKey() {
		reb["dayKey"] = s.todayKey()
		reb["flag"] = 0
	}
	exp := 0
	if c := s.loadChar(ctx, charID); c != nil {
		exp, _ = c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
	}
	iInfo := map[string]interface{}{}
	idx := 0
	for _, iid := range []int{4724, 4725, 4753, 4674} {
		entry := rebateEverydayCatalog[iid]
		iInfo[itoa(idx)] = map[string]interface{}{
			"inc":    1,
			"iid":    entry.ItemID,
			"number": entry.Qty,
		}
		idx++
	}
	nowMs := s.nowFn().UnixMilli()
	return map[string]interface{}{
		"conf": map[string]interface{}{
			"start":  nowMs - 86400000,
			"end":    nowMs + 86400000*7,
			"goldnum": 100,
			"expnum":  100,
			"iInfo":  iInfo,
		},
		"data": map[string]interface{}{
			"flag": intFromMap(reb, "flag", 0),
			"day":  s.todayKey(),
		},
		"exp": exp,
	}
}

func (s *Service) InitHappyFrontLineData(ctx context.Context, charID int64) int {
	st := s.loadState(ctx, charID)
	fl := mapFromState(st, "frontline")
	return intFromMap(fl, "score", 0)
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

func (s *Service) GetWorldCupShopLimitDataTcn(ctx context.Context, charID int64) int {
	st := s.loadState(ctx, charID)
	wc := mapFromState(st, "worldCup")
	return intFromMap(wc, "freeShopLimit", 0)
}

func (s *Service) GetWeightMasterData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	return mapFromState(st, "weightMaster")
}
