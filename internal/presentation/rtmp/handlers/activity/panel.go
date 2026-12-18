// Open-sourced by BaoLT

// Activity panel handlers cover featured activity, premium membership, and combo shop data.
package activity

import (
	"fmt"
	"time"

	appactivity "mcgame-server/internal/application/activity"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

var jxhdActivityIDByKey = map[string]int{
	"ComboShop":    12,
	"VipShop":      19,
	"Treasurebowl": 36,
	"ConsumeAward": 4,
	"Wawagame":     50,
	"Juhuasuan":    52,
	"MonthWelfare": 56,
	"Happyline":    62,
	"asi":          63,
	"Dailysignin":  65,
	"xcds":         79,
	"mczd":         83,
}

var jxhdAlwaysVisibleKeys = []string{
	"LimitTimeShop",
	"SystemShopDiscount",
	"Gailv",
	"Goldman",
	"PointAward",
	"JewelRemove",
	"PointNotice",
}

type jxhdAwardItemSpec struct {
	ItemID int
	Qty    int
}

type jxhdAwardTierSpec struct {
	Title string
	Items []jxhdAwardItemSpec
}

var jxhdAwardCatalog = map[string][]jxhdAwardTierSpec{
	"ConsumeAward": {
		{Title: "Mốc Tiêu Phí I", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 1}, {ItemID: 4725, Qty: 1}}},
		{Title: "Mốc Tiêu Phí II", Items: []jxhdAwardItemSpec{{ItemID: 4753, Qty: 2}}},
	},
	"Wawagame": {
		{Title: "Phần Thưởng Máy Gắp Thú", Items: []jxhdAwardItemSpec{{ItemID: 4921, Qty: 1}, {ItemID: 4724, Qty: 1}, {ItemID: 4753, Qty: 1}}},
	},
	"PointAward": {
		{Title: "Đổi Điểm Tích Lũy", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 1}, {ItemID: 4725, Qty: 1}}},
	},
	"ComboShop": {
		{Title: "Quà Hợp Thành Đặc Biệt", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 2}, {ItemID: 4753, Qty: 1}}},
	},
	"Juhuasuan": {
		{Title: "Đặt Mua Đặc Quyền", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 1}, {ItemID: 4725, Qty: 1}, {ItemID: 4726, Qty: 1}, {ItemID: 4753, Qty: 1}}},
	},
	"Treasurebowl": {
		{Title: "Tụ Bảo Bồn", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 1}, {ItemID: 4725, Qty: 2}}},
	},
	"Happyline": {
		{Title: "Tiền Tuyến Vui Vẻ", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 1}, {ItemID: 4726, Qty: 1}, {ItemID: 4753, Qty: 1}}},
	},
	"PointNotice": {
		{Title: "Thông Báo Tích Điểm", Items: []jxhdAwardItemSpec{{ItemID: 4724, Qty: 1}, {ItemID: 4725, Qty: 1}}},
	},
}

func (h *Handler) GetJXHDList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charIDStr := ctx.CharacterID
	if charIDStr == "" {
		h.logger.Warn("GetJXHDList: no character ID in session", zap.Uint32("conn_id", ctx.ConnID))
		return nil, errors.ErrUnauthorized
	}

	enabledByID := map[int]bool{}
	if h != nil && h.startedActSvc != nil {
		if rows, err := h.startedActSvc.BuildStartedActList(ctx.Context); err == nil {
			for _, raw := range rows {
				m, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				id, hasID := parseIntArg(m["id"])
				if !hasID {
					continue
				}
				flag := false
				if b, ok := m["flag"].(bool); ok {
					flag = b
				} else if n, ok := parseIntArg(m["flag"]); ok && n > 0 {
					flag = true
				}
				enabledByID[id] = flag
			}
		}
	}

	now := time.Now().UnixMilli()
	activities := map[string]interface{}{}
	for _, key := range jxhdAlwaysVisibleKeys {
		entry := map[string]interface{}{"startTime": now - 86400000, "endTime": now + 86400000}
		if key == "Gailv" {
			entry["notice"] = "Tỷ lệ tăng giới hạn thời gian"
		}
		if key == "PointNotice" {
			entry["text"] = "Nạp tích lũy nhận quà giá trị"
			entry["text2"] = "Chi tiết phần thưởng nạp tích lũy..."
		}
		activities[key] = entry
	}
	for key, actID := range jxhdActivityIDByKey {
		if len(enabledByID) == 0 || enabledByID[actID] {
			activities[key] = map[string]interface{}{"startTime": now - 86400000, "endTime": now + 86400000}
		}
	}

	return activities, nil
}

