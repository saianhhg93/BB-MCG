// Pet feathering (toPetFeather) and its gold milestone jump (toPetFeatherNextStep).
// The tables live in evolution_feather.go; reaching stage 9 of rounds 1 and 2 opens the next round at stage 0.
package pet

import (
	"context"
	"math"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const petFeatherTopReason = "Thần thú này đã Vũ Hóa đến cấp cao nhất!"

func (s *Service) FeatherPet(ctx context.Context, charID, petID int64, useProtect bool) (*PetFeatherResult, error) {
	defer s.lockPetUpgrade(charID)()

	p, char, round, stage, err := s.loadFeatherState(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	cost := petFeatherCostParam * petFeatherCostTable[round][stage]
	if err := char.DeductCurrency(domainchar.CurrencyNpPoint, cost); err != nil {
		return nil, newPetOperationError("Không đủ Năng Lượng Tự Nhiên!", pkgerrors.ErrInsufficientFunds)
	}
	result := &PetFeatherResult{Pet: p, PID: p.ID, Num: 1, Protect: useProtect, SpentNP: true}
	if charms := petFeatherProtectTable[round][stage]; useProtect && charms > 0 {
		if s.itemRepo == nil {
			return nil, pkgerrors.ErrSystemError
		}
		if result.Charms, err = s.consumeBagTemplate(ctx, charID, petFeatherProtectTID, charms); err != nil {
			return nil, newPetOperationError("Bùa Cầu Nguyện không đủ!", err)
		}
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	balance, _ := char.GetGameCurrencyTotal(domainchar.CurrencyNpPoint)
	result.NewNpPnt = int64(balance)

	result.Success = s.rollFusionChance(s.featherRate(round, stage))
	switch {
	case result.Success:
		round, stage = normalizeFeatherStep(round, stage+1)
	case !useProtect:
		stage -= stage % petFeatherMilestone
	}
	return result, s.saveFeatherState(ctx, result, round, stage)
}

func (s *Service) FeatherPetNextStep(ctx context.Context, charID, petID int64) (*PetFeatherResult, error) {
	defer s.lockPetUpgrade(charID)()

	p, char, round, stage, err := s.loadFeatherState(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	gold, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, petFeatherGoldTable[round][stage])
	if err != nil {
		return nil, newPetOperationError("Không đủ Vàng!", pkgerrors.ErrInsufficientFunds)
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	result := &PetFeatherResult{Pet: p, PID: p.ID, Num: 100, Success: true, NewGold: gold, SpentGold: true}
	round, stage = normalizeFeatherStep(round, (stage/petFeatherMilestone+1)*petFeatherMilestone)
	return result, s.saveFeatherState(ctx, result, round, stage)
}

func (s *Service) featherRate(round, stage int) int {
	rate := petFeatherSuccessRates[round][stage]
	if s.rateProvider == nil {
		return rate
	}
	return min(100, int(math.Round(float64(rate)*s.rateProvider.PetFeatherRateMultiplier())))
}

func (s *Service) loadFeatherState(ctx context.Context, charID, petID int64) (*domainpet.Pet, *domainchar.Character, int, int, error) {
	if s.petRepo == nil || s.charRepo == nil {
		return nil, nil, 0, 0, pkgerrors.ErrSystemError
	}
	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	envo := readEnvoMap(p.Property["envoInfo"])
	if contractInt(envo["envo"]) <= 0 {
		return nil, nil, 0, 0, newPetOperationError("Pet chưa tiến hóa, không thể Vũ Hóa!", pkgerrors.ErrInvalidInput)
	}
	round, stage := normalizeFeatherStep(contractInt(envo["round"]), contractInt(envo["stage"]))
	if stage >= petFeatherMaxStage {
		return nil, nil, 0, 0, newPetOperationError(petFeatherTopReason, pkgerrors.ErrInvalidInput)
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, 0, 0, pkgerrors.ErrNotFound
	}
	return p, char, round, stage, nil
}

func (s *Service) saveFeatherState(ctx context.Context, result *PetFeatherResult, round, stage int) error {
	p := result.Pet
	result.Round, result.Stage = round, stage
	p.Property["envoInfo"] = map[string]interface{}{"envo": max(1, p.EvolutionLv), "round": round, "stage": stage}
	applyFeatherEvolutionAptitudes(p, round, stage)
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return err
	}
	s.logger.Info("Pet feathered",
		zap.Int64("character_id", p.CharacterID),
		zap.Int64("pet_id", p.ID),
		zap.Bool("success", result.Success),
		zap.Bool("gold_step", result.SpentGold),
		zap.Int("round", round),
		zap.Int("stage", stage))
	return nil
}

func normalizeFeatherStep(round, stage int) (int, int) {
	round = min(max(round, 0), petFeatherMaxRound)
	stage = min(max(stage, 0), petFeatherMaxStage)
	if stage == petFeatherMaxStage && round < petFeatherMaxRound {
		return round + 1, 0
	}
	return round, stage
}

func (s *Service) findHandbookEvolution(creatureTID int) (int, int) {
	if s == nil || s.gameDataManager == nil || creatureTID <= 0 {
		return 0, 0
	}
	for _, hb := range s.gameDataManager.GetAllCreatureHandbooks() {
		if hb != nil && int(hb.RelateID) == creatureTID && int(hb.EvolutionID) > 0 {
			return int(hb.ID), int(hb.EvolutionID)
		}
	}
	return 0, 0
}
