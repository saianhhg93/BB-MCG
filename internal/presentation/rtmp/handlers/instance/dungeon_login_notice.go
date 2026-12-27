// Notices kept from before login and shown once the character is on screen.
package instance

import (
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (d *DungeonLifecycle) setLoginNotice(charID int64, msg string) {
	d.noticeMu.Lock()
	d.loginNotices[charID] = msg
	d.noticeMu.Unlock()
}

func (d *DungeonLifecycle) takeLoginNotice(charID int64) (string, bool) {
	d.noticeMu.Lock()
	defer d.noticeMu.Unlock()
	msg, ok := d.loginNotices[charID]
	if ok {
		delete(d.loginNotices, charID)
	}
	return msg, ok
}

func (d *DungeonLifecycle) HandlePostLogin(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if d == nil || ctx == nil || ctx.Connection == nil || char == nil {
		return
	}
	if notice, ok := d.takeLoginNotice(char.ID); ok && notice != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", notice)
	}
}
