// FIX_64(C) player learn/upgrade for guild skills (use_env=4, levels 1..6) with per-character lock,
// int64 EXP handling, dual-store contribution spend, and full rollback on repository write failure.
package skill

import (
	"context"
	"errors"
	"strings"
	"sync"

	domainchar "mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"
	domainguildpassive "mcgame-server/internal/domain/guildpassive"
	domainskill "mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

var (
	ErrGuildSkillLocked              = errors.New("Kỹ năng này chưa mở")
	ErrGuildSkillNotInGuild          = errors.New("Bạn cần gia nhập bang hội để học kỹ năng này.")
	ErrGuildSkillNotDeveloped        = errors.New("Bang hội chưa mở kỹ năng này.")
	ErrGuildSkillGuildLevelTooLow    = errors.New("Cấp bang hội chưa đủ để học kỹ năng này.")
	ErrGuildSkillInvalidOrder        = errors.New("Cần học đúng cấp kỹ năng bang hội kế tiếp.")
	ErrGuildSkillAlreadyLearned      = errors.New("Bạn đã học kỹ năng bang hội này rồi.")
	ErrGuildSkillInsufficientContrib = errors.New("Điểm cống hiến không đủ.")
	ErrGuildSkillInsufficientExp     = errors.New("Kinh nghiệm không đủ.")
	ErrGuildSkillInvalid             = errors.New("Kỹ năng bang hội không hợp lệ.")
)

type GuildSkillContext struct {
	GuildID      int64
	GuildLevel   int
	DevelopedIDs map[int]int
}

type GuildSkillProvider interface {
	GetCharacterGuildSkillContext(ctx context.Context, charID int64) (*GuildSkillContext, error)
	SpendMemberContribution(ctx context.Context, charID int64, amount int64) (int64, int64, *domainchar.Character, error)
	RefundMemberContribution(ctx context.Context, charID int64, normalAmount, donateAmount int64) error
}

func (s *Service) lockGuildSkillChar(charID int64) func() {
	muRaw, _ := s.guildSkillLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := muRaw.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) AddGuildSkill(ctx context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	return s.learnOrUpgradeGuildSkill(ctx, charID, skillID, false)
}

func (s *Service) ImproveGuildSkill(ctx context.Context, charID int64, nextSkillID int) (*domainskill.CharacterSkill, error) {
	return s.learnOrUpgradeGuildSkill(ctx, charID, nextSkillID, true)
}

func (s *Service) learnOrUpgradeGuildSkill(ctx context.Context, charID int64, skillID int, upgrade bool) (*domainskill.CharacterSkill, error) {
	unlock := s.lockGuildSkillChar(charID)
	defer unlock()

	if s.guildSkillProvider == nil || s.gameData == nil || s.charRepo == nil || s.skillRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	tpl := s.skillTemplate(skillID)
	if tpl == nil {
		return nil, ErrGuildSkillInvalid
	}
	valid, locked := domainguild.IsGuildSkillAllowed(int(tpl.UseEnv), int(tpl.Level), tpl.CodeName)
	if locked {
		return nil, ErrGuildSkillLocked
	}
	if !valid {
		return nil, ErrGuildSkillInvalid
	}
	reqLevel := skillTemplateLevel(tpl)
	if !upgrade && reqLevel != 1 {
		return nil, ErrGuildSkillInvalidOrder
	}
	if upgrade && reqLevel < 2 {
		return nil, ErrGuildSkillInvalidOrder
	}

	gCtx, err := s.guildSkillProvider.GetCharacterGuildSkillContext(ctx, charID)
	if err != nil {
		return nil, err
	}
	if gCtx == nil || gCtx.GuildID <= 0 {
		return nil, ErrGuildSkillNotInGuild
	}
	if gCtx.GuildLevel < reqLevel {
		return nil, ErrGuildSkillGuildLevelTooLow
	}
	if s.guildDevelopedMaxLevel(gCtx.DevelopedIDs, tpl.CodeName) < reqLevel {
		return nil, ErrGuildSkillNotDeveloped
	}

	char, err := s.requireCharacter(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.Level < int(tpl.ReqLevel) {
		return nil, pkgerrors.ErrInsufficientLevel
	}

	learned, err := s.skillRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, err
	}
	current, currentTpl := s.findSkillFamilyEntry(learned, tpl)
	if !upgrade {
		if current != nil {
			return nil, ErrGuildSkillAlreadyLearned
		}
	} else {
		if current == nil || skillTemplateLevel(currentTpl)+1 != reqLevel {
			return nil, ErrGuildSkillInvalidOrder
		}
	}

	contribCost := int64(tpl.CostGuildContrib)
	expCost := int64(tpl.ExpSkill)
	moneyCost := int64(tpl.Price)
	if contribCost < 0 || expCost < 0 || moneyCost < 0 {
		return nil, ErrGuildSkillInvalid
	}
	if int64(char.GuildContrib)+int64(char.DonateContrib) < contribCost {
		return nil, ErrGuildSkillInsufficientContrib
	}
	if char.Experience < expCost {
		return nil, ErrGuildSkillInsufficientExp
	}
	if char.MoneyBind+char.Money < moneyCost {
		return nil, pkgerrors.ErrInsufficientFunds
	}

	normalSpent := int64(0)
	donateSpent := int64(0)

	if contribCost > 0 {
		normalSpent, donateSpent, _, err = s.guildSkillProvider.SpendMemberContribution(ctx, charID, contribCost)
		if err != nil {
			return nil, ErrGuildSkillInsufficientContrib
		}
		if refreshed, rErr := s.requireCharacter(ctx, charID); rErr == nil && refreshed != nil {
			char = refreshed
		}
	}

	refundContrib := func() {
		if normalSpent > 0 || donateSpent > 0 {
			_ = s.guildSkillProvider.RefundMemberContribution(ctx, charID, normalSpent, donateSpent)
		}
	}

	if char.Experience < expCost {
		refundContrib()
		return nil, ErrGuildSkillInsufficientExp
	}
	if char.MoneyBind+char.Money < moneyCost {
		refundContrib()
		return nil, pkgerrors.ErrInsufficientFunds
	}

	moneyBindSpent := int64(0)
	moneySpent := int64(0)
	refund := func() {
		refundContrib()
		if refreshed, rErr := s.charRepo.FindByID(ctx, charID); rErr == nil && refreshed != nil {
			refreshed.Experience += expCost
			refreshed.MoneyBind += moneyBindSpent
			refreshed.Money += moneySpent
			_ = s.charRepo.Update(ctx, refreshed)
		}
	}

	if expCost > 0 || moneyCost > 0 {
		char.Experience -= expCost
		if char.MoneyBind >= moneyCost {
			moneyBindSpent = moneyCost
			char.MoneyBind -= moneyCost
		} else {
			moneyBindSpent = char.MoneyBind
			moneySpent = moneyCost - char.MoneyBind
			char.MoneyBind = 0
			char.Money -= moneySpent
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			refundContrib()
			return nil, err
		}
	}

	var saved *domainskill.CharacterSkill
	if !upgrade {
		sk := domainskill.NewCharacterSkill(charID, skillID)
		sk.Level = reqLevel
		if err := s.skillRepo.Create(ctx, sk); err != nil {
			refund()
			return nil, err
		}
		saved = sk
	} else {
		current.SkillID = skillID
		current.Level = reqLevel
		if err := s.skillRepo.Update(ctx, current); err != nil {
			refund()
			return nil, err
		}
		saved = current
	}

	if spec, ok := domainguildpassive.Lookup(skillID); ok && spec.Kind == domainguildpassive.KindMaxVigor {
		bonus := spec.MaxVigorBonus
		if buff := s.gameData.GetBuff(int(tpl.BuffID)); buff != nil && int(buff.Prop1) == 40 && int(buff.PropNum1) > 0 {
			bonus = int(buff.PropNum1)
		}
		targetMaxVigor := domainguildpassive.BaseMaxVigor + bonus
		if w, ok := s.charRepo.(domainchar.MaxVigorWriter); ok {
			if vErr := w.SetMaxVigor(ctx, charID, targetMaxVigor); vErr != nil && s.logger != nil {
				s.logger.Warn("Failed to persist guild skill max vigor",
					zap.Int64("character_id", charID),
					zap.Int("skill_id", skillID),
					zap.Int("max_vigor", targetMaxVigor),
					zap.Error(vErr))
			}
		} else if refreshed, rErr := s.charRepo.FindByID(ctx, charID); rErr == nil && refreshed != nil {
			refreshed.MaxVigor = targetMaxVigor
			_ = s.charRepo.Update(ctx, refreshed)
		}
	}

	if s.logger != nil {
		s.logger.Info("Guild skill updated",
			zap.Int64("character_id", charID),
			zap.Int("skill_id", skillID),
			zap.Int("level", reqLevel),
			zap.Bool("upgrade", upgrade))
	}
	return saved, nil
}

func (s *Service) guildDevelopedMaxLevel(developed map[int]int, codeName string) int {
	target := strings.TrimSpace(codeName)
	maxLv := 0
	for id, lv := range developed {
		if lv <= 0 {
			continue
		}
		tpl := s.skillTemplate(id)
		if tpl == nil || strings.TrimSpace(tpl.CodeName) != target {
			continue
		}
		effLv := skillTemplateLevel(tpl)
		if lv > effLv {
			effLv = lv
		}
		if effLv > maxLv {
			maxLv = effLv
		}
	}
	return maxLv
}
