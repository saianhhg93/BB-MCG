// Open-sourced by BaoLT

package guild

import (
	"context"
	"strings"

	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
)

const (
	msgGuildNoMembership    = "Bạn chưa gia nhập bang hội."
	msgGuildBuildEmptyHint  = "Ô đất trống, bang chủ hoặc phó bang có thể xây dựng công trình."
	msgGuildBuildWaitLeader = "Hãy gọi bang chủ hoặc phó bang đến xây dựng công trình."
	msgGuildBuildInProgress = "Công trình đang được xây dựng."
	msgGuildBuildIdle       = "Mọi người hãy đến xây dựng"
	msgGuildBuildNeedMgr    = "Chỉ bang chủ hoặc phó bang mới có thể thực hiện."
	msgGuildBuildOccupied   = "Ô đất này đang có công trình."
	msgGuildBuildNotBuilt   = "Ô đất này chưa có công trình."
	msgGuildBuildNoUpgrade  = "Công trình này không thể nâng cấp lúc này."
	msgGuildBuildNoProgress = "Công trình này hiện không trong quá trình xây dựng."
	msgGuildBuildNoFunc     = "Công trình này không có chức năng đó."
)

func (h *Handler) ActiveBuildExtIDs(ctx context.Context, characterID int64) map[int]bool {
	if h.guildService == nil {
		return nil
	}
	guildItem, err := h.guildService.GetGuildByMember(ctx, characterID)
	if err != nil || guildItem == nil {
		return nil
	}
	states := h.snapshotGuildConstructionStates(guildItem.ID)
	if len(states) == 0 {
		return nil
	}
	out := make(map[int]bool, len(states))
	for extID := range states {
		out[extID] = true
	}
	return out
}

func (h *Handler) BuildNPCMenu(ctx *rtmp.RPCContext, characterID int64, npcID int, extID int) (string, []map[string]interface{}, error) {
	if h.guildService == nil || h.gameData == nil {
		return msgGuildNoMembership, nil, nil
	}
	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return "", nil, guildError(err)
	}
	if guildItem == nil || member == nil {
		return msgGuildNoMembership, nil, nil
	}
	if findExtendPosition(h.gameData, guildMapID, extID) == nil {
		return msgGuildBuildNotBuilt, nil, nil
	}

	st := h.getConstructionState(guildItem.ID, extID)
	curTID := guildItem.Buildings[extID]
	isManager := member.Rank <= domainguild.RankViceLeader
	ctx.Connection.SetLastGuildBuildContext(extID, curTID)

	options := make([]map[string]interface{}, 0, 5)
	if curTID == 0 && st == nil {
		if isManager {
			options = append(options, map[string]interface{}{"label": "Xây dựng", "func": "guild_build_new"})
			return msgGuildBuildEmptyHint, options, nil
		}
		return msgGuildBuildWaitLeader, options, nil
	}

	if st != nil {
		if isManager {
			options = append(options, map[string]interface{}{"label": "Tiến độ công trình", "func": "guild_build_progress"})
		}
		if curTID > 0 {
			options = append(options, map[string]interface{}{"label": "Thông tin công trình", "func": "guild_build_info"})
			options = appendBuildingScriptMenuOptions(options, h.gameData.GetBuilding(curTID))
		}
		return msgGuildBuildInProgress, options, nil
	}

	options = append(options, map[string]interface{}{"label": "Thông tin công trình", "func": "guild_build_info"})
	tpl := h.gameData.GetBuilding(curTID)
	if isManager && hasNextBuildingLevel(h.gameData, tpl) {
		options = append(options, map[string]interface{}{"label": "Nâng cấp công trình", "func": "guild_build_upgrade"})
	}
	options = appendBuildingScriptMenuOptions(options, tpl)
	return msgGuildBuildIdle, options, nil
}

