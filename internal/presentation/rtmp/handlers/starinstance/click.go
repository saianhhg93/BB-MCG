// Open-sourced by BaoLT

// ClickWarMap handler initiates a star instance battle with validation for all party members.
package starinstance

import (
	"fmt"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) ClickWarMap(ctx *rtmp.RPCContext, args []any) (any, error) {
	h.logger.Info("ClickWarMap called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID),
		zap.Any("args", args))

	charID, ok := characterIDFromCtx(ctx)
	if !ok {
		return map[string]any{"c": 0}, nil
	}

	if len(args) < 2 {
		return map[string]any{"c": 0}, nil
	}
	sid, err := parseIntArg(args[0])
	if err != nil || sid < 1 || sid > 12 {
		return map[string]any{"c": 0}, nil
	}
	level, err := parseIntArg(args[1])
	if err != nil || level < 1 || level > 12 {
		return map[string]any{"c": 0}, nil
	}

	partyIDs := h.resolvePartyMembers(ctx, charID)

	result, err := h.service.ClickWarMap(ctx.Context, charID, partyIDs, sid, level)
	if err != nil {
		h.logger.Error("ClickWarMap: service error",
			zap.Int64("char_id", charID),
			zap.Error(err))
		return map[string]any{"c": 0}, nil
	}

	if result.Code == 0 {
		return map[string]any{"c": 0}, nil
	}

	if result.Code != 1 {
		resp := map[string]any{
			"c": result.Code,
			"d": map[string]any{
				"id":   result.OffenderID,
				"name": result.OffenderName,
			},
		}
		h.logger.Warn("ClickWarMap: validation failed",
			zap.Int64("char_id", charID),
			zap.Int("code", result.Code),
			zap.Int64("offender_id", result.OffenderID),
			zap.String("offender_name", result.OffenderName))
		return resp, nil
	}

	if h.combatService != nil {
		playerInFront := ctx.Connection != nil && ctx.Connection.IsPlayerInFront()
		channelID := 0
		if ctx.Connection != nil {
			channelID = ctx.Connection.GetChannelID()
		}
		enemies := []appcombat.NPCTemplateData{{
			ID:          3000 + sid*10 + level,
			Name:        fmt.Sprintf("Thủ Vệ Cung %d (Cấp %d)", sid, level),
			Level:       30 + level*5,
			Life:        5000 + level*2000,
			Attack:      300 + level*80,
			MagicAttack: 300 + level*80,
			Defense:     150 + level*40,
			Speed:       120 + level*10,
			ResCode:     2001,
			BossFlag:    1,
		}}
		battle, bErr := h.combatService.StartPVEBattleWithMultipleEnemies(ctx.Context, charID, 0, channelID, enemies, playerInFront)
		if bErr != nil || battle == nil {
			h.service.RefundWarMapAttempts(ctx.Context, charID, partyIDs)
			h.logger.Warn("ClickWarMap: failed to start StarInstance battle, refunded attempts",
				zap.Int64("char_id", charID),
				zap.Error(bErr))
			return map[string]any{"c": 0}, nil
		}
		battle.BattleType = combatdomain.BattleTypeStarInstance
		battle.WarMapSid = sid
		battle.WarMapLevel = level
		if ctx.Connection != nil {
			battle.AddWatcher(ctx.Connection)
			ctx.Connection.SetBattleID(battle.ID)
		}
		if h.battleService != nil {
			h.battleService.SetTurnDeadline(battle.ID, fmt.Sprintf("%d", charID), ctx.Connection)
		}
		if ctx.Connection != nil {
			snum := result.DailyUsed
			if snum <= 0 {
				snum = 1
			}
			_ = ctx.Connection.SendCallback("updateWarMapStatus", map[string]any{
				"snum": snum,
			})
			battleDTO := battle.ToDTO()
			rtmputils.SendBattleStartCharacterSP(ctx.Connection, strconv.FormatInt(charID, 10), battle.Participants, h.logger)
			_ = ctx.Connection.SendCallback("onBattleStart", map[string]any{
				"battleFieldId": battle.BattleFieldID,
				"cList":         battleDTO["cList"],
				"guest":         false,
				"sneakFlag":     0,
				"bossFlag":      true,
				"airBattle":     false,
			})
		}
		return map[string]any{"c": 1}, nil
	}

	if ctx.Connection != nil {
		snum := result.DailyUsed
		if snum <= 0 {
			snum = 1
		}
		_ = ctx.Connection.SendCallback("updateWarMapStatus", map[string]any{
			"snum": snum,
		})
	}

	return map[string]any{"c": 1}, nil
}

func (h *Handler) resolvePartyMembers(ctx *rtmp.RPCContext, leaderID int64) []int64 {
	if h.groupService == nil {
		return nil
	}
	group, err := h.groupService.GetGroupByMember(ctx.Context, leaderID)
	if err != nil || group == nil || group.LeaderID != leaderID {
		return nil
	}
	ids := make([]int64, 0, len(group.Members))
	for _, m := range group.Members {
		if m.AFK || m.CharID == leaderID {
			continue
		}
		ids = append(ids, m.CharID)
	}
	return ids
}
