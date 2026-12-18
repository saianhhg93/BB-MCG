// 3v3 PVP room queue matchmaker, battle tracking, and post-match ELO/currency settlement.
package pk

import (
	"context"
	"sort"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
)

func (s *RoomService) SetTeamPVPSettlementNotifier(fn func([]TeamPVPSettlement)) {
	s.mu.Lock()
	s.settlementNotifier = fn
	s.mu.Unlock()
}

func (s *RoomService) MatchQueuedRooms() ([]int64, []int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var queued []*PVPRoom
	for _, rm := range s.rooms {
		if rm != nil && rm.Queued && !rm.InMatch && len(rm.MemberIDs()) > 0 {
			queued = append(queued, rm)
		}
	}
	if len(queued) < 2 {
		return nil, nil, false
	}
	sort.Slice(queued, func(i, j int) bool {
		return queued[i].ID < queued[j].ID
	})

	rmA, rmB := queued[0], queued[1]
	rmA.Queued = false
	rmB.Queued = false
	rmA.InMatch = true
	rmB.InMatch = true
	return rmA.MemberIDs(), rmB.MemberIDs(), true
}

func (s *RoomService) RollbackMatchRooms(memberIDs []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, cid := range memberIDs {
		if rid, ok := s.charRoom[cid]; ok {
			if rm := s.rooms[rid]; rm != nil {
				rm.InMatch = false
			}
		}
	}
}

func (s *RoomService) RegisterTeamMatch(battleID string) {
	if battleID == "" {
		return
	}
	s.mu.Lock()
	if s.activeTeamBattles == nil {
		s.activeTeamBattles = make(map[string]bool)
	}
	s.activeTeamBattles[battleID] = true
	s.mu.Unlock()
}

func (s *RoomService) OnTeamPVPBattleEnd(ctx context.Context, battleID string, teamAIDs, teamBIDs []int64, teamAWon bool) {
	s.mu.Lock()
	isTeamMatch := s.activeTeamBattles[battleID]
	delete(s.activeTeamBattles, battleID)
	notifier := s.settlementNotifier
	for _, cid := range append(append([]int64(nil), teamAIDs...), teamBIDs...) {
		if rid, ok := s.charRoom[cid]; ok {
			if rm := s.rooms[rid]; rm != nil {
				rm.InMatch = false
				rm.Queued = false
			}
		}
	}
	s.mu.Unlock()

	if !isTeamMatch {
		return
	}

	winners := teamAIDs
	losers := teamBIDs
	if !teamAWon {
		winners = teamBIDs
		losers = teamAIDs
	}

	settlements := make([]TeamPVPSettlement, 0, len(winners)+len(losers))
	for _, cid := range winners {
		settlements = append(settlements, s.applyMemberSettlement(ctx, cid, true))
	}
	for _, cid := range losers {
		settlements = append(settlements, s.applyMemberSettlement(ctx, cid, false))
	}
	if notifier != nil && len(settlements) > 0 {
		notifier(settlements)
	}
}

func (s *RoomService) applyMemberSettlement(ctx context.Context, charID int64, isWinner bool) TeamPVPSettlement {
	scoreDelta := ThreePVPLossPoints
	tokenDelta := ThreePVPLossTokens
	if isWinner {
		scoreDelta = ThreePVPWinPoints
		tokenDelta = ThreePVPAwardTokens
	}

	s.mu.Lock()
	if s.teamScores == nil {
		s.teamScores = make(map[int64]int)
	}
	oldScore := s.teamScores[charID]
	newScore := oldScore + scoreDelta
	s.teamScores[charID] = newScore
	s.mu.Unlock()

	charName := ""
	charLevel := 50
	if s.charRepo != nil && charID > 0 {
		if char, err := s.charRepo.FindByID(ctx, charID); err == nil && char != nil {
			charName = char.Name
			charLevel = char.Level
			_ = char.AddCurrency(domainchar.CurrencyThreePvpPoint, tokenDelta)
			_ = s.charRepo.Update(ctx, char)
		}
	}
	if s.repo != nil && charID > 0 {
		wins := 0
		losses := 1
		if isWinner {
			wins = 1
			losses = 0
		}
		_, _ = s.repo.UpsertPVPRanking(ctx, domainpk.PVPRankingEntry{
			SeasonKey:   s.SeasonKey(),
			Mode:        "3v3",
			CharacterID: charID,
			CharName:    charName,
			CharLevel:   charLevel,
			Points:      newScore,
			Wins:        wins,
			Losses:      losses,
		})
	}
	return TeamPVPSettlement{
		CharID:   charID,
		NewScore: newScore,
		OldScore: oldScore,
		Tokens:   tokenDelta,
		IsWinner: isWinner,
	}
}
