// Arena challenges: two saved formations fight on the shared duel engine. Every challenge uses one of the day's
// turns and starts the ten minute wait the client counts down; the replay is stored with the battle.
package petarena

import (
	"context"
	"math"
	"strconv"

	"mcgame-server/internal/domain/petarena"

	"go.uber.org/zap"
)

const (
	fightCooldownMS = int64(600000)
	arenaLogLines   = 30
)

type FightOutcome struct {
	BattleID     int64
	Won          bool
	AttackerID   int64
	AttackerName string
	DefenderID   int64
	DefenderName string
	DefenderRank int
	Entry        *petarena.Entry
	MaxCombo     int
	Reward       *FightReward
}

func (s *Service) Fight(ctx context.Context, attackerID, defenderID int64, activity bool) (*FightOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	season, err := currentSeason(now, activity)
	if err != nil {
		return nil, err
	}
	attacker, err := s.loadEntry(ctx, attackerID, season)
	if err != nil {
		return nil, err
	}
	if attackerID == defenderID {
		return nil, ErrOpponent
	}
	defender, err := s.loadEntry(ctx, defenderID, season)
	if err != nil || entryInt(defender, entryRegionKey) != entryInt(attacker, entryRegionKey) {
		return nil, ErrOpponent
	}
	if attacker.UsedFights >= attacker.MaxFights {
		return nil, ErrNoFights
	}
	if attacker.CooldownEndsAtMS > now.UnixMilli() {
		return nil, ErrCooldown
	}
	attackers, defenders, err := s.teamsFor(ctx, attacker, defender, season)
	if err != nil {
		return nil, err
	}
	attackerRanking, err := s.arenaRepo.GetOrCreateRanking(ctx, attackerID, season)
	if err != nil {
		return nil, err
	}
	defenderRanking, err := s.arenaRepo.GetOrCreateRanking(ctx, defenderID, season)
	if err != nil {
		return nil, err
	}

	attacker.UsedFights++
	attacker.CooldownEndsAtMS = now.UnixMilli() + fightCooldownMS
	if err := s.arenaRepo.SaveEntry(ctx, attacker); err != nil {
		return nil, err
	}

	duel := s.duels.SimulatePetDuel(attackers, defenders, strconv.FormatInt(now.UnixMilli(), 10)+"_"+strconv.FormatInt(attackerID, 10))
	change := ratingChange(attackerRanking.Rating, defenderRanking.Rating, duel.ChallengerWon)
	battle := &petarena.ArenaBattle{
		AttackerID:           attackerID,
		DefenderID:           defenderID,
		AttackerPetID:        leadPetID(attackers),
		DefenderPetID:        leadPetID(defenders),
		AttackerRatingBefore: attackerRanking.Rating,
		DefenderRatingBefore: defenderRanking.Rating,
		RatingChange:         change,
		Replay:               duel.Replay,
		Season:               season,
		CreatedAt:            now,
	}
	if duel.ChallengerWon {
		battle.WinnerID = &battle.AttackerID
		attackerRanking.RecordWin(change)
		defenderRanking.RecordLoss(change)
	} else {
		battle.WinnerID = &battle.DefenderID
		attackerRanking.RecordLoss(change)
		defenderRanking.RecordWin(change)
	}
	if err := s.arenaRepo.SaveBattle(ctx, battle); err != nil {
		return nil, err
	}
	if err := s.arenaRepo.SaveRanking(ctx, attackerRanking); err != nil {
		return nil, err
	}
	if err := s.arenaRepo.SaveRanking(ctx, defenderRanking); err != nil {
		return nil, err
	}

	outcome := &FightOutcome{
		BattleID:     battle.ID,
		Won:          duel.ChallengerWon,
		AttackerID:   attackerID,
		AttackerName: entryText(attacker, entryNameKey),
		DefenderID:   defenderID,
		DefenderName: entryText(defender, entryNameKey),
		Entry:        attacker,
		MaxCombo:     attackerRanking.MaxWinStreak,
	}
	if rows, err := s.board(ctx, season, entryInt(defender, entryRegionKey)); err == nil {
		outcome.DefenderRank = max(boardIndex(rows, defenderID), 0)
	}
	if outcome.Reward, err = s.AwardFightCurrencies(ctx, attackerID, duel.ChallengerWon, activity); err != nil {
		s.logger.Error("pet arena points not credited", zap.Int64("character_id", attackerID), zap.Error(err))
	}
	return outcome, nil
}

func (s *Service) teamsFor(ctx context.Context, attacker, defender *petarena.Entry, season int) ([]petarena.DuelUnit, []petarena.DuelUnit, error) {
	char, err := s.character(ctx, attacker.CharacterID)
	if err != nil {
		return nil, nil, err
	}
	if s.teams == nil || s.duels == nil {
		return nil, nil, ErrNotRegistered
	}
	if err := s.teams.CheckDuelFormation(ctx, attacker.CharacterID, entryConf(attacker), formationRules(char.Level, season)); err != nil {
		return nil, nil, err
	}
	attackers, err := s.teams.DuelTeam(ctx, attacker.CharacterID, entryConf(attacker))
	if err != nil {
		return nil, nil, err
	}
	defenders, err := s.teams.DuelTeam(ctx, defender.CharacterID, entryConf(defender))
	return attackers, defenders, err
}

func leadPetID(team []petarena.DuelUnit) int64 {
	if len(team) == 0 || team[0].Pet == nil {
		return 0
	}
	return team[0].Pet.ID
}

func ratingChange(own, enemy int, won bool) int {
	expected := 1 / (1 + math.Pow(10, float64(enemy-own)/400))
	if !won {
		expected = 1 - expected
	}
	return max(int(math.Round(float64(petarena.DefaultArenaConfig().RatingKFactor)*(1-expected))), 1)
}

func (s *Service) GetBattle(ctx context.Context, battleID int64) (*petarena.ArenaBattle, error) {
	return s.arenaRepo.GetBattle(ctx, battleID)
}

func (s *Service) Log(ctx context.Context, charID int64, activity bool) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0, arenaLogLines)
	season, err := currentSeason(s.now(), activity)
	if err != nil {
		return rows, nil
	}
	battles, err := s.arenaRepo.GetBattleHistory(ctx, charID, arenaLogLines*2)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	nameOf := func(id int64) string {
		name, known := names[id]
		if !known {
			if char, err := s.character(ctx, id); err == nil {
				name = char.Name
			}
			names[id] = name
		}
		return name
	}
	for _, battle := range battles {
		if battle.Season != season || len(rows) >= arenaLogLines {
			continue
		}
		won := battle.WinnerID != nil && *battle.WinnerID == battle.AttackerID
		rows = append(rows, map[string]interface{}{
			"guest":  battle.DefenderID == charID,
			"h_cid":  float64(battle.AttackerID),
			"h_name": nameOf(battle.AttackerID),
			"g_cid":  float64(battle.DefenderID),
			"g_name": nameOf(battle.DefenderID),
			"result": fightResult(won),
			"pnt":    fightPoints(won, activity),
			"bid":    strconv.FormatInt(battle.ID, 10),
		})
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}
