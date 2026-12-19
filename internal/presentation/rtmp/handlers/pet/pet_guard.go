// Open-sourced by BaoLT

package pet

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) GetPetGuardData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	payload, err := h.petService.GetPetGuardData(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if err := ctx.Connection.SendCallback("onUpdatePetGuardData", payload); err != nil {
		h.logger.Warn("Failed to send onUpdatePetGuardData callback", zap.Error(err))
	}

	return payload, nil
}

func (h *Handler) PutDownPet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	sid, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}

	prevPayload, _ := h.petService.GetPetGuardData(ctx.Context, characterID)
	payload, err := h.petService.PutDownPet(ctx.Context, characterID, sid)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if err := ctx.Connection.SendCallback("onUpdatePetGuardData", payload); err != nil {
		h.logger.Warn("Failed to send onUpdatePetGuardData callback", zap.Error(err))
	}
	h.pushPetGuardStatRefresh(ctx, characterID, prevPayload, payload)

	return payload, nil
}

func (h *Handler) UpGuardSid(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	sid, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}
	costType, err := parseIntArg(args[1])
	if err != nil {
		return nil, err
	}

	result, err := h.petService.UpgradePetGuardSid(ctx.Context, characterID, sid, costType)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if err := ctx.Connection.SendCallback("onUpdatePetGuardData", result.Payload); err != nil {
		h.logger.Warn("Failed to send onUpdatePetGuardData callback", zap.Error(err))
	}
	if result.CurrencyKey != "" {
		if err := ctx.Connection.SendCallback("onMinusMoney", float64(characterID), result.CurrencyKey, float64(result.Spent), float64(result.NewBalance)); err != nil {
			h.logger.Warn("Failed to send onMinusMoney callback after pet guard upgrade", zap.Error(err))
		}
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			result.CurrencyKey: result.NewBalance,
		})
	}
	h.pushPetGuardStatRefresh(ctx, characterID, nil, result.Payload)

	return result.Payload, nil
}

func (h *Handler) MovePetToPetGuardSid(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	sid, err := parseIntArg(args[1])
	if err != nil {
		return nil, err
	}

	prevPayload, _ := h.petService.GetPetGuardData(ctx.Context, characterID)
	payload, err := h.petService.MovePetToPetGuardSid(ctx.Context, characterID, petID, sid)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if err := ctx.Connection.SendCallback("onUpdatePetGuardData", payload); err != nil {
		h.logger.Warn("Failed to send onUpdatePetGuardData callback", zap.Error(err))
	}
	h.pushPetGuardStatRefresh(ctx, characterID, prevPayload, payload)

	return payload, nil
}

func (h *Handler) pushPetGuardStatRefresh(ctx *rtmp.RPCContext, charID int64, prevPayload, curPayload map[string]interface{}) {
	if h == nil || h.petService == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	seen := make(map[int64]struct{})
	collect := func(payload map[string]interface{}) {
		if payload == nil {
			return
		}
		petData, ok := payload["petData"].(map[string]interface{})
		if !ok {
			return
		}
		for sid := 0; sid <= 4; sid++ {
			id := parseGuardPetID(petData[strconv.Itoa(sid)])
			if id > 0 {
				seen[id] = struct{}{}
			}
		}
	}
	collect(prevPayload)
	collect(curPayload)
	for petID := range seen {
		p, err := h.petService.GetPetDetail(ctx.Context, charID, petID)
		if err != nil || p == nil {
			continue
		}
		sendPetPropRefresh(ctx, p)
	}
}

func parseGuardPetID(raw interface{}) int64 {
	switch v := raw.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	default:
		return 0
	}
}
