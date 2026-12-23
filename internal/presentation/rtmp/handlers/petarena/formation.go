// Formation RPCs: the arena tickets register or edit a team, the farm variants store the practice formation.
// A missing formation is pushed as null; an empty object would crash the Flash panel.
package petarena

import (
	"context"

	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) PetArenaTicket(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.registerTeam(ctx, args, false)
}

func (h *Handler) PetArenaTicketActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.registerTeam(ctx, args, true)
}

func (h *Handler) registerTeam(ctx *rtmp.RPCContext, args []interface{}, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if err := ensureArgs(args, 2); err != nil {
		return nil, err
	}
	teamName, _ := args[0].(string)
	conf, err := parseConfArg(args[1])
	if err != nil {
		return nil, err
	}
	if err := h.arenaService.Register(requestContext(ctx), characterID, teamName, conf, activity); err != nil {
		return h.refuse(ctx, "petArenaTicket", err)
	}
	h.push(ctx, "onSystemMidMsg", "Đã lưu đội hình Đấu Pet!")
	return h.sendEnemies(ctx, activity)
}

func (h *Handler) GetPetArenaConf(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendFormation(ctx, "onGetPetConf", func(c context.Context, id int64) (map[string]interface{}, error) {
		return h.arenaService.ArenaFormation(c, id, false)
	})
}

func (h *Handler) GetPetArenaConfActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendFormation(ctx, "onGetPetConfActivity", func(c context.Context, id int64) (map[string]interface{}, error) {
		return h.arenaService.ArenaFormation(c, id, true)
	})
}

func (h *Handler) GetPetConf(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.sendFormation(ctx, "onGetPetConf", h.arenaService.FarmFormation)
}

func (h *Handler) sendFormation(ctx *rtmp.RPCContext, callback string, load func(context.Context, int64) (map[string]interface{}, error)) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	conf, err := load(requestContext(ctx), characterID)
	if err != nil {
		return h.refuse(ctx, callback, err)
	}
	if conf == nil {
		h.push(ctx, callback, nil)
		return nil, nil
	}
	h.push(ctx, callback, conf)
	return conf, nil
}

func (h *Handler) PetFightConf(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	practice := false
	if len(args) >= 3 {
		switch typed := args[2].(type) {
		case bool:
			practice = typed
		case float64:
			practice = typed != 0
		}
	}
	return h.saveFarmFormation(ctx, args, practice)
}

func (h *Handler) PetFightResultActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.saveFarmFormation(ctx, args, false)
}

func (h *Handler) saveFarmFormation(ctx *rtmp.RPCContext, args []interface{}, practice bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	conf, err := parseConfArg(args[0])
	if err != nil {
		return nil, err
	}
	if err := h.arenaService.SaveFarmFormation(requestContext(ctx), characterID, conf); err != nil {
		return h.refuse(ctx, "petFightConf", err)
	}
	callback := "onSubPetConf"
	if practice {
		callback = "onSubPetConfMT"
	}
	h.push(ctx, callback, true)
	return map[string]interface{}{"success": true}, nil
}
