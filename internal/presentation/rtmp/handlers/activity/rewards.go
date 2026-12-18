// Open-sourced by BaoLT

// Activity reward handlers cover online gifts and special reward distribution.
package activity

import (
	"context"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func rewardUnixFromAny(v interface{}) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case int:
		return int64(x), true
	case float64:
		return int64(x), true
	default:
		return 0, false
	}
}

func (h *Handler) persistRewardState(ctx context.Context, charID int64, step int, startTime time.Time, claimedDate, spGiftDate string) {
	if h.statFeatureRepo == nil || charID <= 0 {
		return
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
	}
	_ = h.statFeatureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureOnlineRewards,
		State: map[string]interface{}{
			"date":       claimedDate,
			"stepIndex":  step,
			"startUnix":  startTime.Unix(),
			"spGiftDate": spGiftDate,
		},
	})
}

func (h *Handler) getRewardState(ctx context.Context, charID int64) *PlayerRewardState {
	now := gametime.Now()
	today := gametime.DayKey(now)

	value, ok := h.rewardStates.Load(charID)
	if !ok {
		initial := &PlayerRewardState{
			StepIndex:     0,
			StartTime:     now,
			IsClaimedDate: today,
		}
		if h.statFeatureRepo != nil && charID > 0 {
			loadCtx := ctx
			if loadCtx == nil {
				var cancel context.CancelFunc
				loadCtx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
			}
			if states, err := h.statFeatureRepo.ListCharacterFeatureStates(loadCtx, charID); err == nil {
				for _, st := range states {
					if st == nil || st.FeatureKey != domainfeature.FeatureOnlineRewards || st.State == nil {
						continue
					}
					dateStr, _ := st.State["date"].(string)
					if dateStr == today {
						if idx, ok := parseIntArg(st.State["stepIndex"]); ok && idx >= 0 {
							initial.StepIndex = idx
						}
						if su, ok := rewardUnixFromAny(st.State["startUnix"]); ok && su > 0 {
							initial.StartTime = time.Unix(su, 0).In(gametime.ICT)
						}
					}
					spDate, _ := st.State["spGiftDate"].(string)
					if spDate == today {
						initial.SPGiftClaimedDate = spDate
					}
					break
				}
			}
		}
		actual, loaded := h.rewardStates.LoadOrStore(charID, initial)
		if !loaded {
			return initial
		}
		value = actual
	}

	state := value.(*PlayerRewardState)
	state.mu.Lock()
	reset := false
	if state.IsClaimedDate != today {
		state.StepIndex = 0
		state.StartTime = now
		state.IsClaimedDate = today
		reset = true
	}
	step := state.StepIndex
	start := state.StartTime
	date := state.IsClaimedDate
	spDate := state.SPGiftClaimedDate
	state.mu.Unlock()

	if reset {
		h.persistRewardState(ctx, charID, step, start, date, spDate)
	}

	return state
}

func (h *Handler) SendNextOnlineReward(conn *rtmp.Connection, charID int64) {
	if conn == nil {
		return
	}
	state := h.getRewardState(nil, charID)
	state.mu.Lock()
	stepIdx := state.StepIndex
	startTime := state.StartTime
	state.mu.Unlock()

	if stepIdx >= len(onlineRewardSteps) {
		return
	}

	config := onlineRewardSteps[stepIdx]
	elapsed := gametime.Now().Sub(startTime).Seconds()
	waitDurationSeconds := config.Duration - int(elapsed)
	if waitDurationSeconds < 0 {
		waitDurationSeconds = 0
	}

	boundValue := 0
	if config.IsBound {
		boundValue = 1
	}

	rewardItem := map[string]interface{}{
		"plan": map[string]interface{}{
			"ti": 29,
			"ii": config.ItemID,
			"n":  config.Quantity,
			"b":  boundValue,
		},
		"sp":       false,
		"warnType": 196,
	}

	if err := conn.SendCallback("onStartNewGift", waitDurationSeconds*1000, rewardItem); err != nil {
		h.logger.Error("SendNextOnlineReward: failed", zap.Error(err))
	}
}

func (h *Handler) AdminDistributeSPGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("AdminDistributeSPGift called", zap.Any("args", args))

	if h.rtmpServer == nil {
		h.logger.Error("AdminDistributeSPGift: RTMPServer not set")
		return nil, pkgerrors.ErrSystemError
	}

	itemID := 2005
	quantity := 1
	duration := 0

	if len(args) > 0 {
		if value, ok := parseIntArg(args[0]); ok {
			itemID = value
		}
	}
	if len(args) > 1 {
		if value, ok := parseIntArg(args[1]); ok {
			quantity = value
		}
	}
	if len(args) > 2 {
		if value, ok := parseIntArg(args[2]); ok {
			duration = value
		}
	}

	rewardItem := map[string]interface{}{
		"plan": map[string]interface{}{
			"ti": 29,
			"ii": itemID,
			"n":  quantity,
			"b":  1,
		},
		"sp":       true,
		"warnType": 196,
	}

	h.rtmpServer.BroadcastToAll("onStartNewGift", []interface{}{duration * 1000, rewardItem})

	return true, nil
}

