// Periodic walk position report RPC handler (udcw) used by H5/AS3 movement loops.
package scene

import (
	"strconv"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) UpdatePositionWalk(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || h.charService == nil || len(args) < 2 {
		return nil, nil
	}
	if ctx.Connection != nil && ctx.Connection.IsInBattle() {
		return nil, nil
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if (err != nil || characterID <= 0) && ctx.Connection != nil {
		characterID = ctx.Connection.GetCharacterID()
	}
	if characterID <= 0 {
		return nil, nil
	}

	if h.groupService != nil {
		if err := h.checkGroupMovementRestriction(ctx.Context, characterID); err != nil {
			return nil, nil
		}
	}

	x := parseWalkCoord(args[0])
	y := parseWalkCoord(args[1])
	var dir int
	if len(args) >= 5 {
		dir = parseWalkCoord(args[4])
	}

	var currentMapID int
	if ctx.Connection != nil {
		currentMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if currentMapID == 0 {
		char, err := h.charService.GetByID(ctx.Context, characterID)
		if err != nil || char == nil {
			return nil, nil
		}
		currentMapID = char.MapID
	}

	pos := character.Position{MapID: currentMapID, X: x, Y: y, Direction: dir}
	if err := h.charService.UpdatePosition(ctx.Context, characterID, pos); err != nil {
		return nil, nil
	}
	h.syncGroupMemberPositions(ctx.Context, characterID, pos)

	channelID := 0
	if ctx.Connection != nil {
		channelID = ctx.Connection.GetChannelID()
	}
	_ = rtmputils.UpsertSocialPresence(ctx.Context, h.presenceStore, characterID, "", currentMapID, x, y, channelID)
	return nil, nil
}

func parseWalkCoord(v interface{}) int {
	switch val := v.(type) {
	case float64:
		return rtmputils.SafeFloat64ToInt(val)
	case int:
		return val
	case int64:
		return int(val)
	default:
		return 0
	}
}
