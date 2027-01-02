// Training skills ("Luyện ..." passives, use_env 3) are learned straight from the skill panel, without a book: the first
// level is paid with silver and experience here, every next level goes through UpgradeSkill.
package skill

import (
	"context"

	domainskill "mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"
)

const TrainingSkillUseEnv = 3

func (s *Service) LearnTrainingSkill(ctx context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	template, char, err := s.validateNormalSkillRequest(ctx, charID, skillID, false)
	if err != nil {
		return nil, err
	}
	if int(template.UseEnv) != TrainingSkillUseEnv || skillTemplateLevel(template) != 1 {
		return nil, pkgerrors.ErrInvalidInput
	}
	learned, err := s.skillRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, err
	}
	if current, _ := s.findSkillFamilyEntry(learned, template); current != nil {
		return current, nil
	}
	charged, detail, err := s.chargeNormalSkillCost(ctx, char, template)
	if err != nil {
		return nil, err
	}
	sk, err := s.createNormalSkill(ctx, charID, skillID, template, char, true)
	if err != nil && charged {
		s.refundNormalSkillCost(ctx, char, detail)
	}
	return sk, err
}
