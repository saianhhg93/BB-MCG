// Battles between two teams that other features start, and the field of Bang Hội Chiến, where only the war decides who may be attacked. In Đấu
// Trường Đoạt Bảo nobody picks an opponent: the hunt matches them. In Chiến Trường Achilles an attack costs a Gai Achilles, in
// Chiến Trường Tu La it is open to the other camp.
package pk

import (
	"context"
	"strconv"

	"mcgame-server/internal/domain/achilles"
	"mcgame-server/internal/domain/asura"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

type FieldWar interface {
	Attack(ctx *rtmp.RPCContext, charID, targetID int64) bool
}

func (h *Handler) SetFieldWar(war FieldWar) { h.fieldWar = war }

type Achilles interface {
	FieldWar
	HeroBoard(ctx context.Context) map[string]interface{}
}

func (h *Handler) SetAchilles(arena Achilles) { h.achilles = arena }

func (h *Handler) SetAsura(war FieldWar) { h.asura = war }

func (h *Handler) strike(ctx *rtmp.RPCContext, charID, targetID int64) interface{} {
	if h.achilles != nil && h.achilles.Attack(ctx, charID, targetID) {
		return map[string]interface{}{"success": true}
	}
	return map[string]interface{}{"success": false, "blocked": "achilles"}
}

func (h *Handler) Assassinate(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 || ctx.Connection == nil {
		return nil, pkgerrors.ErrInvalidArgs
	}
	targetID, err := toInt64(args[0])
	if err != nil {
		return nil, pkgerrors.ErrInvalidArgs
	}
	return h.strike(ctx, charID, targetID), nil
}

func (h *Handler) GetCrossBattleRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.achilles == nil {
		return map[string]interface{}{}, nil
	}
	return h.achilles.HeroBoard(ctx.Context), nil
}

func (h *Handler) attackOnField(ctx *rtmp.RPCContext, charID, targetID int64) (interface{}, bool) {
	if ctx.Connection == nil {
		return nil, false
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if treasurehunt.Sealed(mapID) {
		_ = ctx.Connection.SendCallback("onMidNote", "Trong Đấu Trường Đoạt Bảo hệ thống tự ghép cặp đối thủ từ 19:30.")
		return map[string]interface{}{"success": false, "blocked": "treasure_hunt"}, true
	}
	if mirage.Sealed(mapID) {
		_ = ctx.Connection.SendCallback("onMidNote", "Không thể tấn công người chơi khác trong Ảo Cảnh Tầm Bảo.")
		return map[string]interface{}{"success": false, "blocked": "mirage"}, true
	}
	if achilles.Sealed(mapID) {
		return h.strike(ctx, charID, targetID), true
	}
	if asura.Sealed(mapID) {
		if h.asura != nil && h.asura.Attack(ctx, charID, targetID) {
			return map[string]interface{}{"success": true}, true
		}
		return map[string]interface{}{"success": false, "blocked": "asura"}, true
	}
	if !guildwar.Sealed(mapID) {
		return nil, false
	}
	if h.fieldWar != nil && h.fieldWar.Attack(ctx, charID, targetID) {
		return map[string]interface{}{"success": true}, true
	}
	return map[string]interface{}{"success": false, "blocked": "guild_war"}, true
}

func (h *Handler) StartTeamBattle(ctx context.Context, teamA, teamB []int64, mapID, channelID int) (*combatdomain.Battle, error) {
	if h.combatService == nil || h.rtmpServer == nil {
		return nil, pkgerrors.ErrSystemError
	}
	battle, err := h.combatService.StartTeamPVPBattle(ctx, teamA, teamB, mapID, channelID)
	if err != nil {
		return nil, err
	}
	h.dispatchTeamBattle(battle, teamA, teamB)
	return battle, nil
}

func (h *Handler) dispatchTeamBattle(battle *combatdomain.Battle, teamA, teamB []int64) {
	cList := battle.ToDTO()["cList"]
	for side, team := range [][]int64{teamA, teamB} {
		for _, cid := range team {
			h.dispatchPVPBattleStart(h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(cid, 10)), battle, cList, cid, side == 1)
		}
	}
}
