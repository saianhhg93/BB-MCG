// Single canonical path for adding or spending guild contribution across character and guild_members.
package guild

import (
	"context"
	"fmt"
	"math"
	"sync"

	"mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"
)

func (s *Service) lockCharacterContrib(characterID int64) func() {
	muRaw, _ := s.contribLocks.LoadOrStore(characterID, &sync.Mutex{})
	mu := muRaw.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) AdjustMemberContribution(ctx context.Context, characterID int64, normalDelta, donateDelta int64, countInTotal bool) (*domainguild.Guild, *character.Character, error) {
	unlock := s.lockCharacterContrib(characterID)
	defer unlock()
	return s.adjustMemberContributionLocked(ctx, characterID, normalDelta, donateDelta, countInTotal)
}

func (s *Service) adjustMemberContributionLocked(ctx context.Context, characterID int64, normalDelta, donateDelta int64, countInTotal bool) (*domainguild.Guild, *character.Character, error) {
	if s.charSvc == nil {
		return nil, nil, fmt.Errorf("character service not configured")
	}
	char, err := s.charSvc.GetByID(ctx, characterID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get character: %w", err)
	}
	if char == nil {
		return nil, nil, fmt.Errorf("character not found")
	}
	newNormal := int64(char.GuildContrib) + normalDelta
	newDonate := int64(char.DonateContrib) + donateDelta
	if newNormal < 0 || newDonate < 0 {
		return nil, nil, ErrInsufficientFunds
	}
	if newNormal > math.MaxInt32 || newDonate > math.MaxInt32 {
		return nil, nil, fmt.Errorf("contribution overflow")
	}

	origNormal := char.GuildContrib
	origDonate := char.DonateContrib
	char.GuildContrib = int(newNormal)
	char.DonateContrib = int(newDonate)
	if err := s.charSvc.Update(ctx, char); err != nil {
		char.GuildContrib = origNormal
		char.DonateContrib = origDonate
		return nil, nil, fmt.Errorf("failed to update character contribution: %w", err)
	}

	g, err := s.repo.GetByMemberID(ctx, characterID)
	if err != nil {
		char.GuildContrib = origNormal
		char.DonateContrib = origDonate
		_ = s.charSvc.Update(ctx, char)
		return nil, nil, fmt.Errorf("failed to load member guild: %w", err)
	}
	if g == nil {
		return nil, char, nil
	}

	totalDelta := int64(0)
	if countInTotal {
		if normalDelta > 0 {
			totalDelta += normalDelta
		}
		if donateDelta > 0 {
			totalDelta += donateDelta
		}
	}
	if err := s.repo.AddMemberContribution(ctx, g.ID, characterID, normalDelta, donateDelta, totalDelta); err != nil {
		char.GuildContrib = origNormal
		char.DonateContrib = origDonate
		_ = s.charSvc.Update(ctx, char)
		return nil, nil, fmt.Errorf("failed to update guild member contribution: %w", err)
	}

	return g, char, nil
}

func (s *Service) SpendMemberContribution(ctx context.Context, characterID int64, amount int64) (int64, int64, *character.Character, error) {
	if amount < 0 {
		return 0, 0, nil, ErrInsufficientFunds
	}
	if s.charSvc == nil {
		return 0, 0, nil, fmt.Errorf("character service not configured")
	}
	unlock := s.lockCharacterContrib(characterID)
	defer unlock()
	char, err := s.charSvc.GetByID(ctx, characterID)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("failed to get character: %w", err)
	}
	if char == nil {
		return 0, 0, nil, fmt.Errorf("character not found")
	}
	if amount == 0 {
		return 0, 0, char, nil
	}
	if int64(char.GuildContrib)+int64(char.DonateContrib) < amount {
		return 0, 0, nil, ErrInsufficientFunds
	}
	normalSpent := amount
	donateSpent := int64(0)
	if int64(char.GuildContrib) < amount {
		normalSpent = int64(char.GuildContrib)
		donateSpent = amount - normalSpent
	}
	_, updated, err := s.adjustMemberContributionLocked(ctx, characterID, -normalSpent, -donateSpent, false)
	if err != nil {
		return 0, 0, nil, err
	}
	return normalSpent, donateSpent, updated, nil
}

func (s *Service) RefundMemberContribution(ctx context.Context, characterID int64, normalAmount, donateAmount int64) error {
	if normalAmount == 0 && donateAmount == 0 {
		return nil
	}
	_, _, err := s.AdjustMemberContribution(ctx, characterID, normalAmount, donateAmount, false)
	return err
}

func (s *Service) SyncMemberContributionDelta(ctx context.Context, characterID int64, normalDelta, donateDelta int64, countInTotal bool) error {
	if normalDelta == 0 && donateDelta == 0 {
		return nil
	}
	g, err := s.repo.GetByMemberID(ctx, characterID)
	if err != nil || g == nil {
		return err
	}
	totalDelta := int64(0)
	if countInTotal {
		if normalDelta > 0 {
			totalDelta += normalDelta
		}
		if donateDelta > 0 {
			totalDelta += donateDelta
		}
	}
	return s.repo.AddMemberContribution(ctx, g.ID, characterID, normalDelta, donateDelta, totalDelta)
}

func (s *Service) GrantGuildLoopReward(ctx context.Context, characterID int64, guildExp, guildFunds, personalContrib int64) (int64, []int64, *character.Character, error) {
	g, err := s.GetGuildByMember(ctx, characterID)
	if err != nil || g == nil {
		return 0, nil, nil, err
	}
	if guildExp != 0 || guildFunds != 0 {
		if _, _, err := s.repo.AddGuildResources(ctx, g.ID, guildExp, guildFunds); err != nil {
			return 0, nil, nil, fmt.Errorf("failed to grant guild loop resources: %w", err)
		}
	}
	var updatedChar *character.Character
	if personalContrib != 0 {
		_, updatedChar, err = s.AdjustMemberContribution(ctx, characterID, personalContrib, 0, true)
		if err != nil {
			return 0, nil, nil, err
		}
	} else if s.charSvc != nil {
		updatedChar, _ = s.charSvc.GetByID(ctx, characterID)
	}
	memberIDs := make([]int64, 0, len(g.Members))
	for _, m := range g.Members {
		if m != nil && m.CharacterID > 0 {
			memberIDs = append(memberIDs, m.CharacterID)
		}
	}
	return g.ID, memberIDs, updatedChar, nil
}
