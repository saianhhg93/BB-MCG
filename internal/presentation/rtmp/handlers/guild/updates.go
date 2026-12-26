// Open-sourced by BaoLT

package guild

import (
	"fmt"
	"math"
	"strconv"

	appguild "mcgame-server/internal/application/guild"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) UpdateGuildMember(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	request, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, pkgerrors.ErrInvalidInput
	}

	memberID, err := parseInt64Arg(request["tableId"])
	if err != nil {
		return nil, err
	}
	newRank, err := parseIntArg(request["newData"])
	if err != nil {
		return nil, err
	}

	member, err := h.guildService.GetMemberByID(ctx.Context, memberID)
	if err != nil {
		return nil, guildError(err)
	}
	if member == nil {
		// guildItem, _, guildErr := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
		// if guildErr != nil {
		// 	return nil, guildError(guildErr)
		// }
		// if guildItem != nil {
		// 	for _, candidate := range guildItem.Members {
		// 		if candidate != nil && candidate.CharacterID == memberID {
		// 			member = candidate
		// 			memberID = candidate.ID
		// 			break
		// 		}
		// 	}
		// }
		_ = ctx.Connection.SendCallback("a", msgGuildMemberNotFound)
		return nil, nil
	}

	if err := h.guildService.PromoteMember(ctx.Context, member.GuildID, characterID, member.CharacterID, newRank); err != nil {
		return nil, guildError(err)
	}

	payload := map[string]interface{}{
		"tableId":    memberID,
		"updateType": "rank",
		"newData":    newRank,
	}

	guildItem, guildErr := h.guildService.GetGuildForClient(ctx.Context, member.GuildID)
	if guildErr == nil {
		h.broadcastGuild(guildItem, "onUpdateGuildMember", payload)
	}

	return payload, nil
}

func (h *Handler) UpdateGuildRank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	rankDataMap, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, pkgerrors.ErrInvalidInput
	}

	guildItem, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil {
		return nil, pkgerrors.ErrNotFound
	}

	settings := appguild.DefaultRankSettings()
	for _, setting := range settings {
		rankValue, ok := setting["rank"]
		if !ok {
			continue
		}
		rankID, rankErr := parseIntArg(rankValue)
		if rankErr != nil {
			continue
		}
		if _, exists := rankDataMap["name"+strconv.Itoa(rankID)]; exists {
			setting["name"] = rankDataMap["name"+strconv.Itoa(rankID)]
		}
		if rankID == 1 {
			continue
		}
		for _, key := range []string{"canAdd", "canQuest", "canSlot", "canInfo", "canDel", "canDuty"} {
			if value, exists := rankDataMap[key+strconv.Itoa(rankID)]; exists {
				if parsed, parseErr := parseIntArg(value); parseErr == nil {
					setting[key] = parsed
				}
			}
		}
	}

	if err := h.guildService.UpdateGuildRankSettings(ctx.Context, guildItem.ID, characterID, settings); err != nil {
		return nil, guildError(err)
	}

	payload := map[string]interface{}{
		"gid":      guildItem.ID,
		"rankData": rankDataMap,
	}

	updatedGuild, _, guildErr := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if guildErr == nil {
		h.broadcastGuild(updatedGuild, "onUpdateGuildRank", payload)
	}

	return payload, nil
}

func (h *Handler) UpdateGuildNotice(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	guildID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	notice, _ := args[1].(string)

	if err := h.guildService.UpdateGuildInfo(ctx.Context, guildID, characterID, notice, ""); err != nil {
		return nil, guildError(err)
	}
	updatedGuild, err := h.guildService.GetGuildForClient(ctx.Context, guildID)
	if err != nil {
		return nil, guildError(err)
	}

	payload := h.guildInfoUpdateDTO(updatedGuild, 3)
	h.broadcastGuild(updatedGuild, "updateGuildInfo", payload)

	return payload, nil
}

