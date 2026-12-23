// Open-sourced by BaoLT

// PPVE tower handler implements challengeNextFloor and ppLevelUpPetIcon for the Pet PVE tower feature.
// Pushes changePPLoadingState(cid) then onSendReplayPPVEPanel(result, floor, replayId, rankList, myRank).
// Battle result constants match GamePredef on the Flash client: BATTLE_WIN=1, BATTLE_LOSE=2, BATTLE_NOT_END=-1
// (the last one only after 24 rounds without a winner). A refused challenge pushes the panel state again, which
// hides the loading mask without showing a battle report, plus the reason.
package activity

import (
	"context"

	apppet "mcgame-server/internal/application/pet"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	ppveBattleWin    = 1
	ppveBattleLose   = 2
	ppveBattleNotEnd = -1
)

func (h *Handler) ChallengeNextFloor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charIDStr, characterID, err := h.characterID(ctx, "ChallengeNextFloor")
	if err != nil {
		return nil, err
	}

	if h.ppveService == nil {
		h.logger.Warn("ChallengeNextFloor: ppveService not configured",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.String("char_id", charIDStr))
		h.sendActivityCallback(ctx, "changePPLoadingState", characterID)
		return nil, nil
	}

	reqCtx := ctx.Context
	if reqCtx == nil {
		reqCtx = context.Background()
	}

	h.sendActivityCallback(ctx, "changePPLoadingState", characterID)

	result, err := h.ppveService.ChallengeNextFloor(reqCtx, characterID)
	if err != nil {
		if state, stateErr := h.ppveService.InitPanel(reqCtx, characterID); stateErr == nil {
			h.pushPPVEUpdate(ctx, state)
		}
		return nil, h.refusePPVE(ctx, "ChallengeNextFloor", err)
	}

	battleResult := ppveBattleWin
	switch {
	case result.Unfinished:
		battleResult = ppveBattleNotEnd
	case !result.Won:
		battleResult = ppveBattleLose
	}
	h.logger.Info("ChallengeNextFloor: fought",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("floor", result.FloorNum),
		zap.Int("result", battleResult),
		zap.String("replay_id", result.ReplayID))

	h.pushPPVEUpdate(ctx, result.State)
	h.sendActivityCallback(ctx, "onSendReplayPPVEPanel",
		battleResult,
		result.FloorNum,
		result.ReplayID,
		buildPPVERankList(result.RankList),
		result.MyRank,
	)
	h.grantPPVEFloorItem(ctx, characterID, result.AwardItem)
	return nil, nil
}

func (h *Handler) grantPPVEFloorItem(ctx *rtmp.RPCContext, characterID int64, templateID int) {
	if templateID <= 0 || h.itemService == nil {
		return
	}
	added, err := h.itemService.AddItemWithBind(h.ppveContext(ctx), characterID, templateID, domainitem.ItemTypeConsumable, 1, true)
	if err != nil {
		h.logger.Error("ChallengeNextFloor: floor item not granted",
			zap.Int64("character_id", characterID),
			zap.Int("template_id", templateID),
			zap.Error(err))
		h.sendActivityCallback(ctx, "onMidNote", "Túi đồ đã đầy, không thể nhận vật phẩm thưởng tầng!")
		return
	}
	itemDTO := h.buildActivityItemDTO(added)
	h.sendActivityCallback(ctx, "onAddItem", itemDTO)
	h.sendActivityCallback(ctx, "onAddCharactorSlot", itemDTO)
}

func buildPPVERankList(entries []apppet.PPVERankEntry) []interface{} {
	out := make([]interface{}, 0, len(entries))
	for _, e := range entries {
		out = append(out, map[string]interface{}{
			"cid":      e.CID,
			"classId":  e.ClassID,
			"floorNum": e.FloorNum,
			"level":    e.Level,
			"name":     e.Name,
		})
	}
	return out
}

func (h *Handler) PPLevelUpPetIcon(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "PPLevelUpPetIcon")
	if err != nil || h.ppveService == nil || len(args) < 1 {
		return nil, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, nil
	}
	partIdx, ok1 := parseIntArg(req["partIndex"])
	iconIdx, ok2 := parseIntArg(req["iconIndex"])
	if !ok1 || !ok2 {
		return nil, nil
	}
	state, opErr := h.ppveService.LevelUpPetIcon(h.ppveContext(ctx), characterID, partIdx, iconIdx)
	if opErr != nil {
		return nil, h.refusePPVE(ctx, "PPLevelUpPetIcon", opErr)
	}
	h.pushPPVEUpdate(ctx, state)
	return nil, nil
}