func (h *Handler) GetJXHDAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	activityKey := ""
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			activityKey = s
		}
	}

	specs := jxhdAwardCatalog[activityKey]
	tiers := make([]interface{}, 0, len(specs))
	for _, spec := range specs {
		items := make([]interface{}, 0, len(spec.Items))
		for _, it := range spec.Items {
			items = append(items, map[string]interface{}{
				"t":  29,
				"i":  it.ItemID,
				"ii": it.ItemID,
				"n":  it.Qty,
			})
		}
		tiers = append(tiers, map[string]interface{}{
			"title": spec.Title,
			"list":  items,
		})
	}
	return []interface{}{activityKey, tiers}, nil
}

func (h *Handler) InitPmData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "InitPmData")
	if err != nil {
		return nil, err
	}
	if h.premiumService == nil {
		return nil, errors.ErrSystemError
	}

	h.logger.Debug("InitPmData: fetching premium member data",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	state, err := h.premiumService.GetPMState(ctx.Context, characterID)
	if err != nil {
		return nil, err
	}

	response := pmInitResponse(state)

	h.logger.Info("InitPmData: returning premium member data",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("pm_level", state.PMLevel))

	return response, nil
}

func (h *Handler) GetSendCombineAct(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetSendCombineAct")
	if err != nil {
		return nil, err
	}

	h.logger.Debug("GetSendCombineAct: fetching send combine activities",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	activities := buildSendCombineActivitiesWithBuyCounts(h.getSendCombineBuyCounts(ctx.Context, characterID))

	h.logger.Info("GetSendCombineAct: returning send combine activities",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("count", len(activities)))

	if ctx.Connection != nil {
		if err := ctx.Connection.SendCallback("onGetSendCombineAct", activities); err != nil {
			h.logger.Error("GetSendCombineAct: failed to send callback",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Error(err))
		}
	}

	return activities, nil
}

func (h *Handler) BuyPm(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "BuyPm")
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		h.logger.Warn("BuyPm: missing level parameter", zap.Uint32("conn_id", ctx.ConnID))
		return nil, errors.ErrInvalidArgs
	}
	if h.premiumService == nil {
		return nil, errors.ErrSystemError
	}

	pmLevel, ok := parseIntArg(args[0])
	if !ok {
		h.logger.Warn("BuyPm: invalid level type", zap.Any("level", args[0]))
		return nil, errors.ErrInvalidInput
	}
	if pmLevel < 1 || pmLevel > 3 {
		h.logger.Warn("BuyPm: invalid level range", zap.Int("level", pmLevel))
		return nil, errors.ErrInvalidInput
	}

	h.logger.Info("BuyPm: purchasing premium member",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("pm_level", pmLevel))

	state, err := h.premiumService.BuyPM(ctx.Context, characterID, pmLevel)
	if err != nil {
		h.logger.Warn("BuyPm: purchase failed",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Int("pm_level", pmLevel),
			zap.Error(err))
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onRedMsg", fmt.Sprintf("Mua thất bại: %s", err.Error()))
		}
		return nil, nil
	}

	response := pmBuyResponse(state)

	h.logger.Info("BuyPm: purchase completed",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("pm_level", state.PMLevel),
		zap.Float64("keep_day", state.KeepDay))

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onAddPm", response)
		if state.GoldCost > 0 {
			_ = ctx.Connection.SendCallback("onAddMoney", float64(characterID), "gold", float64(-state.GoldCost), float64(state.Gold))
		}
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": state.Gold})
	}

	h.pushPMLevelUpdate(ctx, characterID, state.PMLevel)

	return response, nil
}

func pmInitResponse(state *appactivity.PMState) map[string]interface{} {
	return map[string]interface{}{
		"data": map[string]interface{}{
			"pmExp":      state.PMExp,
			"activeType": state.ActiveType,
			"keepDay":    state.KeepDay,
			"activeTime": state.ActiveTime,
		},
		"date":        state.Date,
		"flag":        state.PMLevel,
		"processFlag": state.ProcessFlag,
		"findback":    state.Findback,
	}
}

func pmBuyResponse(state *appactivity.PMState) map[string]interface{} {
	return map[string]interface{}{
		"level": state.PMLevel,
		"data": map[string]interface{}{
			"pmExp":      state.PMExp,
			"activeType": state.ActiveType,
			"keepDay":    state.KeepDay,
			"activeTime": state.ActiveTime,
		},
	}
}

func (h *Handler) pushPMLevelUpdate(ctx *rtmp.RPCContext, characterID int64, pmLevel int) {
	payload := map[string]interface{}{
		"cid":     characterID,
		"pmLevel": pmLevel,
	}

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("updateScenePmLevel", payload)
	}

	if h.rtmpServer == nil || ctx.Connection == nil {
		return
	}

	mapID, _ := ctx.Connection.GetSceneInfo()
	if mapID <= 0 {
		return
	}

	h.rtmpServer.GetSceneManager().BroadcastToScene(
		ctx.Connection.GetChannelID(),
		mapID,
		ctx.ConnID,
		"updateScenePmLevel",
		payload,
	)
}
