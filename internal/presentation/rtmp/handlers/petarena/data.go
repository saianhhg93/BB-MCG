// Open-sourced by BaoLT

// Arena panel data. Both clients call these fire-and-forget and read the pushed callback; only the two
// getLastPetArenaRank RPCs answer through the responder.
package petarena

import (
	"errors"

	apppetarena "mcgame-server/internal/application/petarena"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) GetPetArenaData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendEnemies(ctx, false)
}

func (h *Handler) GetPetArenaDataActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendEnemies(ctx, true)
}

func (h *Handler) sendEnemies(ctx *rtmp.RPCContext, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	callback := "onGetEnemies"
	if activity {
		callback = "getEnemiesActivity"
	}
	enemies, err := h.arenaService.Enemies(requestContext(ctx), characterID, activity)
	if errors.Is(err, apppetarena.ErrNotRegistered) {
		h.push(ctx, callback, nil)
		return nil, nil
	}
	if err != nil {
		return h.refuse(ctx, callback, err)
	}
	h.push(ctx, callback, enemies)
	return enemies, nil
}

func (h *Handler) GetPetArenaActivityInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	info := h.arenaService.ActivityInfo()
	h.push(ctx, "refreshPetArenaActInfo", info)
	return info, nil
}

func (h *Handler) GetPetArenaRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendRank(ctx, false)
}

func (h *Handler) GetPetArenaRankActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendRank(ctx, true)
}

func (h *Handler) sendRank(ctx *rtmp.RPCContext, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	payload, err := h.arenaService.RankPanel(requestContext(ctx), characterID, activity)
	if err != nil {
		return h.refuse(ctx, "getPetArenaRank", err)
	}
	h.push(ctx, arenaCallback("onPetArenaRank", activity), payload)
	return payload, nil
}

func (h *Handler) GetLastPetArenaRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	groups, err := h.arenaService.LastRanks(requestContext(ctx))
	if err != nil {
		return h.refuse(ctx, "getLastPetArenaRank", err)
	}
	return groups, nil
}

func (h *Handler) GetLastPetArenaRankActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	weeks, err := h.arenaService.LastActivityRanks(requestContext(ctx))
	if err != nil {
		return h.refuse(ctx, "getLastPetArenaRankActivity", err)
	}
	return weeks, nil
}

func (h *Handler) GetPetArenaSysMsg(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.sendArenaLog(ctx, args, false)
}

func (h *Handler) GetPetArenaSysMsgActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.sendArenaLog(ctx, args, true)
}

func (h *Handler) sendArenaLog(ctx *rtmp.RPCContext, args []interface{}, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	region := int64(0)
	if len(args) > 0 {
		if parsed, err := parseInt64Arg(args[0]); err == nil {
			region = parsed
		}
	}
	message, err := h.arenaService.SystemMessage(requestContext(ctx), int(region), activity)
	if err != nil {
		return h.refuse(ctx, "getPetArenaSysMsg", err)
	}
	h.push(ctx, arenaCallback("onPetArenaSysMsg", activity), message, region)
	rows, err := h.arenaService.Log(requestContext(ctx), characterID, activity)
	if err != nil {
		return h.refuse(ctx, "getPetArenaSysMsg", err)
	}
	h.push(ctx, arenaCallback("onGetArenaLog", activity), rows)
	return nil, nil
}
