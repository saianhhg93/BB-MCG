// Tower challenge: the saved pet formation fights the floor's guardians on the shared duel engine.
// Client rules: only a win spends a turn; a win pays the floor's TBL_CARVE_AWARD row (Award in KP and one ItemID,
// granted by the handler). The atomic floor advance stays in player.ppve_challenge_next_floor.
// Guardian strength is server-defined because the client ships no guardian table: one guardian, plus one more
// every 30 floors, level equal to the floor, with the look of a regular creature template.
package pet

import (
	"context"
	"errors"
	"fmt"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	ppveGuardianFloors = 30
	ppveGuardianBaseID = 900000000
)

var ppveGuardianLooks = [14]int{1, 2, 3, 4, 7, 8, 32, 42, 43, 54, 73, 78, 111, 331}

func (s *PPVEService) duelRules(ctx context.Context, charID int64) (DuelRules, error) {
	char, err := s.chars.FindByID(ctx, charID)
	if err != nil {
		return DuelRules{}, err
	}
	if char == nil {
		return DuelRules{}, ErrPPVEServiceConfig
	}
	return DuelRules{OwnerLevel: char.Level, Seats: petarena.DuelLastSeat - petarena.DuelFirstSeat + 1}, nil
}

func (s *PPVEService) ChallengeNextFloor(ctx context.Context, charID int64) (*PPVEChallengeResult, error) {
	if s == nil || s.repo == nil || s.chars == nil || s.teams == nil || s.duels == nil {
		return nil, ErrPPVEServiceConfig
	}
	defer s.lockCharacter(charID)()

	state, err := s.LoadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	now := gametime.Now()
	today := gametime.DayKey(now)
	applyPPVEDailyReset(state, today)
	if state.PPVEFloor >= PPVEMaxFloor {
		return nil, ErrAlreadyMaxFloor
	}
	if state.FreeTime <= 0 && state.GoldClgTime <= 0 {
		return nil, ErrNoFreeChallenges
	}
	rules, err := s.duelRules(ctx, charID)
	if err != nil {
		return nil, err
	}
	if err := s.teams.CheckDuelFormation(ctx, charID, state.PPVEConfig, rules); err != nil {
		return nil, err
	}
	team, err := s.teams.DuelTeam(ctx, charID, state.PPVEConfig)
	if err != nil {
		return nil, err
	}

	floor := state.PPVEFloor + 1
	result := &PPVEChallengeResult{
		State:    state,
		FloorNum: floor,
		ReplayID: fmt.Sprintf("%d_%d", now.UnixMilli(), charID),
		RankList: []PPVERankEntry{},
		MyRank:   -1,
	}
	duel := s.duels.SimulatePetDuel(team, s.floorGuardians(floor), result.ReplayID)
	s.storeReplay(result.ReplayID, &duel.Replay)
	result.Won, result.Unfinished = duel.ChallengerWon, duel.Unfinished
	if result.Won {
		if err := s.advanceFloor(ctx, charID, today, result); err != nil {
			return nil, err
		}
	}

	if result.RankList, result.MyRank, err = s.GetRank(ctx, charID, PPVERankLimit); err != nil {
		if s.logger != nil {
			s.logger.Warn("ppve: rank fetch failed after challenge", zap.Int64("character_id", charID), zap.Error(err))
		}
		result.RankList, result.MyRank = []PPVERankEntry{}, -1
	}
	return result, nil
}

func (s *PPVEService) advanceFloor(ctx context.Context, charID int64, today string, result *PPVEChallengeResult) error {
	advanced, err := s.repo.PPVEChallengeNextFloor(ctx, charID, PPVEMaxFloor, PPVEFreeChallenges, today)
	if err != nil {
		if errors.Is(err, domainfeature.ErrPPVEMaxFloor) || errors.Is(err, domainfeature.ErrPPVENoFreeChallenges) {
			return err
		}
		return fmt.Errorf("ppve: challenge floor db: %w", err)
	}
	state, err := s.LoadState(ctx, charID)
	if err != nil {
		return err
	}
	state.PPVEFloor = advanced.NewFloor
	state.TodayFloor = advanced.TodayFloor
	state.FreeTime = advanced.FreeTime
	state.LastResetDay = advanced.LastResetDay
	applyPPVEDailyReset(state, today)
	result.State, result.FloorNum = state, advanced.NewFloor
	if s.gameData == nil {
		return nil
	}
	row := s.gameData.GetCarveAward(advanced.NewFloor)
	if row == nil {
		return nil
	}
	state.KP += int(row.Award)
	result.AwardItem = int(row.ItemID)
	return s.saveState(ctx, charID, state)
}

func (s *PPVEService) floorGuardians(floor int) []petarena.DuelUnit {
	seats := [5]int{7, 6, 8, 5, 9}
	count := min(1+(floor-1)/ppveGuardianFloors, len(seats))
	guardians := make([]petarena.DuelUnit, 0, count)
	for i := 0; i < count; i++ {
		guardian := buildPPVEDefenderPet(floor)
		guardian.ID = int64(ppveGuardianBaseID + floor*10 + i)
		s.dressGuardian(guardian, ppveGuardianLooks[(floor+i-1)%len(ppveGuardianLooks)])
		guardians = append(guardians, petarena.DuelUnit{Pet: guardian, Seat: seats[i]})
	}
	return guardians
}

func (s *PPVEService) dressGuardian(guardian *domainpet.Pet, creatureID int) {
	source, ok := s.gameData.(interface {
		GetCreature(int) *models.CreatureTemplate
	})
	if !ok {
		return
	}
	if tpl := source.GetCreature(creatureID); tpl != nil {
		guardian.Name = tpl.Name
		guardian.TemplateID = creatureID
		guardian.CreatureData["resCode"] = int64(tpl.ResCode)
		guardian.CreatureData["iconCode"] = int64(tpl.IconCode)
		guardian.CreatureData["colorCode"] = int64(tpl.ColorCode)
	}
}

func buildPPVEDefenderPet(floor int) *domainpet.Pet {
	floor = max(floor, 1)
	baseStat := 4 + floor
	p := &domainpet.Pet{
		Name:            fmt.Sprintf("Tháp Tầng %d", floor),
		Level:           floor,
		GrowRate:        1.0,
		AptStrength:     200 + floor*20,
		AptStamina:      200 + floor*20,
		AptAgility:      150 + floor*12,
		AptIntelligence: 150 + floor*12,
		AptEnergy:       150 + floor*12,
		CreatureData: map[string]interface{}{
			"id":              1,
			"attStrength":     baseStat,
			"attAgility":      baseStat,
			"attStamina":      baseStat,
			"attIntelligence": baseStat,
			"attEnergy":       baseStat,
		},
	}
	p.RecalculateStats()
	if p.MaxHP <= 0 {
		p.MaxHP = 200 + floor*25
	}
	return p
}
