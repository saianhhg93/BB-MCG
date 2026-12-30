// "Thăng tinh" page for character and pet gear: getStarNum, starOne(basic, equSlotId, stoneSlotId) and
// starAll(basic, equSlotId, maxStar, stoneSlotId). Every type 504 stone works, a bound stone binds the gear
// (EQUIPTFUNCPANEL_S[37]). Rates are read at star+1 like the label of both clients, buff 3263 switches to the better
// table. A failed step from 8 stars up drops the gear to 0 stars.
package item

import (
	"context"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/gmevent"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	starLevelMax      = 10
	starStoneItemType = 504
	starStoneMaxUse   = 5
	starResetFrom     = 8
	starRateBuffID    = 3263
	noticeStarMaxed   = "Trang bị đã đạt số sao tối đa!"
)

var starSuccessRates = [11]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30}
var starBuffedRates = [11]int{100, 100, 100, 100, 100, 95, 80, 70, 45, 45, 45}

func (h *Handler) starRates(ctx context.Context, charID int64) [11]int {
	rates, bonus := starSuccessRates, 1.0
	if h.configStore != nil {
		rates, bonus = h.configStore.RateTuning().EquipStarRates, h.configStore.EventEffects().Upgrade
	}
	if h.buffService != nil && h.buffService.HasActiveBuff(ctx, charID, starRateBuffID) {
		for i, rate := range gmevent.ScaleRates(starBuffedRates, bonus) {
			rates[i] = max(rates[i], rate)
		}
	}
	return rates
}

func starSuccessRate(rates [11]int, currentStar int, stoneCount int) int {
	if currentStar < 0 || currentStar >= starLevelMax {
		return 0
	}
	return min(100, max(0, rates[currentStar+1]*stoneCount/starStoneMaxUse))
}

func (h *Handler) GetStarNum(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return 0, nil
	}
	equipmentID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return 0, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, nil
	}
	equipment, err := h.itemService.GetItemByID(ctx.Context, characterID, equipmentID)
	if err != nil || equipment == nil {
		return 0, nil
	}
	return equipment.StarLevel, nil
}

func (h *Handler) StarOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 3 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	return h.raiseStars(ctx, args[0], args[1], nil, args[2])
}

func (h *Handler) StarAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 4 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	target, ok := parseFlexibleInt64(args[2])
	if !ok || target < 1 || target > starLevelMax {
		return nil, pkgerrors.ErrInvalidArgs
	}
	limit := int(target)
	return h.raiseStars(ctx, args[0], args[1], &limit, args[3])
}

func (h *Handler) raiseStars(ctx *rtmp.RPCContext, rawCount, rawEquip interface{}, target *int, rawStone interface{}) (interface{}, error) {
	count, okCount := parseFlexibleInt64(rawCount)
	equipID, okEquip := parseFlexibleInt64(rawEquip)
	stoneID, okStone := parseFlexibleInt64(rawStone)
	if !okCount || !okEquip || !okStone || count < 1 || count > starStoneMaxUse {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	gear, tpl := table.gear(equipID)
	stone := table.material(craftMaterialRef{idx: stoneID})
	if gear == nil || stone == nil || !appitem.IsStarGear(tpl) || !h.isStarStone(stone.TemplateID) {
		h.notify(ctx, noticeCraftWrongItems)
		return nil, nil
	}
	idle := map[string]interface{}{
		"equSlotId": float64(equipID), "starSlotId": float64(stoneID), "num": float64(stone.StackCount), "starNum": gear.StarLevel, "flag": false,
	}
	if gear.StarLevel >= starLevelMax {
		h.notify(ctx, noticeStarMaxed)
		return idle, nil
	}

	rates := h.starRates(ctx.Context, table.charID)
	start, star, left := gear.StarLevel, gear.StarLevel, stone.StackCount
	spent, success := 0, false
	for left >= int(count) && star < starLevelMax {
		if target != nil && star >= *target {
			break
		}
		left -= int(count)
		spent += int(count)
		success = craftRoll()*100 < float64(starSuccessRate(rates, star, int(count)))
		dropped := !success && star >= starResetFrom
		if success {
			star++
		} else if dropped {
			star = 0
		}
		if target == nil || dropped {
			break
		}
	}
	if spent == 0 || !table.take(stone.ID, spent) {
		return idle, nil
	}
	appitem.SetGearStar(gear, star)
	if stone.IsBound {
		appitem.SetGearBound(gear)
	}
	if !table.save(gear) {
		return idle, nil
	}
	table.finish(gear)
	if star > start && h.eventBus != nil {
		h.eventBus.EmitGearStrengthened(ctx.Context, table.charID, gear.SlotIndex, star)
	}
	h.logger.Info("Star upgrade finished",
		zap.Int64("char_id", table.charID), zap.Int64("equip_id", equipID), zap.Int("from", start), zap.Int("to", star), zap.Int("stones", spent))

	return map[string]interface{}{
		"equSlotId":  float64(equipID),
		"starSlotId": float64(stoneID),
		"num":        float64(left),
		"starNum":    star,
		"flag":       success,
	}, nil
}

func (h *Handler) isStarStone(templateID int) bool {
	tpl := h.gameData.GetItem(templateID)
	return tpl != nil && int(tpl.Type) == starStoneItemType
}
