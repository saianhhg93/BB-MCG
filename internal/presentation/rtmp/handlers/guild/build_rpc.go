// Open-sourced by BaoLT

package guild

import (
	"strconv"
	"strings"

	appguild "mcgame-server/internal/application/guild"
	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

const guildWarehousePanelID = 5

func (h *Handler) ClickBuild(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	rawID, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}
	if h.guildService == nil || h.gameData == nil {
		return nil, pkgerrors.ErrSystemError
	}

	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil || member == nil {
		return nil, pkgerrors.ErrNotFound
	}
	isManager := member.Rank <= domainguild.RankViceLeader

	if rawID > 0 && rawID < guildBuildingIDBase {
		if findExtendPosition(h.gameData, guildMapID, rawID) == nil {
			return nil, pkgerrors.ErrNotFound
		}
		if guildItem.Buildings[rawID] > 0 || h.getConstructionState(guildItem.ID, rawID) != nil {
			return nil, pkgerrors.ErrNotFound
		}
		payload := map[string]interface{}{"bid": rawID}
		if isManager {
			payload["1"] = map[string]interface{}{
				"name": "Xây dựng",
				"func": "showNewBuildManager",
				"bid":  rawID,
			}
		}
		ctx.Connection.SetLastGuildBuildContext(rawID, 0)
		if err := ctx.Connection.SendCallbackSync("onExtBuildFuncList", payload); err != nil {
			return nil, err
		}
		return payload, nil
	}

	if rawID <= guildBuildingIDBase {
		return nil, pkgerrors.ErrNotFound
	}
	extID := rawID - guildBuildingIDBase
	if findExtendPosition(h.gameData, guildMapID, extID) == nil {
		return nil, pkgerrors.ErrNotFound
	}
	st := h.getConstructionState(guildItem.ID, extID)
	curTID := guildItem.Buildings[extID]
	if st == nil && curTID == 0 {
		return nil, pkgerrors.ErrNotFound
	}

	items := make([]map[string]interface{}, 0, 6)
	if st != nil && isManager {
		items = append(items, map[string]interface{}{
			"name": "Tiến độ",
			"func": "showBuildProgress",
			"bid":  rawID,
		})
	}
	if curTID > 0 {
		tpl := h.gameData.GetBuilding(curTID)
		items = append(items, map[string]interface{}{
			"name": "Thông tin",
			"func": "showBuildInfo",
			"bid":  rawID,
		})
		if st == nil && isManager && hasNextBuildingLevel(h.gameData, tpl) {
			items = append(items, map[string]interface{}{
				"name": "Nâng cấp",
				"func": "showUpgradeManager",
				"bid":  rawID,
			})
		}
		if tpl != nil {
			if strings.Contains(tpl.FuncScript, "showGuildWarehouse") {
				items = append(items, map[string]interface{}{
					"name": "Kho bang",
					"func": "showGuildWarehouse",
					"bid":  rawID,
				})
			}
			if strings.Contains(tpl.FuncScript, "showDonatePanel") {
				items = append(items, map[string]interface{}{
					"name": "Quyên góp",
					"func": "showDonatePanel",
					"bid":  rawID,
				})
			}
			if strings.Contains(tpl.FuncScript, "showGuildSkillPanel") {
				items = append(items, map[string]interface{}{
					"name": "Kỹ năng bang",
					"func": "showGuildSkillPanel",
					"bid":  rawID,
				})
			}
		}
	}

	payload := map[string]interface{}{"bid": rawID}
	for i, item := range items {
		payload[strconv.Itoa(i+1)] = item
	}
	ctx.Connection.SetLastGuildBuildContext(rawID, curTID)
	if err := ctx.Connection.SendCallbackSync("onGuildBuildFuncList", payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func (h *Handler) ExecBuildFunc(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	funcName, ok := args[0].(string)
	if !ok || funcName == "" {
		return nil, pkgerrors.ErrInvalidInput
	}

	bid := 0
	if len(args) > 1 {
		if parsed, parseErr := parseIntArg(args[1]); parseErr == nil {
			bid = parsed
		}
	}
	if bid == 0 {
		bid, _ = ctx.Connection.GetLastGuildBuildContext()
	}
	if h.guildService == nil || h.gameData == nil {
		return nil, pkgerrors.ErrSystemError
	}

	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil || member == nil {
		return nil, pkgerrors.ErrNotFound
	}
	isManager := member.Rank <= domainguild.RankViceLeader

	switch funcName {
	case "showNewBuildManager", "extInfo":
		if !isManager {
			return nil, guildError(appguild.ErrInsufficientPermission)
		}
		if findExtendPosition(h.gameData, guildMapID, bid) == nil {
			return nil, pkgerrors.ErrNotFound
		}
		if guildItem.Buildings[bid] > 0 || h.getConstructionState(guildItem.ID, bid) != nil {
			return nil, guildError(appguild.ErrInvalidBuildingState)
		}
		if err := ctx.Connection.SendCallback("onShowNewBuildManager", bid); err != nil {
			return nil, err
		}
		return nil, nil
	case "showUpgradeManager":
		if !isManager {
			return nil, guildError(appguild.ErrInsufficientPermission)
		}
		if bid <= guildBuildingIDBase {
			return nil, pkgerrors.ErrNotFound
		}
		extID := bid - guildBuildingIDBase
		curTID := guildItem.Buildings[extID]
		if curTID <= 0 || h.getConstructionState(guildItem.ID, extID) != nil {
			return nil, guildError(appguild.ErrInvalidBuildingState)
		}
		if !hasNextBuildingLevel(h.gameData, h.gameData.GetBuilding(curTID)) {
			return nil, guildError(appguild.ErrInvalidBuildingState)
		}
		if err := ctx.Connection.SendCallback("onShowUpgradeManager", bid); err != nil {
			return nil, err
		}
		return nil, nil
	case "showBuildProgress":
		if !isManager {
			return nil, guildError(appguild.ErrInsufficientPermission)
		}
		if bid <= guildBuildingIDBase {
			return nil, pkgerrors.ErrNotFound
		}
		extID := bid - guildBuildingIDBase
		if h.getConstructionState(guildItem.ID, extID) == nil {
			return nil, pkgerrors.ErrNotFound
		}
		if err := ctx.Connection.SendCallback("onShowBuildProgress", bid); err != nil {
			return nil, err
		}
		return nil, nil
	case "showBuildInfo", "buildInfo":
		if bid <= guildBuildingIDBase {
			return nil, pkgerrors.ErrNotFound
		}
		extID := bid - guildBuildingIDBase
		if guildItem.Buildings[extID] <= 0 {
			return nil, pkgerrors.ErrNotFound
		}
		if err := ctx.Connection.SendCallback("onShowBuildInfo", bid); err != nil {
			return nil, err
		}
		return nil, nil
	case "showGuildWarehouse":
		if !h.execBuildHasFunc(guildItem, bid, "showGuildWarehouse") {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoFunc)
			return nil, pkgerrors.ErrNotFound
		}
		if err := ctx.Connection.SendCallback("onShowGuildWarehouse", guildWarehousePanelID); err != nil {
			return nil, err
		}
		return nil, nil
	case "showDonatePanel":
		if !h.execBuildHasFunc(guildItem, bid, "showDonatePanel") {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoFunc)
			return nil, pkgerrors.ErrNotFound
		}
		if err := ctx.Connection.SendCallback("onShowDonatePanel", guildWarehousePanelID); err != nil {
			return nil, err
		}
		return nil, nil
	case "showGuildSkillPanel":
		if !h.execBuildHasFunc(guildItem, bid, "showGuildSkillPanel") {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoFunc)
			return nil, pkgerrors.ErrNotFound
		}
		payload, err := h.buildGuildSkillPanelPayload(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if err := ctx.Connection.SendCallback("onShowGuildSkillPanel", payload); err != nil {
			return nil, err
		}
		return nil, nil
	default:
		return nil, pkgerrors.ErrInvalidInput
	}
}

func (h *Handler) execBuildHasFunc(guildItem *domainguild.Guild, bid int, funcName string) bool {
	if guildItem == nil || bid <= guildBuildingIDBase || h.gameData == nil {
		return false
	}
	extID := bid - guildBuildingIDBase
	curTID := guildItem.Buildings[extID]
	if curTID <= 0 {
		return false
	}
	return buildingHasFunc(h.gameData.GetBuilding(curTID), funcName)
}
