// MWSJ employe (hire helper) panel and start-process RPC handlers backed by daily feature-state persistence.
package activity

import (
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	employeDayMax     = 10
	featureKeyEmploye = "employe_daily"
)

func (h *Handler) OpenMWSJEmpolyePanel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, charID, err := h.characterID(ctx, "OpenMWSJEmpolyePanel")
	if err != nil {
		return nil, nil
	}
	bid := 0
	if len(args) >= 2 {
		if parsed, ok := parseIntArg(args[1]); ok {
			bid = parsed
		}
	} else if len(args) == 1 {
		if parsed, ok := parseIntArg(args[0]); ok {
			bid = parsed
		}
	}
	used := h.loadEmployeDailyCount(ctx, charID)
	rem := employeDayMax - used
	if rem < 0 {
		rem = 0
	}
	h.sendActivityCallback(ctx, "onOpenEmployePanel", map[string]interface{}{
		"type":  "mwsj",
		"mwsj":  rem,
		"wxhl":  rem,
		"bid":   bid,
		"npcId": 0,
		"floor": 0,
	})
	return nil, nil
}

func (h *Handler) StartEmployeProcess(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, charID, err := h.characterID(ctx, "StartEmployeProcess")
	if err != nil {
		return nil, nil
	}
	req := parseEmployeReqMap(args)
	bid, _ := parseIntArg(req["bid"])
	count, _ := parseIntArg(req["count"])
	if count < 1 {
		count = 1
	}
	if count > 2 {
		count = 2
	}
	level, _ := parseIntArg(req["level"])
	unitPrice := employeUnitGoldCost(level)
	totalCost := int64(count) * unitPrice

	used := h.loadEmployeDailyCount(ctx, charID)
	if used >= employeDayMax {
		h.sendActivityCallback(ctx, "onSystemSay", "Đã hết lượt thuê trợ thủ hôm nay")
		return nil, nil
	}

	if totalCost > 0 {
		if h.characterRepo == nil {
			return nil, nil
		}
		char, findErr := h.characterRepo.FindByID(ctx.Context, charID)
		if findErr != nil || char == nil {
			return nil, nil
		}
		if _, gErr := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, totalCost); gErr != nil {
			h.sendActivityCallback(ctx, "onSystemSay", "Không đủ Vàng để thuê trợ thủ")
			return nil, nil
		}
		if uErr := h.characterRepo.Update(ctx.Context, char); uErr != nil {
			h.logger.Error("StartEmployeProcess: update char gold failed", zap.Int64("char_id", charID), zap.Error(uErr))
			return nil, nil
		}
		h.sendActivityCallback(ctx, "onUPP", map[string]interface{}{"gold": char.Gold})
	}

	h.saveEmployeDailyCount(ctx, charID, used+1)
	if bid > 0 && h.bossDailyService != nil {
		return h.BossDailyBattle(ctx, []interface{}{float64(bid)})
	}
	return nil, nil
}

func parseEmployeReqMap(args []interface{}) map[string]interface{} {
	if len(args) >= 2 {
		if m, ok := args[1].(map[string]interface{}); ok {
			return m
		}
	}
	if len(args) >= 1 {
		if m, ok := args[0].(map[string]interface{}); ok {
			return m
		}
	}
	return map[string]interface{}{}
}

func employeUnitGoldCost(level int) int64 {
	switch level {
	case 2:
		return 10
	case 3:
		return 30
	default:
		return 0
	}
}

func (h *Handler) loadEmployeDailyCount(ctx *rtmp.RPCContext, charID int64) int {
	if h.statFeatureRepo == nil || ctx == nil {
		return 0
	}
	states, err := h.statFeatureRepo.ListCharacterFeatureStates(ctx.Context, charID)
	if err != nil {
		return 0
	}
	today := gametime.CompactDayKey(gametime.Now())
	for _, st := range states {
		if st == nil || st.FeatureKey != featureKeyEmploye {
			continue
		}
		dateStr, _ := st.State["date"].(string)
		if dateStr != today {
			return 0
		}
		count, _ := parseIntArg(st.State["count"])
		return count
	}
	return 0
}

func (h *Handler) saveEmployeDailyCount(ctx *rtmp.RPCContext, charID int64, count int) {
	if h.statFeatureRepo == nil || ctx == nil {
		return
	}
	today := gametime.CompactDayKey(gametime.Now())
	_ = h.statFeatureRepo.UpsertCharacterFeatureState(ctx.Context, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKeyEmploye,
		State: map[string]interface{}{
			"date":  today,
			"count": count,
		},
	})
}