func (h *Handler) GetTodayOnlineTime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetTodayOnlineTime")
	if err != nil {
		return nil, err
	}

	minutes := int64(0)
	if h.dailyActService != nil {
		seconds, err := h.dailyActService.GetTodayOnlineSeconds(ctx.Context, characterID)
		if err != nil {
			h.logger.Warn("GetTodayOnlineTime: failed to load state, returning zero",
				zap.Int64("character_id", characterID),
				zap.Error(err))
		} else {
			minutes = seconds / 60
		}
	}

	return map[string]interface{}{
		"t": minutes,
		"f": int64(0),
	}, nil
}

func (h *Handler) TakeNewGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("TakeNewGift called", zap.String("charID", ctx.CharacterID))

	_, characterID, err := h.characterID(ctx, "TakeNewGift")
	if err != nil {
		return nil, err
	}

	state := h.getRewardState(ctx.Context, characterID)
	state.mu.Lock()
	if state.claiming {
		state.mu.Unlock()
		return nil, nil
	}
	if state.StepIndex >= len(onlineRewardSteps) {
		state.mu.Unlock()
		h.logger.Warn("TakeNewGift: no more rewards available")
		return nil, nil
	}

	config := onlineRewardSteps[state.StepIndex]
	elapsed := gametime.Now().Sub(state.StartTime).Seconds()
	if int(elapsed) < config.Duration {
		state.mu.Unlock()
		h.logger.Warn("TakeNewGift: time not reached",
			zap.Int("needed", config.Duration),
			zap.Int("elapsed", int(elapsed)))
		return nil, nil
	}
	state.claiming = true
	expectedStep := state.StepIndex
	state.mu.Unlock()

	addedItem, addErr := h.itemService.AddItemWithBind(ctx.Context, characterID, config.ItemID, domainitem.ItemTypeConsumable, config.Quantity, true)
	if addErr != nil {
		state.mu.Lock()
		state.claiming = false
		state.mu.Unlock()
		h.logger.Error("TakeNewGift: AddItem failed", zap.Error(addErr))
		return nil, nil
	}

	state.mu.Lock()
	if state.StepIndex == expectedStep {
		state.StepIndex++
	}
	state.claiming = false
	step := state.StepIndex
	start := state.StartTime
	date := state.IsClaimedDate
	spDate := state.SPGiftClaimedDate
	state.mu.Unlock()
	h.persistRewardState(ctx.Context, characterID, step, start, date, spDate)

	itemDTO := h.buildActivityItemDTO(addedItem)
	_ = ctx.Connection.SendCallback("onAddItem", itemDTO)
	_ = ctx.Connection.SendCallback("onAddCharactorSlot", itemDTO)
	_ = ctx.Connection.SendCallback("onBlueMsg", "Nhận thưởng online thành công!")
	rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)

	h.SendNextOnlineReward(ctx.Connection, characterID)

	return nil, nil
}

func (h *Handler) TakeSPGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("TakeSPGift called", zap.String("charID", ctx.CharacterID))

	_, characterID, err := h.characterID(ctx, "TakeSPGift")
	if err != nil {
		return nil, err
	}

	today := gametime.DayKey(gametime.Now())
	state := h.getRewardState(ctx.Context, characterID)
	state.mu.Lock()
	if state.SPGiftClaimedDate == today {
		state.mu.Unlock()
		_ = ctx.Connection.SendCallback("onRedMsg", "Bạn đã nhận Quà Đặc Biệt hôm nay rồi!")
		return nil, nil
	}
	prevSPDate := state.SPGiftClaimedDate
	state.SPGiftClaimedDate = today
	step := state.StepIndex
	start := state.StartTime
	date := state.IsClaimedDate
	state.mu.Unlock()

	addedItem, addErr := h.itemService.AddItemWithBind(ctx.Context, characterID, 2005, domainitem.ItemTypeConsumable, 1, true)
	if addErr != nil {
		state.mu.Lock()
		state.SPGiftClaimedDate = prevSPDate
		state.mu.Unlock()
		h.logger.Error("TakeSPGift: AddItem failed", zap.Error(addErr))
		_ = ctx.Connection.SendCallback("onRedMsg", "Túi đã đầy hoặc lỗi hệ thống!")
		return nil, nil
	}
	h.persistRewardState(ctx.Context, characterID, step, start, date, today)

	itemDTO := h.buildActivityItemDTO(addedItem)
	_ = ctx.Connection.SendCallback("onAddItem", itemDTO)
	_ = ctx.Connection.SendCallback("onAddCharactorSlot", itemDTO)
	_ = ctx.Connection.SendCallback("onBlueMsg", "Nhận Quà Đặc Biệt thành công!")
	rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)

	return nil, nil
}
