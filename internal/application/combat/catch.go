// Open-sourced by BaoLT

package combat

import (
	"context"
	"math"
	"math/rand"
	"strconv"

	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

type combatCatchHandler struct {
	service *Service
	rng     func(int) int
}

func newCombatCatchHandler(service *Service) domaincombat.CatchHandler {
	return &combatCatchHandler{service: service}
}

func (h *combatCatchHandler) AttemptCatch(actorID string, creatureEntityID int64, creatureLevel int, currentHP int, maxHP int) domaincombat.CatchResult {
	if h == nil || h.service == nil || h.service.petService == nil || h.service.charRepo == nil {
		return domaincombat.CatchResult{}
	}

	charID, err := strconv.ParseInt(actorID, 10, 64)
	if err != nil {
		return domaincombat.CatchResult{}
	}

	char, err := h.service.charRepo.FindByID(context.Background(), charID)
	if err != nil || char == nil {
		return domaincombat.CatchResult{}
	}

	gm := h.service.getGameDataManager()
	if gm == nil {
		return domaincombat.CatchResult{}
	}

	creatureTpl := gm.GetCreature(int(creatureEntityID))
	if creatureTpl == nil {
		return domaincombat.CatchResult{}
	}

	baseResult := domaincombat.CatchResult{
		SelfCatch: maxCatchDisplayValue(char.Level),
	}

	if int(creatureTpl.Catchable) != 1 {
		return baseResult
	}

	if creatureLevel <= 0 {
		creatureLevel = int(creatureTpl.UseLv)
	}
	if creatureLevel > char.Level+5 {
		return baseResult
	}

	hasCapacity, err := h.service.petService.HasPetCapacity(context.Background(), charID, 1)
	if err != nil || !hasCapacity {
		return baseResult
	}

	catchBase, catchHPBonus := h.service.petCatchRates()
	passiveBonus := h.service.petCatchRateBonus(context.Background(), charID)
	rate := calculateCatchRateWithBonus(char.Level, creatureLevel, currentHP, maxHP, catchBase, catchHPBonus, passiveBonus)
	baseResult.Rate = rate
	if rate <= 0 {
		return baseResult
	}
	roll := rand.Intn
	if h.rng != nil {
		roll = h.rng
	}
	if roll(100) >= rate {
		return baseResult
	}

	petEntity, err := h.service.petService.ContractPet(context.Background(), charID, int(creatureEntityID))
	if err != nil {
		if h.service.logger != nil {
			h.service.logger.Warn("Catch pet contract failed",
				zap.Int64("character_id", charID),
				zap.Int64("creature_id", creatureEntityID),
				zap.Error(err))
		}
		return baseResult
	}

	baseResult.Success = true
	baseResult.PetID = petEntity.ID
	return baseResult
}

func calculateCatchRateWithParams(characterLevel int, creatureLevel int, currentHP int, maxHP int, baseStart int, hpBonusScale int) int {
	return calculateCatchRateWithBonus(characterLevel, creatureLevel, currentHP, maxHP, baseStart, hpBonusScale, 0)
}

func calculateCatchRateWithBonus(characterLevel int, creatureLevel int, currentHP int, maxHP int, baseStart int, hpBonusScale int, passiveBonus int) int {
	if maxHP <= 0 {
		return 0
	}

	hpRatio := float64(currentHP) / float64(maxHP)
	if hpRatio < 0 {
		hpRatio = 0
	}
	if hpRatio > 1 {
		hpRatio = 1
	}

	missingHPRatio := 1 - hpRatio
	baseRate := baseStart + int(math.Round(missingHPRatio*float64(hpBonusScale)))

	levelDelta := characterLevel - creatureLevel
	switch {
	case levelDelta >= 0:
		baseRate += minCatchRateBonus(levelDelta)
	default:
		baseRate -= minCatchRateBonus(-levelDelta) * 2
	}
	baseRate += passiveBonus

	if baseRate < 5 {
		return 5
	}
	if baseRate > 95 {
		return 95
	}
	return baseRate
}

func calculateCatchRate(characterLevel int, creatureLevel int, currentHP int, maxHP int) int {
	return calculateCatchRateWithParams(characterLevel, creatureLevel, currentHP, maxHP, 20, 65)
}

func minCatchRateBonus(delta int) int {
	if delta <= 0 {
		return 0
	}
	if delta > 5 {
		return 5
	}
	return delta
}

func maxCatchDisplayValue(level int) int {
	if level <= 0 {
		return 1
	}
	return level
}
