// Stage combat bridge reusing group roster lookup and battle start notification helpers.
package combat

import (
	"context"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
)

type StagePlayEndHook interface {
	OnStageBattlePlayEnd(ctx *rtmp.RPCContext, charID int64, battle *combatdomain.Battle)
}

func (h *Handler) SetStagePlayEndHook(hook StagePlayEndHook) {
	h.stagePlayEnd = hook
}

func (h *Handler) SetPostBattleClearHook(fn func(ctx context.Context, charID int64)) {
	h.postBattleClear = fn
}

func (h *Handler) ResolveStageRoster(ctx context.Context, callerID int64, mapID int) (inGroup bool, isLeader bool, isAFK bool, chars []*domainchar.Character, err error) {
	if h.groupService != nil {
		if group, gErr := h.groupService.GetGroupByMember(ctx, callerID); gErr == nil && group != nil {
			inGroup = true
			isLeader = group.LeaderID == callerID
			for _, m := range group.Members {
				if m.CharID == callerID {
					isAFK = m.AFK
					break
				}
			}
			if !isLeader && !isAFK {
				return inGroup, isLeader, isAFK, nil, nil
			}
		}
	}
	ids := h.eligibleBattleRoster(ctx, callerID, mapID)
	chars = make([]*domainchar.Character, 0, len(ids))
	for _, id := range ids {
		c, cErr := h.charService.GetByID(ctx, id)
		if cErr != nil {
			return inGroup, isLeader, isAFK, nil, cErr
		}
		if c != nil {
			chars = append(chars, c)
		}
	}
	return inGroup, isLeader, isAFK, chars, nil
}

func (h *Handler) StartStageBattle(
	ctx context.Context,
	roster []int64,
	mapID int,
	channelID int,
	enemyTemplates []appcombat.NPCTemplateData,
	playerInFront bool,
	bossCtx *combatdomain.BossContext,
) (*combatdomain.Battle, error) {
	if h.combatService == nil {
		return nil, nil
	}
	battle, err := h.combatService.StartStageBattle(ctx, roster, mapID, channelID, enemyTemplates, playerInFront, bossCtx)
	if err != nil {
		return nil, err
	}
	h.notifyBattleStarted(battle)
	return battle, nil
}

func (h *Handler) IsCharacterInBattle(charID int64) bool {
	if h.combatService == nil || charID <= 0 {
		return false
	}
	b, _ := h.combatService.GetPlayerBattle(charID)
	return b != nil && b.IsActive()
}

func (h *Handler) StageCharacterConn(charID int64) *rtmp.Connection {
	if h.rtmpServer == nil || charID <= 0 {
		return nil
	}
	return h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}
