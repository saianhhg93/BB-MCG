// Open-sourced by BaoLT

package combat

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"strconv"

	"mcgame-server/internal/application/combat/effectmap"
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

type PetCatchRateConfig struct {
	BaseHigher     int
	BaseEqual      int
	BaseLower      int
	MissingHPBonus int
	DeficitPenalty int
}

func DefaultPetCatchRateConfig() PetCatchRateConfig {
	return PetCatchRateConfig{
		BaseHigher:     50,
		BaseEqual:      36,
		BaseLower:      5,
		MissingHPBonus: 65,
		DeficitPenalty: 2,
	}
}

type combatCatchHandler struct {
	service *Service
	rng     func(int) int
}

func newCombatCatchHandler(service *Service) domaincombat.CatchHandler {
	return &combatCatchHandler{service: service}
}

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

	catchCfg := h.service.petCatchRates()
	guildRateBonus := h.service.guildCatchRateBonus(context.Background(), charID)
	rate := calculateCatchRateDetailed(char.Level, creatureLevel, req.CurrentHP, req.MaxHP, catchCfg, difficulty, totalPoints, req.ItemCatchRatePct, guildRateBonus)
	baseResult.Rate = rate
	if rate <= 0 {
		baseResult.EffectID = effectmap.CatchEffect(false)
		return baseResult
	}
	roll := rand.Intn
	if h.rng != nil {
		roll = h.rng
	}
	if roll(100) >= rate {
		baseResult.EffectID = effectmap.CatchEffect(false)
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
	baseResult.EffectID = effectmap.CatchEffect(true)
	return baseResult
}

func calculateCatchRateDetailed(
	characterLevel int,
	creatureLevel int,
	currentHP int,
	maxHP int,
	cfg PetCatchRateConfig,
	difficulty int,
	catchPoints int,
	itemRateBonusPct int,
	guildRateBonusPct int,
) int {
	base := cfg.BaseLower
	if characterLevel > creatureLevel {
		base = cfg.BaseHigher
	} else if characterLevel == creatureLevel {
		base = cfg.BaseEqual
	}

	hpRatio := 1.0
	if maxHP > 0 {
		hpRatio = float64(currentHP) / float64(maxHP)
		if hpRatio < 0 {
			hpRatio = 0
		}
		if hpRatio > 1 {
			hpRatio = 1
		}
	}

	missingHPBonus := int(math.Round((1.0 - hpRatio) * float64(cfg.MissingHPBonus)))
	deficit := difficulty - catchPoints
	if deficit < 0 {
		deficit = 0
	}

	rate := base + missingHPBonus + itemRateBonusPct + guildRateBonusPct - deficit*cfg.DeficitPenalty
	if rate < 5 {
		return 5
	}
	if rate > 95 {
		return 95
	}
	return rate
}
