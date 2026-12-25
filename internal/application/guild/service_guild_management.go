// Open-sourced by BaoLT

package guild

import (
	"context"
	"fmt"

	domainguild "mcgame-server/internal/domain/guild"
)

func (s *Service) UpdateGuildName(ctx context.Context, guildID, updaterID int64, name string) (*domainguild.Guild, error) {
	existing, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to check guild name: %w", err)
	}
	if existing != nil && existing.ID != guildID {
		return nil, ErrGuildNameTaken
	}

	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return nil, ErrGuildNotFound
	}
	if g.LeaderID != updaterID {
		return nil, ErrNotGuildLeader
	}

	g.Name = name
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, fmt.Errorf("failed to update guild name: %w", err)
	}

	return s.GetGuildForClient(ctx, guildID)
}

func (s *Service) UpdateGuildRankSettings(ctx context.Context, guildID, updaterID int64, settings []map[string]interface{}) error {
	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return ErrGuildNotFound
	}
	if g.LeaderID != updaterID {
		return ErrNotGuildLeader
	}

	if err := s.repo.SaveRankSettings(ctx, guildID, updaterID, settings); err != nil {
		return fmt.Errorf("failed to save guild rank settings: %w", err)
	}

	return nil
}

func (s *Service) TransferLeadership(ctx context.Context, guildID, oldLeaderID, newLeaderID int64) (*domainguild.Guild, error) {
	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return nil, ErrGuildNotFound
	}
	if g.LeaderID != oldLeaderID {
		return nil, ErrNotGuildLeader
	}

	members, err := s.repo.GetMembers(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild members: %w", err)
	}
	found := false
	for _, member := range members {
		if member != nil && member.CharacterID == newLeaderID {
			found = true
			break
		}
	}
	if !found {
		return nil, ErrNotInGuild
	}

	if err := s.repo.UpdateLeader(ctx, guildID, oldLeaderID, newLeaderID); err != nil {
		return nil, fmt.Errorf("failed to transfer guild leadership: %w", err)
	}

	return s.GetGuildForClient(ctx, guildID)
}

func (s *Service) UpgradeGuildLevel(ctx context.Context, guildID, actorID int64) (*domainguild.Guild, error) {
	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return nil, ErrGuildNotFound
	}
	if g.LeaderID != actorID {
		return nil, ErrNotGuildLeader
	}
	if g.Level >= 6 {
		return nil, fmt.Errorf("guild level max reached")
	}
	cost := int64(g.Level) * 100000
	if g.Funds < cost {
		return nil, ErrInsufficientFunds
	}

	g.Funds -= cost
	g.Level++
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, fmt.Errorf("failed to level up guild: %w", err)
	}

	return s.GetGuildForClient(ctx, guildID)
}

func (s *Service) IncreaseMemberCapacity(ctx context.Context, guildID, actorID int64) (*domainguild.Guild, error) {
	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return nil, ErrGuildNotFound
	}
	if g.LeaderID != actorID {
		return nil, ErrNotGuildLeader
	}
	if g.MaxPopulation >= 150 {
		return nil, fmt.Errorf("guild max population reached")
	}
	const cost = int64(50000)
	if g.Funds < cost {
		return nil, ErrInsufficientFunds
	}

	g.Funds -= cost
	g.MaxPopulation += 10
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, fmt.Errorf("failed to increase guild member capacity: %w", err)
	}

	return s.GetGuildForClient(ctx, guildID)
}

func (s *Service) IncreaseBankPageCount(ctx context.Context, guildID, actorID int64) (int, error) {
	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return 0, fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return 0, ErrGuildNotFound
	}
	if g.LeaderID != actorID {
		return 0, ErrNotGuildLeader
	}

	pageCount, err := s.repo.LoadBankPageCount(ctx, guildID)
	if err != nil {
		return 0, fmt.Errorf("failed to load guild bank page count: %w", err)
	}
	if pageCount < 1 {
		pageCount = 1
	}
	if pageCount >= 4 {
		return pageCount, nil
	}
	const cost = int64(50000)
	if g.Funds < cost {
		return 0, ErrInsufficientFunds
	}
	g.Funds -= cost
	if err := s.repo.Update(ctx, g); err != nil {
		return 0, fmt.Errorf("failed to deduct guild funds: %w", err)
	}

	pageCount++
	if err := s.repo.SaveBankPageCount(ctx, guildID, actorID, pageCount); err != nil {
		return 0, fmt.Errorf("failed to save guild bank page count: %w", err)
	}

	return pageCount, nil
}

func (s *Service) SaveGuildBuilding(ctx context.Context, guildID, actorID int64, extendID, targetTID int, moneyCost, expCost int64) (*domainguild.Guild, error) {
	if moneyCost < 0 || expCost < 0 {
		return nil, ErrInsufficientFunds
	}
	g, err := s.repo.GetByID(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild: %w", err)
	}
	if g == nil {
		return nil, ErrGuildNotFound
	}
	memberGuild, member, err := s.GetGuildByMemberForClient(ctx, actorID)
	if err != nil {
		return nil, err
	}
	if memberGuild == nil || member == nil || memberGuild.ID != guildID {
		return nil, ErrNotInGuild
	}
	if member.Rank > 2 {
		return nil, ErrInsufficientPermission
	}
	if g.Funds < moneyCost || g.Experience < expCost {
		return nil, ErrInsufficientFunds
	}
	if moneyCost > 0 || expCost > 0 {
		g.Funds -= moneyCost
		g.Experience -= expCost
		if err := s.repo.Update(ctx, g); err != nil {
			return nil, fmt.Errorf("failed to deduct guild construction resources: %w", err)
		}
	}
	buildings, err := s.repo.GetGuildBuildings(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to load guild buildings: %w", err)
	}
	if buildings == nil {
		buildings = make(map[int]int)
	}
	buildings[extendID] = targetTID
	if err := s.repo.SetGuildBuildings(ctx, guildID, buildings); err != nil {
		return nil, fmt.Errorf("failed to save guild buildings: %w", err)
	}
	return s.GetGuildForClient(ctx, guildID)
}

func (s *Service) CompleteGuildBuilding(ctx context.Context, actorID int64, req domainguild.CompleteBuildingRequest) (*domainguild.Guild, []domainguild.BuildingSlotChange, error) {
	if req.MoneyCost < 0 || req.ExpCost < 0 || req.GenMCost < 0 || req.RareMCost < 0 || req.SPMCost < 0 {
		return nil, nil, ErrInvalidBuildingState
	}
	memberGuild, member, err := s.GetGuildByMemberForClient(ctx, actorID)
	if err != nil {
		return nil, nil, err
	}
	if memberGuild == nil || member == nil || memberGuild.ID != req.GuildID {
		return nil, nil, ErrNotInGuild
	}
	if member.Rank > domainguild.RankViceLeader {
		return nil, nil, ErrInsufficientPermission
	}
	res, err := s.repo.CompleteGuildBuilding(ctx, req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to complete guild building: %w", err)
	}
	if res == nil || !res.OK {
		reason := ""
		if res != nil {
			reason = res.Reason
		}
		switch reason {
		case "guild_not_found":
			return nil, nil, ErrGuildNotFound
		case "insufficient_funds":
			return nil, nil, ErrInsufficientFunds
		case "insufficient_materials":
			return nil, nil, ErrInsufficientMaterials
		default:
			return nil, nil, ErrInvalidBuildingState
		}
	}
	updated, err := s.GetGuildForClient(ctx, req.GuildID)
	if err != nil {
		return nil, nil, err
	}
	return updated, res.SlotChanges, nil
}
