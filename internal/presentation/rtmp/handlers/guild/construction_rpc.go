// Open-sourced by BaoLT

package guild

import (
	"fmt"
	"strconv"

	appguild "mcgame-server/internal/application/guild"
	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	constructionCreateMode     = 2
	constructionUpgradeMode    = 1
	constructionPlaceholderTID = 10
	constructionActorType      = 2
)

type constructionKey struct {
	GuildID  int64
	ExtendID int
}

type constructionState struct {
	BuildID     int
	ExtendID    int
	PreviousTID int
	TargetTID   int
	MapID       int
	PosX        int
	PosY        int
	PosDir      int
	GuildID     int64
	Mode        int
	Finishing   bool
}

func (h *Handler) StartConstruction(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	if len(args) < 1 {
		buildID, _ := ctx.Connection.GetLastGuildBuildContext()
		if buildID <= 0 {
			return nil, pkgerrors.ErrInvalidArgs
		}
		return buildID, nil
	}
	return parseIntArg(args[0])
}

func (h *Handler) ConstructBuild(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 4 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	if h.guildService == nil || h.gameData == nil {
		return nil, pkgerrors.ErrSystemError
	}

	rawID, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}
	targetTID, err := parseIntArg(args[1])
	if err != nil {
		return nil, err
	}
	mode, err := parseIntArg(args[2])
	if err != nil {
		return nil, err
	}
	if mode != constructionCreateMode && mode != constructionUpgradeMode {
		return nil, guildError(appguild.ErrInvalidBuildingState)
	}

	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil || member == nil {
		return nil, pkgerrors.ErrNotFound
	}
	if member.Rank > domainguild.RankViceLeader {
		return nil, guildError(appguild.ErrInsufficientPermission)
	}

	var extID int
	switch mode {
	case constructionCreateMode:
		extID = rawID
	case constructionUpgradeMode:
		if rawID <= guildBuildingIDBase {
			return nil, guildError(appguild.ErrInvalidBuildingState)
		}
		extID = rawID - guildBuildingIDBase
	}
	buildID := guildBuildingIDBase + extID

	pos := findExtendPosition(h.gameData, guildMapID, extID)
	if pos == nil {
		return nil, pkgerrors.ErrNotFound
	}
	targetTpl := h.gameData.GetBuilding(targetTID)
	if targetTpl == nil {
		return nil, pkgerrors.ErrNotFound
	}

	state := &constructionState{
		BuildID:     buildID,
		ExtendID:    extID,
		PreviousTID: guildItem.Buildings[extID],
		TargetTID:   targetTID,
		MapID:       guildMapID,
		PosX:        int(pos.PosX),
		PosY:        int(pos.PosY),
		PosDir:      int(pos.PosDir),
		GuildID:     guildItem.ID,
		Mode:        mode,
	}

	key := constructionKey{GuildID: guildItem.ID, ExtendID: extID}
	h.buildMu.Lock()
	if h.buildStates[key] != nil {
		h.buildMu.Unlock()
		return nil, guildError(appguild.ErrInvalidBuildingState)
	}
	activeCreates := h.listGuildActiveCreatesLocked(guildItem.ID)
	if err := validateBuildingRules(h.gameData, guildItem, extID, targetTpl, mode, activeCreates); err != nil {
		h.buildMu.Unlock()
		return nil, guildError(err)
	}
	h.buildStates[key] = state
	h.buildMu.Unlock()

	ctx.Connection.SetLastGuildBuildContext(buildID, targetTID)

	var payload map[string]interface{}
	if mode == constructionCreateMode {
		payload = map[string]interface{}{
			"extendId":   extID,
			"buildState": strconv.Itoa(targetTID),
			"mid":        strconv.Itoa(guildMapID),
			"posY":       strconv.Itoa(state.PosY),
			"gid":        guildItem.ID,
			"id":         buildID,
			"layer":      1,
			"posX":       strconv.Itoa(state.PosX),
			"tid":        constructionPlaceholderTID,
			"posDir":     strconv.Itoa(state.PosDir),
		}
		h.broadcastGuildOrCaller(ctx.Connection, guildItem, "onCreateBuild", payload)
	} else {
		payload = map[string]interface{}{
			"extendId":   extID,
			"buildState": strconv.Itoa(targetTID),
			"mid":        strconv.Itoa(guildMapID),
			"posY":       strconv.Itoa(state.PosY),
			"gid":        guildItem.ID,
			"id":         buildID,
			"layer":      1,
			"posX":       strconv.Itoa(state.PosX),
			"tid":        strconv.Itoa(state.PreviousTID),
			"posDir":     strconv.Itoa(state.PosDir),
		}
		h.broadcastGuildOrCaller(ctx.Connection, guildItem, "reloadBuild", payload)
	}

	h.broadcastGuildOrCaller(ctx.Connection, guildItem, "setBuildNpcState", map[string]interface{}{
		"state": 1,
		"eid":   extID,
	})

	if h.charService != nil {
		if char, charErr := h.charService.GetByID(ctx.Context, characterID); charErr == nil && char != nil {
			h.broadcastGuildOrCaller(ctx.Connection, guildItem, "onSay", h.guildConstructionChatPayload(
				char.ID,
				char.Name,
				h.guildConstructionGuildPayload(guildItem),
				fmt.Sprintf("Bắt đầu xây dựng %s, các thành viên ai có tiền góp tiền, ai có sức góp sức.", targetTpl.Name),
				ctx.Connection.GetChannelID(),
			))
		}
	}
	return payload, nil
}

