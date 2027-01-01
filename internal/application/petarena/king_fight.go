// Challenges and awards of Thú Vương Tranh Bá. Only the players around one's own place can be challenged, the same window the panel shows.
package petarena

import (
	"context"
	"errors"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/petarena"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type KingOutcome struct {
	BattleID     int64
	Won          bool
	DefenderName string
	Points       int
	NewPlace     int
	Char         *domainchar.Character
}

func kingWindow(self, size int) (int, int) {
	start := max(min(self-challengersAbove, size-challengeWindow), 0)
	return start, min(start+challengeWindow, size)
}

func (s *Service) KingFight(ctx context.Context, attackerID, defenderID int64) (*KingOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	attacker, err := s.kingEntry(ctx, attackerID)
	if err != nil {
		return nil, err
	}
	if !kingHours(now) {
		return nil, ErrKingHours
	}
	if entryInt(attacker, entryPlaceKey) == 0 {
		return nil, ErrKingTeam
	}
	if attacker.UsedFights >= attacker.MaxFights {
		return nil, ErrNoFights
	}
	if attacker.CooldownEndsAtMS > now.UnixMilli() {
		return nil, ErrCooldown
	}
	rows, err := s.kingBoard(ctx, attacker.Season)
	if err != nil {
		return nil, err
	}
	self, target := boardIndex(rows, attackerID), boardIndex(rows, defenderID)
	start, end := kingWindow(self, len(rows))
	if self < 0 || target < start || target >= end || target == self {
		return nil, ErrKingTarget
	}
	defender, err := s.loadEntry(ctx, defenderID, attacker.Season)
	if err != nil {
		return nil, ErrKingTarget
	}
	char, err := s.character(ctx, attackerID)
	if err != nil {
		return nil, err
	}
	if err := s.teams.CheckDuelFormation(ctx, attackerID, entryConf(attacker), kingRules(char.Level)); err != nil {
		return nil, err
	}
	attackers, err := s.teams.FieldTeam(ctx, attackerID, entryConf(attacker))
	if err != nil {
		return nil, err
	}
	defenders, err := s.teams.FieldTeam(ctx, defenderID, entryConf(defender))
	if err != nil {
		return nil, err
	}

	attacker.UsedFights++
	attacker.CooldownEndsAtMS = now.UnixMilli() + fightCooldownMS
	if err := s.arenaRepo.SaveEntry(ctx, attacker); err != nil {
		return nil, err
	}
	duel := s.duels.SimulatePetDuel(attackers, defenders, strconv.FormatInt(now.UnixMilli(), 10)+"_"+strconv.FormatInt(attackerID, 10))
	own, enemy := rows[self].ranking, rows[target].ranking
	battle := &petarena.ArenaBattle{
		AttackerID: attackerID, DefenderID: defenderID, AttackerPetID: leadPetID(attackers), DefenderPetID: leadPetID(defenders),
		AttackerRatingBefore: own.Rating, DefenderRatingBefore: enemy.Rating, Replay: duel.Replay, Season: attacker.Season, CreatedAt: now,
	}
	out := &KingOutcome{Won: duel.ChallengerWon, DefenderName: entryText(defender, entryNameKey), Points: kingPoints(duel.ChallengerWon)}
	if duel.ChallengerWon {
		battle.WinnerID = &battle.AttackerID
		own.RecordWin(0)
		enemy.RecordLoss(0)
	} else {
		battle.WinnerID = &battle.DefenderID
		own.RecordLoss(0)
		enemy.RecordWin(0)
	}
	if err := s.arenaRepo.SaveBattle(ctx, battle); err != nil {
		return nil, err
	}
	if err := errors.Join(s.arenaRepo.SaveRanking(ctx, own), s.arenaRepo.SaveRanking(ctx, enemy)); err != nil {
		return nil, err
	}
	if duel.ChallengerWon && target < self {
		if err := s.swapPlaces(ctx, attacker, defender); err != nil {
			return nil, err
		}
		out.NewPlace = target + 1
	}
	out.BattleID = battle.ID
	if out.Char, err = s.character(ctx, attackerID); err == nil {
		err = s.creditPoints(ctx, out.Char, out.Points, false)
	}
	if err != nil {
		s.logger.Error("king arena points not credited", zap.Int64("character_id", attackerID), zap.Error(err))
		out.Points = 0
	}
	return out, nil
}

func kingPoints(won bool) int {
	if won {
		return kingWinPoints
	}
	return kingLossPoints
}

func (s *Service) swapPlaces(ctx context.Context, a, b *petarena.Entry) error {
	high, low := entryInt(b, entryPlaceKey), entryInt(a, entryPlaceKey)
	a.ConfData[entryPlaceKey], b.ConfData[entryPlaceKey] = high, low
	if err := s.arenaRepo.SaveEntry(ctx, a); err != nil {
		return err
	}
	if err := s.arenaRepo.SaveEntry(ctx, b); err != nil {
		a.ConfData[entryPlaceKey] = low
		return errors.Join(err, s.arenaRepo.SaveEntry(ctx, a))
	}
	return nil
}

func (s *Service) kingAward(ctx context.Context, charID int64, season int) (rank, points int, claimed bool, err error) {
	rows, err := s.kingBoard(ctx, season)
	if err != nil {
		return 0, 0, false, err
	}
	index := boardIndex(rows, charID)
	if index < 0 || index >= awardRankSpan {
		return 0, 0, false, nil
	}
	reward, err := s.arenaRepo.GetReward(ctx, charID, season)
	if err != nil && !errors.Is(err, pkgerrors.ErrNotFound) {
		return 0, 0, false, err
	}
	return index + 1, seasonAward(kingAwardRegion, index), err == nil && reward != nil && reward.ClaimedAt != nil, nil
}

func (s *Service) KingClaim(ctx context.Context, charID int64) (*domainchar.Character, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	phase, now := s.KingPhase(), s.now()
	if phase.State != KingAwards {
		return nil, 0, ErrKingAward
	}
	rank, points, claimed, err := s.kingAward(ctx, charID, phase.Season)
	switch {
	case err != nil:
		return nil, 0, err
	case rank == 0:
		return nil, 0, ErrKingAward
	case claimed:
		return nil, 0, ErrClaimed
	}
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	reward := &petarena.ArenaReward{
		CharacterID: charID, Season: phase.Season, Rank: rank, ClaimedAt: &now, CreatedAt: now,
		RewardsClaimed: map[string]interface{}{"points": points},
	}
	if err := s.arenaRepo.SaveReward(ctx, reward); err != nil {
		return nil, 0, err
	}
	if err := s.creditPoints(ctx, char, points, false); err != nil {
		reward.ClaimedAt = nil
		return nil, 0, errors.Join(err, s.arenaRepo.SaveReward(ctx, reward))
	}
	return char, points, nil
}
