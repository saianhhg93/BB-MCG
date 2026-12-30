// First learning of the two skill kinds that need no book. addTrainingSkill(skillId) buys level 1 of a training skill.
// addMagicWeaponSkill(skillId, position) puts a skill of the worn divine artifact on the skill bar; the artifact itself
// grants the skill, so nothing is paid. Neither client waits for an answer.
package combat

import (
	"context"
	"strconv"

	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type ArtifactSkillSyncer interface {
	Sync(ctx context.Context, charID int64) error
}

func (h *Handler) SetArtifactSkills(syncer ArtifactSkillSyncer) {
	h.artifactSkills = syncer
}

func (h *Handler) AddTrainingSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, skillID, err := firstLearnArgs(ctx, args)
	if err != nil || h.skillService == nil {
		return nil, err
	}
	if _, err := h.skillService.LearnTrainingSkill(ctx.Context, characterID, skillID); err != nil {
		h.refuseFirstLearn(ctx, characterID, skillID, err)
		return nil, nil
	}
	h.sendSkillStateUpdate(ctx, characterID)
	h.pushSkillCharacterRefresh(ctx, characterID)
	return nil, nil
}

func (h *Handler) AddMagicWeaponSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, skillID, err := firstLearnArgs(ctx, args)
	if err != nil || h.skillService == nil {
		return nil, err
	}
	position, positioned, err := parseSkillLearnPosition(args)
	if err != nil {
		return nil, err
	}
	if err := h.placeArtifactSkill(ctx.Context, characterID, skillID, position, positioned); err != nil {
		h.refuseFirstLearn(ctx, characterID, skillID, err)
		return nil, nil
	}
	h.sendSkillStateUpdate(ctx, characterID)
	return nil, nil
}

func (h *Handler) placeArtifactSkill(ctx context.Context, characterID int64, skillID int, position *int, positioned bool) error {
	if h.gameData == nil {
		return pkgerrors.ErrNotFound
	}
	if tpl := h.gameData.GetSkill(skillID); tpl == nil || int(tpl.UseEnv) != domainmw.SkillUseEnv {
		return pkgerrors.ErrInvalidInput
	}
	if h.artifactSkills != nil {
		if err := h.artifactSkills.Sync(ctx, characterID); err != nil {
			return err
		}
	}
	if _, err := h.skillService.GetSkill(ctx, characterID, skillID); err != nil || !positioned {
		return err
	}
	return h.skillService.ApplySkillPosition(ctx, characterID, skillID, position)
}

func firstLearnArgs(ctx *rtmp.RPCContext, args []interface{}) (int64, int, error) {
	if len(args) == 0 {
		return 0, 0, pkgerrors.ErrInvalidArgs
	}
	skillID, ok := parseFlexibleSkillInt(args[0])
	if !ok || skillID <= 0 {
		return 0, 0, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, 0, pkgerrors.ErrUnauthorized
	}
	return characterID, skillID, nil
}

func (h *Handler) refuseFirstLearn(ctx *rtmp.RPCContext, characterID int64, skillID int, err error) {
	h.logger.Warn("Skill not learned", zap.Int64("character_id", characterID), zap.Int("skill_id", skillID), zap.Error(err))
	msg := "Không thể học kỹ năng này."
	switch {
	case pkgerrors.Is(err, pkgerrors.ErrInsufficientFunds):
		msg = "Không đủ bạc hoặc kinh nghiệm để học kỹ năng này."
	case pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel):
		msg = "Chưa đủ cấp để học kỹ năng này."
	case pkgerrors.Is(err, pkgerrors.ErrInsufficientClassRank), pkgerrors.Is(err, pkgerrors.ErrSkillRequiresRebirth):
		msg = "Chưa đủ cấp chuyển chức để học kỹ năng này."
	case pkgerrors.Is(err, pkgerrors.ErrNotFound):
		msg = "Thần khí đang mang không có kỹ năng này."
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onRedMsg", msg)
	}
}