func (h *Handler) FinishCreate(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.finishConstruction(ctx, args, false)
}

func (h *Handler) FinishUpgrade(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.finishConstruction(ctx, args, true)
}

func (h *Handler) ResetConstruction(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	if h.guildService == nil || h.gameData == nil {
		return nil, pkgerrors.ErrSystemError
	}
	buildID, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}
	if buildID <= guildBuildingIDBase {
		return nil, pkgerrors.ErrNotFound
	}
	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil || member == nil {
		return nil, pkgerrors.ErrNotFound
	}
	if member.Rank > domainguild.RankViceLeader {
		return nil, guildError(appguild.ErrInsufficientPermission)
	}

	extID := buildID - guildBuildingIDBase
	key := constructionKey{GuildID: guildItem.ID, ExtendID: extID}
	h.buildMu.Lock()
	state := h.buildStates[key]
	if state == nil || state.Finishing {
		h.buildMu.Unlock()
		return nil, pkgerrors.ErrNotFound
	}
	delete(h.buildStates, key)
	h.buildMu.Unlock()

	if state.Mode == constructionCreateMode {
		pos := findExtendPosition(h.gameData, guildMapID, extID)
		if pos != nil {
			h.broadcastGuildOrCaller(ctx.Connection, guildItem, "onCancelCreate", map[string]interface{}{
				"bid": buildID,
				"ext": extendPointDTO(pos),
			})
		}
	} else {
		h.broadcastGuildOrCaller(ctx.Connection, guildItem, "onCancelUpgrade", map[string]interface{}{
			"bid": buildID,
		})
	}
	h.broadcastGuildOrCaller(ctx.Connection, guildItem, "setBuildNpcState", map[string]interface{}{
		"state": 0,
		"eid":   extID,
	})
	return map[string]interface{}{"success": true}, nil
}

