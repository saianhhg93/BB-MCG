// Nobody pays to revive in Chiến Trường Bang Hội or Đấu Trường Đoạt Bảo: the events heal the fallen themselves, for free.
package combat

import (
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
)

func reliveBarred(ctx *rtmp.RPCContext) (map[string]interface{}, bool) {
	if ctx.Connection == nil {
		return nil, false
	}
	if mapID, _ := ctx.Connection.GetSceneInfo(); !guildwar.Sealed(mapID) && !treasurehunt.Sealed(mapID) {
		return nil, false
	}
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không cần hồi sinh ở đây, bạn sẽ được hồi phục miễn phí sau trận đấu.")
	return map[string]interface{}{"success": false, "error": "event_field"}, true
}
