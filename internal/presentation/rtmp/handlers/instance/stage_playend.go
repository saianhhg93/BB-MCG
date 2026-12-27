// Stage battlePlayEnd hook flushing pending rewards for all 3 stage modes and updating Trials HUD / exit.
package instance

import (
	"context"

	appinstance "mcgame-server/internal/application/instance"
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) OnStageBattlePlayEnd(ctx *rtmp.RPCContext, charID int64, battle *combatdomain.Battle) {
	if h == nil || ctx == nil || ctx.Connection == nil || battle == nil || battle.BossCtx == nil {
		return
	}
	switch battle.BossCtx.StageKey {
	case dungeonrun.StageKeyDesertTreasure:
		if h.dungeonRewards != nil && h.charRepo != nil {
			if ch, err := h.charRepo.FindByID(ctx.Context, charID); err == nil && ch != nil {
				if bagFull, notice := h.dungeonRewards.FlushPendingForChar(ctx.Context, ctx.Connection, ch, true); bagFull && notice != "" {
					_ = ctx.Connection.SendCallback("onSystemMidMsg", notice)
				}
			}
		}
		if h.dungeonLife != nil {
			h.dungeonLife.FlushPendingEvictAfterBattle(ctx.Context, charID)
		}
	case stagerun.StageCorridor:
		if h.corridorSvc != nil {
			res, err := h.corridorSvc.FlushPending(ctx.Context, charID)
			rtmputils.SendStageFlushResult(ctx.Context, ctx.Connection, h.itemSvc, charID, res, err, h.logger, stagerun.StageCorridor)
		}
	case stagerun.StageNineFloor:
		h.flushNineFloorPending(ctx, charID)
	case stagerun.StageTrials:
		if h.service == nil {
			return
		}
		active, patch, hud := h.service.TrialsRunStatus(ctx.Context, charID)
		if active {
			_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", hud)
			return
		}
		if patch != nil {
			_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", patch)
		}
		_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", hud)
		oldMap, _ := ctx.Connection.GetSceneInfo()
		h.transportTo(ctx, charID, oldMap, appinstance.SafeReturnMapID, appinstance.SafeReturnX, appinstance.SafeReturnY)
	}
}

func (h *Handler) FlushStagePendingOnLogin(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if h == nil || ctx == nil || char == nil {
		return
	}
	if h.corridorSvc != nil {
		if _, err := h.corridorSvc.FlushPending(ctx.Context, char.ID); err != nil && h.logger != nil {
			h.logger.Warn("stage pre-login pending reward flush error",
				zap.String("stage", stagerun.StageCorridor),
				zap.Int64("char_id", char.ID),
				zap.Error(err))
		}
	}
	if h.service != nil {
		if _, err := h.service.FlushNineFloorPending(ctx.Context, char.ID); err != nil && h.logger != nil {
			h.logger.Warn("stage pre-login pending reward flush error",
				zap.String("stage", stagerun.StageNineFloor),
				zap.Int64("char_id", char.ID),
				zap.Error(err))
		}
	}
}

func (h *Handler) HandleStageLogin(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if h == nil || ctx == nil || ctx.Connection == nil || char == nil {
		return
	}
	if h.service != nil && stagerun.IsTrialsMap(char.MapID) {
		res := h.service.ResumeOrEvictTrialsOnLogin(ctx.Context, char.ID, char.MapID)
		if res.Resume {
			_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", res.HUD)
		} else if res.Evict {
			_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", map[string]interface{}{"num": float64(0), "life": -1})
			h.transportTo(ctx, char.ID, char.MapID, appinstance.SafeReturnMapID, appinstance.SafeReturnX, appinstance.SafeReturnY)
		}
	}
}

func (h *Handler) HandleTrialsTrainerFight(ctx *rtmp.RPCContext, charID int64, floor int) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.service == nil || h.stageCombat == nil || h.gameData == nil {
		return
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	inGroup, isLeader, isAFK, chars, err := h.stageCombat.ResolveStageRoster(ctx.Context, charID, mapID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể kiểm tra thành viên nhóm.")
		return
	}
	if okLeader, msg := stagerun.ValidatePartyLeader(inGroup, isLeader, isAFK); !okLeader {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return
	}
	maxLv, msg, vErr := h.service.ValidateTrialsFight(ctx.Context, chars, mapID, floor)
	if vErr != nil || msg != "" {
		if msg == "" {
			msg = "Không thể khiêu chiến ải Thí Luyện này."
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return
	}
	enemies, bossNID, bErr := stagerun.BuildFormation(h.gameData, stagerun.StageTrials, floor, maxLv, h.logger)
	if bErr != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể tạo trận đấu do thiếu dữ liệu quái.")
		return
	}
	roster := make([]int64, 0, len(chars))
	for _, c := range chars {
		if c != nil {
			roster = append(roster, c.ID)
		}
	}
	bossCtx := &combatdomain.BossContext{
		BossNID:    bossNID,
		Source:     "stage",
		StageKey:   stagerun.StageTrials,
		StageFloor: floor,
	}
	if _, err := h.stageCombat.StartStageBattle(ctx.Context, roster, mapID, ctx.Connection.GetChannelID(), enemies, ctx.Connection.IsPlayerInFront(), bossCtx); err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể bắt đầu trận đấu Thí Luyện.")
	}
}

func (h *Handler) HandleTrialsTrainerLeave(ctx *rtmp.RPCContext, charID int64) {
	_, _ = h.TrialsOut(ctx, nil)
}

func (h *Handler) EvictTimedOutTrialsPlayer(ctx context.Context, charID int64) {
	if h == nil || h.stageCombat == nil {
		return
	}
	conn := h.stageCombat.StageCharacterConn(charID)
	if conn == nil {
		return
	}
	oldMap, _ := conn.GetSceneInfo()
	_ = conn.SendCallback("onUpdateTrialsLifeAndTime", map[string]interface{}{"num": float64(0), "life": -1})
	_ = conn.SendCallback("onSystemMidMsg", "Đã hết thời gian Thí Luyện, bạn được đưa về Đông Huyền Thành.")
	rCtx := &rtmp.RPCContext{Context: ctx, ConnID: conn.ID, Connection: conn}
	h.transportTo(rCtx, charID, oldMap, appinstance.SafeReturnMapID, appinstance.SafeReturnX, appinstance.SafeReturnY)
}
