// Hands the NPCs, chests and menus of Bang Hội Chiến to the war handler, and lets the healers of closed event fields work for free.
package npc

import (
	"context"
	"strconv"

	"mcgame-server/internal/domain/achilles"
	"mcgame-server/internal/domain/asura"
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
)

const healEverything = 3

type GuildWar interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetGuildWar(war GuildWar) { h.guildWar = war }

func (h *Handler) HealFree(ctx context.Context, conn *rtmp.Connection, npcID int) error {
	_, err := h.handleNpcHeal(&rtmp.RPCContext{Context: ctx, ConnID: conn.ID, CharacterID: strconv.FormatInt(conn.GetCharacterID(), 10), Connection: conn}, npcID, healEverything)
	return err
}

func healsFree(ctx *rtmp.RPCContext, npcID int) bool {
	mapID, _ := ctx.Connection.GetSceneInfo()
	return npcID == guildwar.HealerNPC && guildwar.Sealed(mapID) || npcID == treasurehunt.EnvoyNPC && treasurehunt.Sealed(mapID) ||
		npcID == mirage.CityEnvoy && mirage.Sealed(mapID) || npcID == achilles.GateNPC && achilles.Sealed(mapID) ||
		(npcID == asura.WestGate || npcID == asura.EastGate) && asura.Sealed(mapID)
}