func (h *Handler) ChangeGuildName(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	name, _ := args[0].(string)
	if name == "" {
		return nil, pkgerrors.ErrInvalidInput
	}

	guildItem, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil {
		return nil, pkgerrors.ErrNotFound
	}

	updatedGuild, err := h.guildService.UpdateGuildName(ctx.Context, guildItem.ID, characterID, name)
	if err != nil {
		return nil, guildError(err)
	}

	h.broadcastGuild(updatedGuild, "onChangeGuildName", name)
	if h.rtmpServer != nil {
		h.rtmpServer.BroadcastToAll("onChangeGuildName", name)
	}

	return name, nil
}

func (h *Handler) DelGuild(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	guildItem, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil {
		return nil, pkgerrors.ErrNotFound
	}

	memberIDs := make([]int64, 0, len(guildItem.Members))
	for _, member := range guildItem.Members {
		if member == nil {
			continue
		}
		memberIDs = append(memberIDs, member.CharacterID)
	}

	if err := h.guildService.DisbandGuild(ctx.Context, guildItem.ID, characterID); err != nil {
		return nil, guildError(err)
	}

	if h.rtmpServer != nil {
		h.rtmpServer.BroadcastToAll("onDelGuild", guildItem.ID)
	}
	for _, memberID := range memberIDs {
		h.syncCharacterGuildMembership(ctx.Context, memberID, nil)
		h.sendContributionState(memberID, msgGuildLeaveStateApplied)
	}

	return guildItem.ID, nil
}

func (h *Handler) GuildLevelUp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	if _, err := currentCharacterID(ctx); err != nil {
		return nil, err
	}
	_ = ctx.Connection.SendCallback("a", appguild.ErrGuildLevelUpViaMainHall.Error())
	return nil, nil
}

func (h *Handler) AddGuildBankSlotNum(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	guildID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}

	pageCount, err := h.guildService.IncreaseBankPageCount(ctx.Context, guildID, characterID)
	if err != nil {
		return nil, guildError(err)
	}

	updatedGuild, _, guildErr := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if guildErr == nil && updatedGuild != nil {
		payload := map[string]interface{}{"bagSlotNum": pageCount}
		h.broadcastGuild(updatedGuild, "onGuildPropertyRefresh", payload)
		return payload, nil
	}

	return map[string]interface{}{"bagSlotNum": pageCount}, nil
}

func (h *Handler) AddMaxGuildMemberNum(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	guildID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}

	updatedGuild, err := h.guildService.IncreaseMemberCapacity(ctx.Context, guildID, characterID)
	if err != nil {
		return nil, guildError(err)
	}

	payload := map[string]interface{}{"memLimit": updatedGuild.MaxPopulation}
	h.broadcastGuild(updatedGuild, "onGuildPropertyRefresh", payload)

	return payload, nil
}

