// Scene flying state synchronization handlers (fixFlyState, updateTeamFlyState).
package scene

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) FixFlyState(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || characterID <= 0 {
		return nil, nil
	}
	flagStr := "false"
	modeStr := "singel"
	if h.groupService != nil {
		if grp, gErr := h.groupService.GetGroupByMember(ctx.Context, characterID); gErr == nil && grp != nil && len(grp.Members) > 1 {
			modeStr = "team"
		}
	}
	if h.validateBeginFlying(ctx.Context, characterID) == nil && h.sceneService != nil {
		_, _ = h.sceneService.StopFlying(ctx.Context, characterID)
	}
	_ = ctx.Connection.SendCallback("onFixFlyState", map[string]interface{}{
		"id":   characterID,
		"flag": flagStr,
		"f":    modeStr,
	})
	return nil, nil
}

func (h *Handler) UpdateTeamFlyState(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || characterID <= 0 {
		return nil, nil
	}
	if h.groupService == nil {
		return nil, nil
	}
	grp, err := h.groupService.GetGroupByMember(ctx.Context, characterID)
	if err != nil || grp == nil {
		return nil, nil
	}
	canFly := h.validateBeginFlying(ctx.Context, grp.LeaderID) == nil
	flagStr := "false"
	if canFly {
		flagStr = "true"
	}
	payload := map[string]interface{}{
		"id":   characterID,
		"flag": flagStr,
		"f":    "team",
	}
	_ = ctx.Connection.SendCallback("onFixFlyState", payload)
	return nil, nil
}
