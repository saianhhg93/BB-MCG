// Nobody revives on the spot in Chiến Trường Bang Hội: the fallen are healed and taken to their base by the war itself, for free.
package combat

import (
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/infrastructure/rtmp"
)

func reliveBarred(ctx *rtmp.RPCContext) (map[string]interface{}, bool) {
	if ctx.Connection == nil {
		return nil, false
	}
	if mapID, _ := ctx.Connection.GetSceneInfo(); !guildwar.Sealed(mapID) {
		return nil, false
	}
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể hồi sinh tại chỗ trong Chiến Trường Bang Hội, bạn sẽ được hồi phục ở căn cứ.")
	return map[string]interface{}{"success": false, "error": "guild_war"}, true
}
