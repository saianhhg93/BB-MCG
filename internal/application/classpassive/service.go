// FIX_63(A) bonus provider projecting learned and active Skill Gem class passive skills onto character stats.
// Groups candidates by code_name, keeps only the highest rank per family, and skips active overrides, artifacts, and guild passives.
package classpassive

import (
	"context"
	"strconv"
	"strings"

	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type SkillSource interface {
	GetAllSkills(ctx context.Context, charID int64) ([]*domainskill.CharacterSkill, error)
}

type GemSkillSource interface {
	ActiveGemSkillIDs(ctx context.Context, charID int64) ([]int, error)
}

type Service struct {
	skills   SkillSource
	gems     GemSkillSource
	gameData *gamedata.Manager
	logger   *zap.Logger
}

func NewService(skills SkillSource, gems GemSkillSource, gameData *gamedata.Manager, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		skills:   skills,
		gems:     gems,
		gameData: gameData,
		logger:   logger,
	}
}

func (s *Service) collectCandidateSkillIDs(ctx context.Context, charID int64) []int {
	if s == nil || s.gameData == nil {
		return nil
	}
	var candidateIDs []int
	if s.skills != nil {
		learned, err := s.skills.GetAllSkills(ctx, charID)
		if err != nil {
			s.logger.Warn("classpassive: failed to load character skills", zap.Int64("char_id", charID), zap.Error(err))
		} else {
			for _, sk := range learned {
				if sk != nil && sk.SkillID > 0 {
					candidateIDs = append(candidateIDs, sk.SkillID)
				}
			}
		}
	}
	if s.gems != nil {
		gemIDs, err := s.gems.ActiveGemSkillIDs(ctx, charID)
		if err != nil {
			s.logger.Warn("classpassive: failed to load active skill gems", zap.Int64("char_id", charID), zap.Error(err))
		} else {
			candidateIDs = append(candidateIDs, gemIDs...)
		}
	}
	return candidateIDs
}

func (s *Service) CombatEffects(ctx context.Context, charID int64) domainpassive.CombatEffects {
	var eff domainpassive.CombatEffects
	candidateIDs := s.collectCandidateSkillIDs(ctx, charID)
	if len(candidateIDs) == 0 {
		return eff
	}
	for _, tpl := range selectFamilyWinners(s.gameData, candidateIDs) {
		spec, ok := domainpassive.Lookup(int(tpl.ID))
		if !ok {
			continue
		}
		if spec.SkillID == 3423 {
			eff.ElementChainDamageMult = 1.5
		}
		if spec.BattlePetPairPct > eff.BattlePetPairPct {
			eff.BattlePetPairPct = spec.BattlePetPairPct
		}
		if spec.PetCatchRateBonus > eff.PetCatchRateBonus {
			eff.PetCatchRateBonus = spec.PetCatchRateBonus
		}
		if spec.PetExpPct > eff.PetExpPct {
			eff.PetExpPct = spec.PetExpPct
		}
		if spec.PetDebuffResist > eff.PetDebuffResist {
			eff.PetDebuffResist = spec.PetDebuffResist
		}
	}
	return eff
}

func (s *Service) AggregateCharacterStatBonuses(ctx context.Context, charID int64) domainchar.EquipmentStatBonuses {
	bonuses := domainchar.NewEquipmentStatBonuses()
	candidateIDs := s.collectCandidateSkillIDs(ctx, charID)
	if len(candidateIDs) == 0 {
		return bonuses
	}

	winners := selectFamilyWinners(s.gameData, candidateIDs)
	for _, tpl := range winners {
		spec, ok := domainpassive.Lookup(int(tpl.ID))
		if !ok {
			continue
		}
		switch spec.Kind {
		case domainpassive.KindStatBuffDB:
			if buff := s.gameData.GetBuff(int(tpl.BuffID)); buff != nil {
				applyPassiveBuff(&bonuses, buff, spec.IgnoreCounterProp)
			}
			if spec.CriticalDamage != 0 {
				bonuses.AddFloat(domainchar.PropCriticalDamage, spec.CriticalDamage)
			}
		case domainpassive.KindStatDesc:
			applyDescSpec(&bonuses, spec)
		case domainpassive.KindBattlePetPair, domainpassive.KindPetPassive, domainpassive.KindNoOp:
		}
	}
	return bonuses
}

