// Player-facing texts for refused Pet PVE requests; anything else is a server error and is only logged.
package activity

import (
	"errors"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

var ppveRefusals = []struct {
	err  error
	text string
}{
	{apppet.ErrNoFreeChallenges, "Đã hết lượt khiêu chiến hôm nay!"},
	{apppet.ErrAlreadyMaxFloor, "Đã vượt tầng cao nhất!"},
	{apppet.ErrDuelEmpty, "Hãy cài đặt pet thi đấu trước khi khiêu chiến tầng tiếp theo"},
	{apppet.ErrPPVEInsufficientGold, "Không đủ vàng"},
	{apppet.ErrPPVENoFreeExchange, "Đã hết lượt đổi miễn phí"},
	{apppet.ErrPPVENoGoldExchange, "Đã hết lượt đổi cao cấp hôm nay"},
	{apppet.ErrPPVENotEnoughKP, "Không đủ Văn Chỉ!"},
	{apppet.ErrPPVEIconLocked, "Khắc Văn này chưa mở khóa!"},
	{apppet.ErrPPVEIconMaxed, "Khắc Văn đã đạt cấp tối đa!"},
	{apppet.ErrPPVEIconLead, "Cấp Khắc Văn trên cùng ô trang bị không được chênh quá 5 cấp!"},
	{apppet.ErrDuelSeat, apppet.ErrDuelSeat.Error()},
	{apppet.ErrDuelPetMissing, apppet.ErrDuelPetMissing.Error()},
	{apppet.ErrDuelPetUnbound, apppet.ErrDuelPetUnbound.Error()},
	{apppet.ErrDuelPetLevel, apppet.ErrDuelPetLevel.Error()},
	{apppet.ErrDuelPetDuplicate, apppet.ErrDuelPetDuplicate.Error()},
}

func ppveRefusalText(err error) string {
	for _, refusal := range ppveRefusals {
		if errors.Is(err, refusal.err) {
			return refusal.text
		}
	}
	return ""
}

func (h *Handler) refusePPVE(ctx *rtmp.RPCContext, method string, err error) error {
	if text := ppveRefusalText(err); text != "" {
		h.sendActivityCallback(ctx, "onMidNote", text)
		return nil
	}
	h.logger.Error(method+": failed", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	return err
}
