// Skill refresh after a divine artifact (main or sub) is put on or taken off: the "Thần khí" tab of the skill panel is
// rebuilt from onMWeaponSkillUpdate in both clients. A piece just put on is sent again, because its first use may have
// rolled its skills and the tooltip reads them from t1..t10.
package item

import (
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) syncArtifactSkills(ctx *rtmp.RPCContext, charID, wornID int64) {
	if h.mwSkillGranter == nil {
		return
	}
	if err := h.mwSkillGranter.Sync(ctx.Context, charID); err != nil {
		h.logger.Warn("Divine artifact skills not updated", zap.Int64("character_id", charID), zap.Error(err))
	}
	if wornID > 0 {
		if it, err := h.itemService.GetItemByID(ctx.Context, charID, wornID); err == nil {
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", h.itemService.BuildClientItemDTO(it))
		}
	}
	if h.mwSkillUpdatePusher != nil {
		h.mwSkillUpdatePusher(ctx.Context, ctx.Connection, charID)
	}
}