func (h *Handler) finishConstruction(ctx *rtmp.RPCContext, args []interface{}, upgrade bool) (interface{}, error) {
	args = trimResponderArg(args)
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	if h.guildService == nil || h.gameData == nil {
		return nil, pkgerrors.ErrSystemError
	}
	buildID, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}
	if buildID <= guildBuildingIDBase {
		return nil, pkgerrors.ErrNotFound
	}

	guildItem, member, err := h.guildService.GetGuildByMemberForClient(ctx.Context, characterID)
	if err != nil {
		return nil, guildError(err)
	}
	if guildItem == nil || member == nil {
		return nil, pkgerrors.ErrNotFound
	}
	if member.Rank > domainguild.RankViceLeader {
		return nil, guildError(appguild.ErrInsufficientPermission)
	}

	extID := buildID - guildBuildingIDBase
	expectedMode := constructionCreateMode
	if upgrade {
		expectedMode = constructionUpgradeMode
	}
	key := constructionKey{GuildID: guildItem.ID, ExtendID: extID}
	h.buildMu.Lock()
	state := h.buildStates[key]
	if state == nil || state.Mode != expectedMode || state.Finishing {
		h.buildMu.Unlock()
		return nil, pkgerrors.ErrNotFound
	}
	state.Finishing = true
	activeCreates := h.listGuildActiveCreatesLocked(guildItem.ID)
	h.buildMu.Unlock()

	releaseFinishing := func() {
		h.buildMu.Lock()
		if cur := h.buildStates[key]; cur == state {
			cur.Finishing = false
		}
		h.buildMu.Unlock()
	}

	buildTpl := h.gameData.GetBuilding(state.TargetTID)
	if buildTpl == nil {
		releaseFinishing()
		return nil, pkgerrors.ErrNotFound
	}
	if err := validateBuildingRules(h.gameData, guildItem, extID, buildTpl, state.Mode, activeCreates); err != nil {
		releaseFinishing()
		return nil, guildError(err)
	}
	if err := checkGuildBuildingResources(guildItem, buildTpl); err != nil {
		releaseFinishing()
		return nil, guildError(err)
	}

	newGuildLevel := 0
	if buildTpl.CodeName == "BUILD100001" {
		newGuildLevel = int(buildTpl.Level)
	}
	updatedGuild, slotChanges, err := h.guildService.CompleteGuildBuilding(ctx.Context, characterID, domainguild.CompleteBuildingRequest{
		GuildID:       guildItem.ID,
		ExtendID:      extID,
		ExpectedTID:   state.PreviousTID,
		TargetTID:     state.TargetTID,
		MoneyCost:     int64(buildTpl.MoneyCost),
		ExpCost:       int64(buildTpl.ExpCost),
		GenMCost:      int(buildTpl.GenMCost),
		RareMCost:     int(buildTpl.RareMCost),
		SPMCost:       int(buildTpl.SPMCost),
		NewGuildLevel: newGuildLevel,
	})
	if err != nil {
		releaseFinishing()
		return nil, guildError(err)
	}

	h.buildMu.Lock()
	delete(h.buildStates, key)
	h.buildMu.Unlock()

	for _, ch := range slotChanges {
		if ch.Deleted {
			h.broadcastGuildOrCaller(ctx.Connection, updatedGuild, "onDelGuildSlot", float64(ch.SlotID), ch.SID)
		} else {
			h.broadcastGuildOrCaller(ctx.Connection, updatedGuild, "onUpGuildSlotStackNum", map[string]interface{}{
				"id":    ch.SlotID,
				"value": ch.StackNum,
			})
		}
	}

	propertyPayload := h.guildConstructionGuildPayload(updatedGuild)
	h.broadcastGuildOrCaller(ctx.Connection, updatedGuild, "onGuildPropertyRefresh", propertyPayload)

	reloadPayload := map[string]interface{}{
		"extendId":   state.ExtendID,
		"buildState": "",
		"mid":        strconv.Itoa(state.MapID),
		"posY":       strconv.Itoa(state.PosY),
		"gid":        updatedGuild.ID,
		"id":         state.BuildID,
		"layer":      1,
		"timeStamp":  nil,
		"posX":       strconv.Itoa(state.PosX),
		"tid":        strconv.Itoa(state.TargetTID),
		"posDir":     strconv.Itoa(state.PosDir),
	}
	h.broadcastGuildOrCaller(ctx.Connection, updatedGuild, "reloadBuild", reloadPayload)
	h.broadcastGuildOrCaller(ctx.Connection, updatedGuild, "setBuildNpcState", map[string]interface{}{
		"state": 0,
		"eid":   state.ExtendID,
	})

	if h.charService != nil {
		if char, charErr := h.charService.GetByID(ctx.Context, characterID); charErr == nil && char != nil {
			message := fmt.Sprintf("Bang hội xây dựng thành công %s", buildTpl.Name)
			if upgrade {
				message = fmt.Sprintf("Bang hội nâng cấp thành công %s", buildTpl.Name)
			}
			h.broadcastGuildOrCaller(ctx.Connection, updatedGuild, "onSay", h.guildConstructionChatPayload(char.ID, char.Name, propertyPayload, message, ctx.Connection.GetChannelID()))
		}
	}
	return reloadPayload, nil
}
