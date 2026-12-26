// FIX_64(C) RPC handlers for addGuildSkill and improveGuildSkill.
package combat

import (
	"errors"
	"strconv"

	appskill "mcgame-server/internal/application/skill"
	domainguildpassive "mcgame-server/internal/domain/guildpassive"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) AddGuildSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleGuildSkillRPC(ctx, args, false)
}

func (h *Handler) ImproveGuildSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleGuildSkillRPC(ctx, args, true)
}

func (h *Handler) handleGuildSkillRPC(ctx *rtmp.RPCContext, args []interface{}, upgrade bool) (interface{}, error) {
	if len(args) > 0 && args[0] == nil {
		args = args[1:]
	}
	if len(args) < 1 {
		return false, pkgerrors.ErrInvalidArgs
	}
	skillID, ok := parseFlexibleSkillInt(args[0])
	if !ok || skillID <= 0 {
		return false, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return false, pkgerrors.ErrUnauthorized
	}
	if h.skillService == nil {
		return false, nil
	}

	if upgrade {
		_, err = h.skillService.ImproveGuildSkill(ctx.Context, characterID, skillID)
	} else {
		_, err = h.skillService.AddGuildSkill(ctx.Context, characterID, skillID)
	}
	if err != nil {
		if msg := guildSkillErrorMessage(err); msg != "" {
			_ = ctx.Connection.SendCallback("a", msg)
		}
		h.logger.Warn("Guild skill RPC rejected",
			zap.Int64("character_id", characterID),
			zap.Int("skill_id", skillID),
			zap.Bool("upgrade", upgrade),
			zap.Error(err))
		return false, nil
	}

	h.sendSkillStateUpdate(ctx, characterID)
	h.pushSkillCharacterRefresh(ctx, characterID)
	if spec, ok := domainguildpassive.Lookup(skillID); ok && spec.Kind == domainguildpassive.KindPetSpeed {
		h.pushGuildPetSpeedRefresh(ctx, characterID)
	}
	return true, nil
}

func (h *Handler) pushGuildPetSpeedRefresh(ctx *rtmp.RPCContext, characterID int64) {
	if h == nil || h.petService == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	pets, err := h.petService.GetPetList(ctx.Context, characterID)
	if err != nil {
		return
	}
	for _, p := range pets {
		if p == nil {
			continue
		}
		dto := p.ToDTO()
		if data, ok := dto["data"].(map[string]interface{}); ok {
			dto = data
		}
		if prop, ok := dto["property"]; ok {
			_ = ctx.Connection.SendCallback("onRefreshPetProp", map[string]interface{}{
				"id": p.ID,
				"s":  prop,
			})
		}
	}
}

func guildSkillErrorMessage(err error) string {
	switch {
	case errors.Is(err, appskill.ErrGuildSkillLocked),
		errors.Is(err, appskill.ErrGuildSkillNotInGuild),
		errors.Is(err, appskill.ErrGuildSkillNotDeveloped),
		errors.Is(err, appskill.ErrGuildSkillGuildLevelTooLow),
		errors.Is(err, appskill.ErrGuildSkillInvalidOrder),
		errors.Is(err, appskill.ErrGuildSkillAlreadyLearned),
		errors.Is(err, appskill.ErrGuildSkillInsufficientContrib),
		errors.Is(err, appskill.ErrGuildSkillInsufficientExp),
		errors.Is(err, appskill.ErrGuildSkillInvalid):
		return err.Error()
	case pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel):
		return "Cấp nhân vật chưa đủ."
	case pkgerrors.Is(err, pkgerrors.ErrInsufficientFunds):
		return "Bạc không đủ."
	default:
		return "Không thể học kỹ năng bang hội."
	}
}
