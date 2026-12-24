// Triệu Hồn Thạch (4059): double click fights the mysterious creature. One stone is spent only after the
// battle has really started, so a refused battle never costs an item. The template says "Vật phẩm triệu hồi
// quái thú thần bí" and names no creature id; 591 is the only creature called "Quái Vật Thần Bí".
package item

import (
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const mysteriousCreatureID = 591

type SummonBattleStarter func(ctx *rtmp.RPCContext, characterID int64, creatureID int) error

func (h *Handler) SetSummonBattleStarter(starter SummonBattleStarter) {
	h.startSummonBattle = starter
}

func (h *Handler) useSummonStone(ctx *rtmp.RPCContext, characterID int64, stone *domainitem.Item) (interface{}, bool) {
	if h.startSummonBattle == nil || stone.TemplateID != appitem.SummonStoneID {
		return nil, false
	}
	refused := map[string]interface{}{"success": false}
	if stone.SlotType != domainitem.SlotTypeBag || stone.StackCount <= 0 {
		return refused, true
	}
	if err := h.startSummonBattle(ctx, characterID, mysteriousCreatureID); err != nil {
		h.logger.Warn("Summon stone refused", zap.Int64("character_id", characterID), zap.Error(err))
		if pkgerrors.Is(err, pkgerrors.ErrInBattle) {
			h.notify(ctx, "Đang trong trận chiến, không thể triệu hồi!")
		} else {
			h.notify(ctx, "Không thể triệu hồi quái thú, vui lòng thử lại!")
		}
		return refused, true
	}

	itemID, slotSID := stone.ID, stone.CalculateSID()
	if _, _, err := h.itemService.ConsumeItemStackByID(ctx.Context, characterID, itemID, 1); err != nil {
		h.logger.Error("Failed to consume summon stone", zap.Int64("character_id", characterID), zap.Error(err))
	}
	h.pushPackageSlot(ctx, characterID, itemID, slotSID)
	if h.eventBus != nil {
		h.eventBus.EmitItemUsed(ctx.Context, characterID, appitem.SummonStoneID, 1)
	}
	return map[string]interface{}{"success": true, "itemId": itemID, "effects": []interface{}{}}, true
}
