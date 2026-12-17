// PVP Room ranking queries, F02 currency rewards (threePvpPnt, cbM), and arena exit relocation.
package pk

import (
	"context"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
)

func (s *RoomService) GrantThreePVPCompletion(ctx context.Context, charID int64) (*domainchar.Character, int) {
	if s.charRepo == nil || charID <= 0 {
		return nil, 0
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0
	}
	_ = char.AddCurrency(domainchar.CurrencyThreePvpPoint, ThreePVPAwardTokens)
	_ = s.charRepo.Update(ctx, char)
	totalPts := ThreePVPWinPoints
	if s.repo != nil {
		if pts, uErr := s.repo.UpsertPVPRanking(ctx, domainpk.PVPRankingEntry{
			SeasonKey:   s.SeasonKey(),
			Mode:        "pvp3v3",
			CharacterID: charID,
			CharName:    char.Name,
			CharLevel:   char.Level,
			Points:      ThreePVPWinPoints,
			Wins:        1,
		}); uErr == nil {
			totalPts = pts
		}
	}
	return char, totalPts
}

func (s *RoomService) GrantCrossBattleKill(ctx context.Context, charID int64, pointsDelta int) (*domainchar.Character, int) {
	if s.charRepo == nil || charID <= 0 {
		return nil, 0
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0
	}
	_ = char.AddCurrency(domainchar.CurrencyAchillesMedal, CrossBattleMedalGrant)
	_ = s.charRepo.Update(ctx, char)
	totalPts := pointsDelta
	if s.repo != nil {
		if pts, uErr := s.repo.UpsertPVPRanking(ctx, domainpk.PVPRankingEntry{
			SeasonKey:      s.SeasonKey(),
			Mode:           "cross_battle",
			CharacterID:    charID,
			CharName:       char.Name,
			CharLevel:      char.Level,
			Points:         pointsDelta,
			Assassinations: 1,
		}); uErr == nil {
			totalPts = pts
		}
	}
	return char, totalPts
}

func (s *RoomService) ListLastPVPRank(ctx context.Context) map[string]interface{} {
	out := make(map[string]interface{})
	if s.repo == nil {
		return out
	}
	rows, err := s.repo.ListPVPRankingsSafe(ctx, s.SeasonKey(), "pvp3v3", "", 30)
	if err != nil {
		return out
	}
	for i, r := range rows {
		out[strconv.Itoa(i+1)] = map[string]interface{}{
			"rank": i + 1,
			"name": r.CharName,
			"pnt":  r.Points,
		}
	}
	return out
}

func (s *RoomService) ListCrossBattleRank(ctx context.Context, nameFilter string) map[string]interface{} {
	out := make(map[string]interface{})
	if s.repo == nil {
		return out
	}
	rows, err := s.repo.ListPVPRankingsSafe(ctx, s.SeasonKey(), "cross_battle", nameFilter, 30)
	if err != nil {
		return out
	}
	for i, r := range rows {
		out[strconv.Itoa(i+1)] = map[string]interface{}{
			"cid":    r.CharacterID,
			"name":   r.CharName,
			"level":  r.CharLevel,
			"assasi": r.Assassinations,
			"total":  r.Points,
		}
	}
	return out
}

func (s *RoomService) MoveOutArena(ctx context.Context, charID int64) {
	if s.charRepo != nil && charID > 0 {
		_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: PVPReturnMapID, X: PVPReturnX, Y: PVPReturnY})
	}
}