func (h *Handler) ContribMoney(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	request, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, pkgerrors.ErrInvalidInput
	}

	silverValue, hasSilver := request["s"]
	goldValue, hasGold := request["g"]
	var silver, gold int64
	if hasSilver && silverValue != nil {
		var parseErr error
		silver, parseErr = parseInt64Arg(silverValue)
		if parseErr != nil {
			return nil, pkgerrors.ErrInvalidInput
		}
	}
	if hasGold && goldValue != nil {
		var parseErr error
		gold, parseErr = parseInt64Arg(goldValue)
		if parseErr != nil {
			return nil, pkgerrors.ErrInvalidInput
		}
	}
	if silver < 0 || gold < 0 || (silver == 0 && gold == 0) {
		return nil, pkgerrors.ErrInvalidInput
	}
	if gold > (math.MaxInt64-silver)/2000 {
		return nil, pkgerrors.ErrInvalidInput
	}

	guildItem, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil {
		return nil, pkgerrors.ErrNotFound
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return nil, pkgerrors.ErrSystemError
	}
	if char == nil {
		return nil, pkgerrors.ErrCharacterNotFound
	}
	if char.Money < silver || char.Gold < gold {
		return nil, pkgerrors.ErrInsufficientFunds
	}

	origChar := char.Clone()
	char.Money -= silver
	char.Gold -= gold
	guildMoneyGain := silver + (gold * 2000)
	donateContribGain := guildMoneyGain / 8
	if donateContribGain > math.MaxInt32-int64(char.DonateContrib) {
		return nil, pkgerrors.ErrInvalidInput
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		return nil, pkgerrors.ErrSystemError
	}

	updatedGuild, err := h.guildService.AddContribution(ctx.Context, guildItem.ID, characterID, guildMoneyGain, 0, donateContribGain)
	if err != nil {
		_ = h.charService.Update(ctx.Context, origChar)
		return nil, guildError(err)
	}

	if silver > 0 {
		_ = ctx.Connection.SendCallback("onMinusMoney", characterID, "money", silver, char.Money)
	}
	if gold > 0 {
		_ = ctx.Connection.SendCallback("onMinusMoney", characterID, "gold", gold, char.Gold)
	}
	if guildMoneyGain > 0 {
		h.broadcastGuild(updatedGuild, "onUpdateGuildNumProp", map[string]interface{}{"type": 3, "num": guildMoneyGain})
	}
	if donateContribGain > 0 {
		_ = ctx.Connection.SendCallback("onUpdatePerNumProp", map[string]interface{}{
			"name": char.Name,
			"type": 1,
			"cid":  characterID,
			"num":  donateContribGain,
		})
		if updatedChar, chErr := h.charService.GetByID(ctx.Context, characterID); chErr == nil && updatedChar != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"guildContrib":  updatedChar.GuildContrib,
				"donateContrib": updatedChar.DonateContrib,
			})
		}
	}
	switch {
	case silver > 0 && gold > 0:
		_ = ctx.Connection.SendCallback("onSystemSay", fmt.Sprintf("%s đã quyên góp %d bạc và %d vàng.", char.Name, silver, gold))
	case silver > 0:
		_ = ctx.Connection.SendCallback("onSystemSay", fmt.Sprintf("%s đã quyên góp %d bạc.", char.Name, silver))
	case gold > 0:
		_ = ctx.Connection.SendCallback("onSystemSay", fmt.Sprintf("%s đã quyên góp %d vàng.", char.Name, gold))
	}

	return map[string]interface{}{"ok": true}, nil
}

func (h *Handler) DevelopSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	if h.gameData == nil {
		return nil, pkgerrors.ErrSystemError
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	request, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, pkgerrors.ErrInvalidInput
	}
	guildID, err := parseInt64Arg(request["gid"])
	if err != nil {
		return nil, err
	}
	skillID, err := parseIntArg(request["sid"])
	if err != nil {
		return nil, err
	}

	skill := h.gameData.GetSkill(skillID)
	if skill == nil {
		return nil, pkgerrors.ErrInvalidInput
	}

	if err := h.guildService.DevelopSkill(ctx.Context, guildID, characterID, skillID); err != nil {
		if msg := developSkillErrorMessage(err); msg != "" {
			_ = ctx.Connection.SendCallback("a", msg)
			return nil, nil
		}
		return nil, guildError(err)
	}

	payload := map[string]interface{}{
		"gid":          guildID,
		"sid":          skillID,
		"skillDevData": map[string]interface{}{strconv.Itoa(skillID): 1},
	}

	guildItem, _, guildErr := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if guildErr == nil && guildItem != nil {
		payload["skillDevData"] = h.filteredSkillDevData(guildItem.SkillDevData)
		h.broadcastGuild(guildItem, "onGuildSkillDeveloped", payload)
		h.broadcastGuild(guildItem, "onGuildPropertyRefresh", h.guildConstructionGuildPayload(guildItem))
	}

	return payload, nil
}

func developSkillErrorMessage(err error) string {
	switch err {
	case appguild.ErrGuildSkillLocked,
		appguild.ErrGuildAcademyRequired,
		appguild.ErrGuildLevelTooLow,
		appguild.ErrGuildSkillAlreadyDeveloped,
		appguild.ErrGuildSkillOrderInvalid,
		appguild.ErrInvalidGuildSkill:
		return err.Error()
	case appguild.ErrInsufficientPermission:
		return "Chỉ bang chủ hoặc phó bang mới có thể mở kỹ năng bang hội."
	case appguild.ErrInsufficientFunds:
		return "EXP bang hoặc quỹ bang không đủ."
	case appguild.ErrNotInGuild:
		return "Bạn chưa gia nhập bang hội này."
	default:
		return ""
	}
}
