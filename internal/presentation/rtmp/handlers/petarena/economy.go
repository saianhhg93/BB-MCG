// Arena purchases and season awards: extra turns, skipping the wait and claiming last season's points.
package petarena

import (
	apppetarena "mcgame-server/internal/application/petarena"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) AddPetFightNum(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.buyFight(ctx, false)
}

func (h *Handler) AddPetFightNumActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.buyFight(ctx, true)
}

func (h *Handler) buyFight(ctx *rtmp.RPCContext, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	char, newMax, err := h.arenaService.BuyExtraFight(requestContext(ctx), characterID, activity)
	if err != nil {
		return h.refuse(ctx, "addPetFightNum", err)
	}
	payload := map[string]interface{}{"f": true, "max": newMax}
	h.push(ctx, "onUPP", map[string]interface{}{"gold": char.Gold})
	h.push(ctx, arenaCallback("addArenaNum", activity), payload)
	return payload, nil
}

func (h *Handler) ClearArenaCD(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.clearCooldown(ctx, false)
}

func (h *Handler) ClearArenaCDActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.clearCooldown(ctx, true)
}

func (h *Handler) clearCooldown(ctx *rtmp.RPCContext, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return false, err
	}
	char, err := h.arenaService.ClearCooldown(requestContext(ctx), characterID, activity)
	if err != nil {
		return h.refuse(ctx, "clearArenaCD", err)
	}
	h.push(ctx, "onUPP", map[string]interface{}{"gold": char.Gold})
	return true, nil
}

func (h *Handler) GetPetRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.claimAward(ctx, false)
}

func (h *Handler) GetPetRankAwardActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.claimAward(ctx, true)
}

func (h *Handler) claimAward(ctx *rtmp.RPCContext, activity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	char, points, err := h.arenaService.ClaimSeasonReward(requestContext(ctx), characterID, activity)
	if err != nil {
		return h.refuse(ctx, "getPetRankAward", err)
	}
	if activity {
		h.pushPoints(ctx, char.ID, domainchar.CurrencyPetArenaAct, points, char.PetArenaActPoint)
	} else {
		h.pushPoints(ctx, char.ID, domainchar.CurrencyPetArena, points, char.PetArenaPoint)
	}
	return map[string]interface{}{"success": true, "points": points}, nil
}

func (h *Handler) pushPoints(ctx *rtmp.RPCContext, characterID int64, currency, gained, total int) {
	if gained <= 0 {
		return
	}
	key, upp := "paPnt", map[string]interface{}{"petArenaPoint": total, "paPnt": total}
	if currency == domainchar.CurrencyPetArenaAct {
		key, upp = "petPK_202504", map[string]interface{}{"petArenaActPoint": total, "petPK": total}
	}
	h.push(ctx, "onAddMoney", float64(characterID), key, float64(gained), float64(total))
	h.push(ctx, "onUPP", upp)
}

func (h *Handler) pushFightReward(ctx *rtmp.RPCContext, characterID int64, reward *apppetarena.FightReward) {
	if reward == nil {
		return
	}
	h.pushPoints(ctx, characterID, domainchar.CurrencyPetArena, reward.ArenaPointsGain, reward.PetArenaPoint)
	h.pushPoints(ctx, characterID, domainchar.CurrencyPetArenaAct, reward.ActPointsGain, reward.PetArenaAct)
}
