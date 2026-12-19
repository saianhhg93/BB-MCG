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
	nowMs := s.nowFn().UnixMilli()
	return map[string]interface{}{
		"rr": 1,
		"idata": map[string]interface{}{
			"ver":       1,
			"sver":      1,
			"rpt":       10,
			"bpt":       10,
			"bptAll":    90,
			"bptAllNum": 10,
			"apt":       10,
			"apt0":      10,
			"lpt":       10,
			"apt1":      10,
			"apt2":      10,
			"start":     nowMs - 86400000,
			"end":       nowMs + 86400000*14,
			"close":     nowMs + 86400000*15,
			"info": map[string]interface{}{
				"0": map[string]interface{}{"inc": 1, "tid": 29, "iid": 4921},
				"1": map[string]interface{}{"inc": 1, "tid": 29, "iid": 4922},
				"2": map[string]interface{}{"inc": 2, "tid": 29, "iid": 4923},
				"3": map[string]interface{}{"inc": 2, "tid": 29, "iid": 4924},
				"4": map[string]interface{}{"inc": 3, "tid": 29, "iid": 4724, "pt": 20, "saleAll": 99},
				"5": map[string]interface{}{"inc": 3, "tid": 29, "iid": 4725, "pt": 30, "saleAll": 99},
				"6": map[string]interface{}{"inc": 3, "tid": 29, "iid": 4726, "pt": 40, "saleAll": 99},
				"7": map[string]interface{}{"inc": 3, "tid": 29, "iid": 4753, "pt": 50, "saleAll": 99},
			},
		},
		"data": map[string]interface{}{
			"v":    intFromMap(ww, "v", 1),
			"coin": intFromMap(ww, "coin", 5),
			"fr":   intFromMap(ww, "fr", 1),
			"exp":  intFromMap(ww, "exp", 0),
			"l":    mapFromState(ww, "l"),
			"d1":   mapFromState(ww, "d1"),
			"d2":   mapFromState(ww, "d2"),
			"d3":   mapFromState(ww, "d3"),
			"d4":   mapFromState(ww, "d4"),
		},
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
	mj := s.ensureMoJin(st)
	return s.mojinStatePayload(mj)
}

func (s *Service) InitManJiuJianPanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mjj := s.ensureManJiuJian(st)
	return s.manJiuJianPayload(mjj)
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

func (s *Service) InitHappyFrontLineData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	hfl := s.ensureHappyFrontLine(st)
	return s.happyFrontLinePayload(hfl)
}

func (s *Service) ExtractCardActivityGetData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	ec := s.ensureExtractCard(st)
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
	items := make([]interface{}, 0, 3)
	for _, id := range []int{1, 2, 3} {
		spec := grouponCatalog[id]
		items = append(items, map[string]interface{}{
			"id":     id,
			"itemId": spec.ItemID,
			"price":  spec.Price,
		})
	}
	conf := map[string]interface{}{
		"day":    s.dayStamp(),
		"items":  items,
		"counts": s.grouponCountMap(),
	}
	return conf, gr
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
