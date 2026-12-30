// Activity started-list and WorldCup gold point handlers (retained after migrating all backlog stubs to domain packages).
package activity

import (
	"context"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const legacyStartedActivityCount = 86

func (h *Handler) registerLegacyActivityBacklogHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getStartingActList", h.GetStartingActList)
	dispatcher.Register("getWorldCupGoldPoint", h.GetWorldCupGoldPoint)
}

func (h *Handler) GetStartingActList(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if _, _, err := h.loadActivityCharacter(ctx, "getStartingActList"); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"0":  true,
		"1":  true,
		"2":  true,
		"4":  true,
		"5":  true,
		"6":  true,
		"7":  true,
		"8":  true,
		"9":  true,
		"13": true,
	}, nil
}

func (h *Handler) GetWorldCupGoldPoint(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	_, char, err := h.loadActivityCharacter(ctx, "getWorldCupGoldPoint")
	if err != nil {
		return nil, err
	}
	if char == nil {
		return 0, nil
	}
	return map[string]interface{}{"sc_gold": char.GoldWorldCup}, nil
}

func legacyStartedActList() []interface{} {
	result := make([]interface{}, 0, legacyStartedActivityCount)
	for id := 0; id < legacyStartedActivityCount; id++ {
		result = append(result, map[string]interface{}{
			"id":       id,
			"flag":     true,
			"sortType": id,
		})
	}
	return result
}

func (h *Handler) buildStartedActListPayload() []interface{} {
	if h == nil || h.startedActSvc == nil {
		return legacyStartedActList()
	}
	payload, err := h.startedActSvc.BuildStartedActList(context.Background())
	if err != nil {
		h.logger.Warn("getStartingActList: falling back to legacy list",
			zap.Error(err))
		return legacyStartedActList()
	}
	if len(payload) == 0 {
		return legacyStartedActList()
	}
	return payload
}
