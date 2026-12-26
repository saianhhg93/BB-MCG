// Open-sourced by BaoLT

package combat

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"strconv"

	domaincombat "mcgame-server/internal/domain/combat"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	catchMsgNotCatchable = "Quái này không thể bắt."
	catchMsgLevelTooHigh = "Pet cao hơn bạn 5 cấp, không thể bắt!"
	catchMsgPetBagFull   = "Pet đã đầy!"
	catchMsgSaveFailed   = "Bắt pet không thành công, vui lòng thử lại."
)

type combatCatchHandler struct {
	service *Service
	rng     func(int) int
}

func newCombatCatchHandler(service *Service) domaincombat.CatchHandler {
	return &combatCatchHandler{service: service}
}

const catchDeficitPenaltyPct = 5

func (h *combatCatchHandler) AttemptCatch(req domaincombat.CatchRequest) domaincombat.CatchResult {
	if h == nil || h.service == nil || h.service.petService == nil || h.service.charRepo == nil {
		return domaincombat.CatchResult{}
	}

	charID, err := strconv.ParseInt(req.ActorID, 10, 64)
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

	creatureTpl := gm.GetCreature(int(req.CreatureEntityID))
	if creatureTpl == nil {
		return domaincombat.CatchResult{}
	}

	passivePoints := h.service.petCatchPoints(context.Background(), charID)
	totalPoints := passivePoints + max(req.ItemCatchPoints, 0)
	baseResult := domaincombat.CatchResult{
		SelfCatch: totalPoints,
	}

	difficulty := int(creatureTpl.Catchable)
	if difficulty <= 0 {
		baseResult.Rate = -1
		baseResult.Notice = catchMsgNotCatchable
		return baseResult
	}

	creatureLevel := req.CreatureLevel
	if creatureLevel <= 0 {
		creatureLevel = int(creatureTpl.UseLv)
	}
	if creatureLevel > char.Level+5 {
		baseResult.Rate = -1
		baseResult.Notice = catchMsgLevelTooHigh
		return baseResult
	}

	hasCapacity, err := h.service.petService.HasPetCapacity(context.Background(), charID, 1)
	if err != nil || !hasCapacity {
		baseResult.Rate = -1
		baseResult.Notice = catchMsgPetBagFull
		return baseResult
	}

	catchBase, catchHPBonus := h.service.petCatchRates()
	rate := calculateCatchRateDetailed(char.Level, creatureLevel, req.CurrentHP, req.MaxHP, catchBase, catchHPBonus, difficulty, totalPoints, req.ItemCatchRatePct)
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

	petEntity, err := h.service.petService.ContractPet(context.Background(), charID, int(req.CreatureEntityID))
	if err != nil {
		if h.service.logger != nil {
			h.service.logger.Warn("Catch pet contract failed",
				zap.Int64("character_id", charID),
				zap.Int64("creature_id", req.CreatureEntityID),
				zap.Error(err))
		}
		baseResult.Rate = -1
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			baseResult.Notice = catchMsgPetBagFull
		} else {
			baseResult.Notice = catchMsgSaveFailed
		}
		return baseResult
	}

	baseResult.Success = true
	baseResult.PetID = petEntity.ID
	return baseResult
}

func calculateCatchRateDetailed(
	characterLevel int,
	creatureLevel int,
	currentHP int,
	maxHP int,
	baseStart int,
	hpBonusScale int,
	difficulty int,
	catchPoints int,
	rateBonusPct int,
) int {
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
	baseRate += rateBonusPct

	if deficit := difficulty - catchPoints; deficit > 0 {
		baseRate -= deficit * catchDeficitPenaltyPct
	}

	if baseRate < 5 {
		return 5
	}
	if baseRate > 95 {
		return 95
	}
	return baseRate
}

func calculateCatchRateWithParams(characterLevel int, creatureLevel int, currentHP int, maxHP int, baseStart int, hpBonusScale int) int {
	return calculateCatchRateDetailed(characterLevel, creatureLevel, currentHP, maxHP, baseStart, hpBonusScale, 0, 0, 0)
}

func calculateCatchRateWithBonus(characterLevel int, creatureLevel int, currentHP int, maxHP int, baseStart int, hpBonusScale int, passiveBonus int) int {
	return calculateCatchRateDetailed(characterLevel, creatureLevel, currentHP, maxHP, baseStart, hpBonusScale, 0, 0, passiveBonus)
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
