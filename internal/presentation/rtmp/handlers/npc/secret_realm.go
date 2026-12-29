// NPC 2351 (Sứ Giả Bí Cảnh) entry routing: H5 opens the Secret Treasure Hunt panel, Flash guides to activity icon 59.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

const (
	secretRealmEnvoyNPCID = 2351
	secretRealmFlashGuide = "Hãy bấm biểu tượng [Thám Hiểm Bí Cảnh] ở khu hoạt động để tham gia."
)

func (h *Handler) handleSecretRealmEnter(ctx *rtmp.RPCContext) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	if ctx.Connection.IsWebSocket() {
		_ = ctx.Connection.SendCallback("onSTHShowPanel")
		return
	}
	_ = ctx.Connection.SendCallback("onNpcMsg", secretRealmEnvoyNPCID, secretRealmFlashGuide)
}
