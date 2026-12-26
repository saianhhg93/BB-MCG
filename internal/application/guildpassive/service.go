// FIX_64(D) character stat bonus provider for learned guild passive skills (use_env=4, levels 1..6).
// Membership is intentionally not checked so bonuses persist after leaving a guild (Q1).
package guildpassive

import (
	"context"

	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainguildpassive "mcgame-server/internal/domain/guildpassive"
	domainpet "mcgame-server/internal/domain/pet"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type SkillSource interface {
	GetAllSkills(ctx context.Context, charID int64) ([]*domainskill.CharacterSkill, error)
}

type Service struct {
	skills   SkillSource
	gameData *gamedata.Manager
	logger   *zap.Logger
}

func NewService(skills SkillSource, gameData *gamedata.Manager, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		skills:   skills,
		gameData: gameData,
		logger:   logger,
	}
}

func (s *Service) selectFamilyWinners(ctx context.Context, charID int64) map[domainguildpassive.Family]domainguildpassive.Spec {
	if s == nil || s.skills == nil {
		return nil
	}
	learned, err := s.skills.GetAllSkills(ctx, charID)
	if err != nil {
		s.logger.Warn("guildpassive: failed to load character skills", zap.Int64("char_id", charID), zap.Error(err))
		return nil
	}
	winners := make(map[domainguildpassive.Family]domainguildpassive.Spec)
	for _, sk := range learned {
		if sk == nil || sk.SkillID <= 0 {
			continue
		}
		spec, ok := domainguildpassive.Lookup(sk.SkillID)
		if !ok {
			continue
		}
		cur, exists := winners[spec.Family]
		if !exists || spec.Level > cur.Level {
			winners[spec.Family] = spec
		}
	}
	return winners
}

func (s *Service) AggregateCharacterStatBonuses(ctx context.Context, charID int64) domainchar.EquipmentStatBonuses {
	bonuses := domainchar.NewEquipmentStatBonuses()
	if s == nil || s.gameData == nil {
		return bonuses
	}
	for _, spec := range s.selectFamilyWinners(ctx, charID) {
		if spec.Kind != domainguildpassive.KindCharStatBuffDB {
			continue
		}
		tpl := s.gameData.GetSkill(spec.SkillID)
		if tpl == nil {
			continue
		}
		if buff := s.gameData.GetBuff(int(tpl.BuffID)); buff != nil {
			appstatfeature.ApplyBuffTemplateBonus(&bonuses, buff)
		}
	}
	return bonuses
}

func (s *Service) AggregatePetGuildBonuses(ctx context.Context, charID int64) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s == nil {
		return bonuses
	}
	for _, spec := range s.selectFamilyWinners(ctx, charID) {
		if spec.Kind != domainguildpassive.KindPetSpeed || spec.PetSpeedFlat <= 0 {
			continue
		}
		bonuses.AddFlat(11, spec.PetSpeedFlat)
	}
	return bonuses
}

func (s *Service) PetCatchRateBonus(ctx context.Context, charID int64) int {
	if s == nil {
		return 0
	}
	total := 0
	for _, spec := range s.selectFamilyWinners(ctx, charID) {
		if spec.Kind != domainguildpassive.KindPetCatchRate {
			continue
		}
		pct := spec.PetCatchRatePct
		if s.gameData != nil {
			if tpl := s.gameData.GetSkill(spec.SkillID); tpl != nil {
				if buff := s.gameData.GetBuff(int(tpl.BuffID)); buff != nil && int(buff.Prop1) == 39 {
					pct = int(buff.PropNum1)
				}
			}
		}
		if pct > total {
			total = pct
		}
	}
	return total
}
