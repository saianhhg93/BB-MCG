// Long buff callbacks: the buffs a new one took over leave the bar first, then the new one is shown.
package utils

import (
	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/infrastructure/rtmp"
)

func SendLongBuff(conn *rtmp.Connection, service *appbuff.Service, buff *domainbuff.Buff) {
	if conn == nil || service == nil || buff == nil {
		return
	}
	for _, id := range buff.Replaced {
		_ = conn.SendCallback("delBuff", id)
	}
	_ = conn.SendCallback("upLongBuff", service.BuildLongBuffPayload(buff))
}
