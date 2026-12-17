// Custom Star Instance title crafting RPC (setCustomTitle) deducting starPnt and persisting parts.
package title

import (
	"fmt"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
)

const (
	customTitleID       = 211
	customTitleStarCost = 450
)

func (h *Handler) SetCharacterRepository(r domainchar.Repository) {
	h.charRepo = r
}

func (h *Handler) SetStatFeatureRepository(r domainfeature.Repository) {
	h.featureRepo = r
}

func parseTitleKeyInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(v)
		return n, err == nil
	default:
		return 0, false
	}
}

func (h *Handler) SetCustomTitle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 {
		return false, nil
	}
	if len(args) < 4 || h.charRepo == nil || h.titleService == nil {
		return false, nil
	}
	titleIdx, ok0 := parseTitleKeyInt(args[0])
	preKey, ok1 := parseTitleKeyInt(args[1])
	midKey, ok2 := parseTitleKeyInt(args[2])
	nextKey, ok3 := parseTitleKeyInt(args[3])
	if !ok0 || !ok1 || !ok2 || !ok3 || titleIdx != customTitleID {
		return false, nil
	}
	if preKey < 1 || preKey > 12 || midKey < 1 || midKey > 3 || nextKey < 1 || nextKey > 12 {
		return false, nil
	}

	charID := ctx.Connection.GetCharacterID()
	char, err := h.charRepo.FindByID(ctx.Context, charID)
	if err != nil || char == nil {
		return false, nil
	}
	if err := char.DeductCurrency(domainchar.CurrencyStarPnt, customTitleStarCost); err != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Điểm Tinh Bàn không đủ (cần %d).", customTitleStarCost))
		}
		return false, nil
	}
	if err := h.charRepo.Update(ctx.Context, char); err != nil {
		return false, nil
	}

	grantRes, err := h.titleService.GrantTitle(ctx.Context, charID, customTitleID)
	if err != nil {
		return false, nil
	}
	if h.featureRepo != nil {
		_ = h.featureRepo.UpsertCharacterFeatureState(ctx.Context, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureCustomTitle,
			State: map[string]interface{}{
				"titleIndex": titleIdx,
				"preKey":     preKey,
				"midKey":     midKey,
				"nextKey":    nextKey,
			},
		})
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"starPnt": char.StarPnt})
		_ = ctx.Connection.SendCallback("onAddTitle", customTitleID)
		_ = ctx.Connection.SendCallback("onTitleUpdate", map[string]interface{}{"ct": grantRes.Titles})
	}
	return true, nil
}