func (h *Handler) ExecBuildNPCScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	switch funcID {
	case "guild_build_new", "startConstruction",
		"guild_build_upgrade", "guild_build_progress",
		"guild_build_info", "buildInfo",
		"showGuildWarehouse", "showDonatePanel", "showGuildSkillPanel":
	default:
		return false, nil
	}

	if h.guildService == nil || h.gameData == nil {
		_ = ctx.Connection.SendCallback("a", msgGuildNoMembership)
		return true, nil
	}
	extID, _ := ctx.Connection.GetLastGuildBuildContext()
	if extID > guildBuildingIDBase {
		extID -= guildBuildingIDBase
	}
	if extID <= 0 || findExtendPosition(h.gameData, guildMapID, extID) == nil {
		_ = ctx.Connection.SendCallback("a", msgGuildBuildNotBuilt)
		return true, nil
	}

	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return true, guildError(err)
	}
	if guildItem == nil || member == nil {
		_ = ctx.Connection.SendCallback("a", msgGuildNoMembership)
		return true, nil
	}

	isManager := member.Rank <= domainguild.RankViceLeader
	curTID := guildItem.Buildings[extID]
	st := h.getConstructionState(guildItem.ID, extID)
	buildID := guildBuildingIDBase + extID

	switch funcID {
	case "guild_build_new", "startConstruction":
		if !isManager {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNeedMgr)
			return true, nil
		}
		if curTID > 0 || st != nil {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildOccupied)
			return true, nil
		}
		return true, ctx.Connection.SendCallback("onShowNewBuildManager", extID)
	case "guild_build_upgrade":
		if !isManager {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNeedMgr)
			return true, nil
		}
		if curTID <= 0 || st != nil || !hasNextBuildingLevel(h.gameData, h.gameData.GetBuilding(curTID)) {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoUpgrade)
			return true, nil
		}
		return true, ctx.Connection.SendCallback("onShowUpgradeManager", buildID)
	case "guild_build_progress":
		if !isManager {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNeedMgr)
			return true, nil
		}
		if st == nil {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoProgress)
			return true, nil
		}
		return true, ctx.Connection.SendCallback("onShowBuildProgress", buildID)
	case "guild_build_info", "buildInfo":
		if curTID <= 0 {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNotBuilt)
			return true, nil
		}
		return true, ctx.Connection.SendCallback("onShowBuildInfo", buildID)
	case "showGuildWarehouse":
		if curTID <= 0 || !buildingHasFunc(h.gameData.GetBuilding(curTID), "showGuildWarehouse") {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoFunc)
			return true, nil
		}
		return true, ctx.Connection.SendCallback("onShowGuildWarehouse", guildWarehousePanelID)
	case "showDonatePanel":
		if curTID <= 0 || !buildingHasFunc(h.gameData.GetBuilding(curTID), "showDonatePanel") {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoFunc)
			return true, nil
		}
		return true, ctx.Connection.SendCallback("onShowDonatePanel", guildWarehousePanelID)
	case "showGuildSkillPanel":
		if curTID <= 0 || !buildingHasFunc(h.gameData.GetBuilding(curTID), "showGuildSkillPanel") {
			_ = ctx.Connection.SendCallback("a", msgGuildBuildNoFunc)
			return true, nil
		}
		payload, err := h.buildGuildSkillPanelPayload(ctx.Context, characterID)
		if err != nil {
			return true, err
		}
		return true, ctx.Connection.SendCallback("onShowGuildSkillPanel", payload)
	default:
		return false, nil
	}
}

func buildingHasFunc(tpl *models.BuildingTemplate, fn string) bool {
	return tpl != nil && strings.Contains(tpl.FuncScript, fn)
}

func appendBuildingScriptMenuOptions(options []map[string]interface{}, tpl *models.BuildingTemplate) []map[string]interface{} {
	if tpl == nil {
		return options
	}
	if strings.Contains(tpl.FuncScript, "showGuildWarehouse") {
		options = append(options, map[string]interface{}{"label": "Kho bang", "func": "showGuildWarehouse"})
	}
	if strings.Contains(tpl.FuncScript, "showDonatePanel") {
		options = append(options, map[string]interface{}{"label": "Quyên góp", "func": "showDonatePanel"})
	}
	if strings.Contains(tpl.FuncScript, "showGuildSkillPanel") {
		options = append(options, map[string]interface{}{"label": "Kỹ năng bang", "func": "showGuildSkillPanel"})
	}
	return options
}
