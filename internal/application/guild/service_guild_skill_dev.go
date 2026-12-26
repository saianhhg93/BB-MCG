// FIX_64(B) guild skill development validation and atomic execution via player.develop_guild_skill.
package guild

import (
	"context"
	"fmt"
	"strings"

	domainguild "mcgame-server/internal/domain/guild"
)

func (s *Service) DevelopSkill(ctx context.Context, guildID, actorID int64, skillID int) error {
	if s.gameData == nil {
		return fmt.Errorf("game data manager not configured")
	}
	memberGuild, member, err := s.GetGuildByMemberForClient(ctx, actorID)
	if err != nil {
		return err
	}
	if memberGuild == nil || member == nil || memberGuild.ID != guildID {
		return ErrNotInGuild
	}
	if member.Rank > domainguild.RankViceLeader {
		return ErrInsufficientPermission
	}

	tpl := s.gameData.GetSkill(skillID)
	if tpl == nil {
		return ErrInvalidGuildSkill
	}
	valid, locked := domainguild.IsGuildSkillAllowed(int(tpl.UseEnv), int(tpl.Level), tpl.CodeName)
	if locked {
		return ErrGuildSkillLocked
	}
	if !valid {
		return ErrInvalidGuildSkill
	}

	if !s.guildHasAcademy(memberGuild) {
		return ErrGuildAcademyRequired
	}
	skillLevel := int(tpl.Level)
	if memberGuild.Level < skillLevel {
		return ErrGuildLevelTooLow
	}

	familyIDs := s.guildSkillFamilyIDs(tpl.CodeName)
	curMax := 0
	for _, id := range familyIDs {
		if lv := memberGuild.SkillLevels[id]; lv > curMax {
			curMax = lv
		}
	}
	if curMax >= skillLevel {
		return ErrGuildSkillAlreadyDeveloped
	}
	if skillLevel != curMax+1 {
		return ErrGuildSkillOrderInvalid
	}

	moneyCost := int64(tpl.GuildDevMoney)
	expCost := int64(tpl.GuildDevExp)
	if moneyCost < 0 || expCost < 0 {
		return ErrInvalidGuildSkill
	}
	if memberGuild.Funds < moneyCost || memberGuild.Experience < expCost {
		return ErrInsufficientFunds
	}

	res, err := s.repo.DevelopGuildSkill(ctx, domainguild.DevelopSkillRequest{
		GuildID:        guildID,
		SkillID:        skillID,
		SkillLevel:     skillLevel,
		FamilySkillIDs: familyIDs,
		MoneyCost:      moneyCost,
		ExpCost:        expCost,
	})
	if err != nil {
		return fmt.Errorf("failed to develop guild skill: %w", err)
	}
	if res == nil || !res.OK {
		reason := ""
		if res != nil {
			reason = res.Reason
		}
		switch reason {
		case "guild_not_found":
			return ErrGuildNotFound
		case "guild_level_too_low":
			return ErrGuildLevelTooLow
		case "already_developed":
			return ErrGuildSkillAlreadyDeveloped
		case "invalid_skill_level_order":
			return ErrGuildSkillOrderInvalid
		case "insufficient_funds":
			return ErrInsufficientFunds
		default:
			return ErrInvalidGuildSkill
		}
	}
	return nil
}

func (s *Service) guildHasAcademy(g *domainguild.Guild) bool {
	if g == nil || s.gameData == nil {
		return false
	}
	for _, tid := range g.Buildings {
		if tid <= 0 {
			continue
		}
		if b := s.gameData.GetBuilding(tid); b != nil && b.CodeName == domainguild.GuildAcademyCodeName {
			return true
		}
	}
	return false
}

func (s *Service) guildSkillFamilyIDs(codeName string) []int {
	target := strings.TrimSpace(codeName)
	var ids []int
	for _, id := range s.gameData.GetSkillIDsByUseEnv(domainguild.GuildSkillUseEnv) {
		tpl := s.gameData.GetSkill(id)
		if tpl == nil {
			continue
		}
		if strings.TrimSpace(tpl.CodeName) == target && int(tpl.Level) >= 1 && int(tpl.Level) <= domainguild.GuildSkillMaxLevel {
			ids = append(ids, id)
		}
	}
	return ids
}
