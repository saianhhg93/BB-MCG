// Open-sourced by BaoLT

package guild

import (
	"sort"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
)

const (
	guildMapID            = 49
	guildBuildingIDBase   = 160
	guildTransportTargetX = 1800
	guildTransportTargetY = 1360
)

func (h *Handler) CreateGuildBuildings(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if h.guildService == nil || h.gameData == nil {
		return []interface{}{}, nil
	}

	guildItem, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil {
		return []interface{}{}, nil
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if mapID != guildMapID {
		return []interface{}{}, nil
	}

	positions := h.gameData.GetExtendPositionsByMapID(guildMapID)
	sort.Slice(positions, func(i, j int) bool {
		return positions[i].ID < positions[j].ID
	})

	activeStates := h.snapshotGuildConstructionStates(guildItem.ID)
	result := make([]interface{}, 0, len(positions))
	for _, pos := range positions {
		if pos == nil {
			continue
		}
		extID := int(pos.ID)
		st := activeStates[extID]
		if st != nil && st.Mode == constructionCreateMode {
			result = append(result, guildBuildingDTO(guildItem, pos, constructionPlaceholderTID, strconv.Itoa(st.TargetTID)))
			continue
		}
		if tid := guildItem.Buildings[extID]; tid > 0 {
			buildState := ""
			if st != nil && st.Mode == constructionUpgradeMode {
				buildState = strconv.Itoa(st.TargetTID)
			}
			result = append(result, guildBuildingDTO(guildItem, pos, tid, buildState))
			continue
		}
		result = append(result, extendPointDTO(pos))
	}

	if err := ctx.Connection.SendCallback("onCreateGuildBuildings", result); err != nil {
		return nil, err
	}

	return result, nil
}