func selectFamilyWinners(gd *gamedata.Manager, ids []int) []*models.SkillTemplate {
	winners := make(map[string]*models.SkillTemplate)
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		tpl := gd.GetSkill(id)
		if tpl == nil {
			continue
		}
		key := strings.TrimSpace(tpl.CodeName)
		if key == "" {
			key = "id:" + strconv.Itoa(id)
		}
		cur, exists := winners[key]
		if !exists || beatsFamilyWinner(tpl, cur) {
			winners[key] = tpl
		}
	}
	out := make([]*models.SkillTemplate, 0, len(winners))
	for _, tpl := range winners {
		out = append(out, tpl)
	}
	return out
}

func beatsFamilyWinner(candidate, current *models.SkillTemplate) bool {
	if int(candidate.Level) != int(current.Level) {
		return int(candidate.Level) > int(current.Level)
	}
	candActive := int(candidate.Kind) != 2
	curActive := int(current.Kind) != 2
	if candActive != curActive {
		return candActive
	}
	return candidate.ID > current.ID
}

func applyPassiveBuff(bonuses *domainchar.EquipmentStatBonuses, buff *models.BuffTemplate, ignoreCounter bool) {
	if bonuses == nil || buff == nil {
		return
	}
	copied := *buff
	props := [6]*float64{&copied.Prop1, &copied.Prop2, &copied.Prop3, &copied.Prop4, &copied.Prop5, &copied.Prop6}
	vals := [6]*float64{&copied.PropNum1, &copied.PropNum2, &copied.PropNum3, &copied.PropNum4, &copied.PropNum5, &copied.PropNum6}
	for i := 0; i < 6; i++ {
		propID := int(*props[i])
		val := *vals[i]
		if propID == 15 && val != 0 {
			bonuses.AddFloat(domainchar.PropReduceHurt1, val)
			*props[i], *vals[i] = 0, 0
		} else if propID == 16 && val != 0 {
			bonuses.AddFloat(domainchar.PropReduceHurt2, val)
			*props[i], *vals[i] = 0, 0
		} else if ignoreCounter && propID == 10 {
			*props[i], *vals[i] = 0, 0
		}
	}
	appstatfeature.ApplyBuffTemplateBonus(bonuses, &copied)
}

func applyDescSpec(bonuses *domainchar.EquipmentStatBonuses, spec domainpassive.Spec) {
	if spec.MaxHPFlat != 0 {
		bonuses.AddFlat(domainchar.PropMaxHP, spec.MaxHPFlat)
	}
	if spec.AttackPct != 0 {
		bonuses.AddPercent(domainchar.PropAttack, spec.AttackPct)
	}
	if spec.DefensePct != 0 {
		bonuses.AddPercent(domainchar.PropDefense, spec.DefensePct)
	}
	if spec.MagicDefPct != 0 {
		bonuses.AddPercent(domainchar.PropMagicDef, spec.MagicDefPct)
	}
	if spec.HitFlat != 0 {
		bonuses.AddFlat(domainchar.PropHit, spec.HitFlat)
	}
	if spec.DodgeFlat != 0 {
		bonuses.AddFlat(domainchar.PropDodge, spec.DodgeFlat)
	}
	if spec.ReduceHurt1 != 0 {
		bonuses.AddFloat(domainchar.PropReduceHurt1, float64(spec.ReduceHurt1))
	}
	if spec.ReduceHurt2 != 0 {
		bonuses.AddFloat(domainchar.PropReduceHurt2, float64(spec.ReduceHurt2))
	}
	if spec.DebuffResist != 0 {
		bonuses.AddFloat(domainchar.PropDebuffResist, spec.DebuffResist)
	}
}
