// Skill family uniqueness rules for character-learnable skills (one row per code_name family).
package skill

import (
	"context"
	"strings"

	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const magicWeaponSkillUseEnv = 5

var ErrSkillFamilyAlreadyLearned = pkgerrors.Wrap(pkgerrors.ErrAlreadyExists, "skill family already learned")

func isCharacterFamilySkill(tpl *models.SkillTemplate) bool {
	if tpl == nil || strings.TrimSpace(tpl.CodeName) == "" {
		return false
	}
	if int(tpl.UseEnv) == magicWeaponSkillUseEnv {
		return false
	}
	return strings.TrimSpace(tpl.ReqClass) != "|100|"
}

func (s *Service) checkExistingSkillFamily(ctx context.Context, charID int64, template *models.SkillTemplate, idempotent bool) (*domainskill.CharacterSkill, error) {
	if !isCharacterFamilySkill(template) {
		return nil, nil
	}
	learned, err := s.skillRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, err
	}
	existing, _ := s.findSkillFamilyEntry(learned, template)
	if existing == nil {
		return nil, nil
	}
	if idempotent {
		return existing, nil
	}
	return nil, ErrSkillFamilyAlreadyLearned
}
