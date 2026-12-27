// Desert Treasure boss (684..689) and Bồi Táng Phẩm (898..908) battle entry with group roster, Q3/Q8, and M35 scaling.
package npc

import (
	"context"
	"sort"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) tryHandleDesertTreasureBattleClick(ctx *rtmp.RPCContext, characterID int64, npcID int) (bool, interface{}, error) {
	expectedMap, isDT := dungeonrun.DesertTreasureEncounterMap(npcID)
	if !isDT {
		return false, nil, nil
	}
	curMap := h.currentMap(ctx, characterID)
	if curMap != expectedMap {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn không đứng cùng bản đồ với mục tiêu này.")
		return true, nil, nil
	}
	if h.dungeonRuns == nil || h.combatService == nil || h.stageCombat == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hệ thống chiến đấu phó bản chưa sẵn sàng.")
		return true, nil, nil
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(characterID)
	if !ok || run == nil || run.Dungeon != dungeonrun.DesertTreasureKey {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn cần ở trong phiên Kho Báu Đại Mạc để khiêu chiến.")
		return true, nil, nil
	}
	if run.LeaderID != characterID {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Chỉ trưởng nhóm mới có thể phát động trận đấu này.")
		return true, nil, nil
	}

	afkMap := map[int64]bool{}
	if h.groupService != nil {
		if g, gErr := h.groupService.GetGroupByMember(ctx.Context, characterID); gErr == nil && g != nil {
			for _, m := range g.Members {
				if m.AFK {
					afkMap[m.CharID] = true
				}
			}
		}
	}

	if ctx.Connection == nil || ctx.Connection.IsInBattle() {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn đang trong trận đấu, không thể khiêu chiến.")
		}
		return true, nil, nil
	}
	if afkMap[characterID] {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn đang tạm rời nhóm, không thể khiêu chiến.")
		return true, nil, nil
	}
	if h.charService != nil {
		leaderChar, lErr := h.charService.GetByID(ctx.Context, characterID)
		if lErr != nil || leaderChar == nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể kiểm tra trạng thái nhân vật.")
			return true, nil, nil
		}
		if leaderChar.CurrentHP <= 0 {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn đã hết máu, hãy hồi phục trước khi khiêu chiến.")
			return true, nil, nil
		}
	}

	activeMembers := make([]*dungeonrun.Member, 0, len(run.Members))
	for _, m := range run.Members {
		if m != nil && m.Status == dungeonrun.MemberStatusIn {
			activeMembers = append(activeMembers, m)
		}
	}
	sort.Slice(activeMembers, func(i, j int) bool {
		if activeMembers[i].CharacterID == characterID {
			return true
		}
		if activeMembers[j].CharacterID == characterID {
			return false
		}
		return activeMembers[i].JoinOrder < activeMembers[j].JoinOrder
	})

	roster := make([]int64, 0, len(activeMembers))
	for _, member := range activeMembers {
		mid := member.CharacterID
		if afkMap[mid] {
			continue
		}
		var conn *rtmp.Connection
		if mid == characterID {
			conn = ctx.Connection
		} else if h.rtmpServer != nil {
			conn = h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(mid, 10))
		}
		if conn == nil || conn.IsInBattle() {
			continue
		}
		mMap, _ := conn.GetSceneInfo()
		if mMap != expectedMap {
			continue
		}
		if h.charService != nil {
			if ch, err := h.charService.GetByID(ctx.Context, mid); err == nil && ch != nil && ch.CurrentHP <= 0 {
				continue
			}
		}
		roster = append(roster, mid)
	}
	if len(roster) == 0 {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không có thành viên nào đủ điều kiện vào trận.")
		return true, nil, nil
	}

	if dungeonrun.IsDesertTreasureTreasureNPC(npcID) {
		if run.Progress.KilledTreasures[npcID] {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bồi Táng Phẩm này đã bị tiêu diệt trong phiên hiện tại.")
			return true, nil, nil
		}
	} else if meta, isBoss := dungeonrun.DesertTreasureBosses[npcID]; isBoss {
		if run.Progress.KilledBosses[npcID] && !h.rosterNeedsBossQuestKill(ctx.Context, roster, meta.QuestID, meta.CreatureID) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Boss này đã bị đánh bại trong phiên hiện tại.")
			return true, nil, nil
		}
	}

	enemyTemplates, _, err := h.combatService.BuildNPCTemplatesForCharacter(ctx.Context, characterID, npcID)
	if err != nil || len(enemyTemplates) == 0 {
		if err != nil {
			h.logger.Warn("desert treasure build templates failed", zap.Int("npc_id", npcID), zap.Error(err))
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể khởi tạo đội hình quái.")
		return true, nil, nil
	}
	scaled := dungeonrun.ApplyDesertTreasureM35(npcID, enemyTemplates)
	channelID := ctx.Connection.GetChannelID()
	playerInFront := ctx.Connection.IsPlayerInFront()
	bossCtx := &combatdomain.BossContext{
		BossNID:       npcID,
		Source:        "stage",
		StageKey:      dungeonrun.StageKeyDesertTreasure,
		InstanceRunID: run.ID,
	}
	battle, startErr := h.stageCombat.StartStageBattle(ctx.Context, roster, expectedMap, channelID, scaled, playerInFront, bossCtx)
	if startErr != nil {
		return true, rtmp.ErrorToResponse(startErr), nil
	}
	return true, map[string]interface{}{
		"success":    true,
		"battleId":   battle.ID,
		"battleData": battle.ToDTO(),
	}, nil
}

func (h *Handler) rosterNeedsBossQuestKill(ctx context.Context, roster []int64, questID, creatureID int) bool {
	if h.questService == nil || questID <= 0 || creatureID <= 0 {
		return false
	}
	for _, cid := range roster {
		qp, err := h.questService.GetQuestProgress(ctx, cid, questID)
		if err != nil || qp == nil || qp.Status != 0 {
			continue
		}
		if len(qp.Objectives) == 0 {
			if !qp.IsComplete() {
				return true
			}
			continue
		}
		for _, obj := range qp.Objectives {
			if obj.Target == creatureID && obj.Current < obj.Required {
				return true
			}
		}
	}
	return false
}
