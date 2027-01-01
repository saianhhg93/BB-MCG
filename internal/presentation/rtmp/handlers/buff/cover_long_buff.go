// Buff overlap confirmation RPC handler (coverLongBuff). The client echoes the offered payload; only its buff id is
// read, and only an offer the server made can be accepted.
package buff

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) CoverLongBuff(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h == nil || h.buffService == nil || ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	charID, err := h.characterID(ctx)
	if err != nil {
		return nil, err
	}
	bid := extractCoverBuffID(args)
	if bid <= 0 {
		return nil, pkgerrors.ErrInvalidInput
	}
	removedIDs, stored, err := h.buffService.AcceptCover(ctx.Context, charID, bid)
	if err != nil {
		h.logger.Info("coverLongBuff refused", zap.Int64("character_id", charID), zap.Int("buff_id", bid), zap.Error(err))
		return nil, nil
	}
	for _, rid := range removedIDs {
		_ = ctx.Connection.SendCallback("delBuff", rid)
	}
	if stored != nil {
		_ = ctx.Connection.SendCallback("onAddLongBuff", h.buffService.BuildLongBuffPayload(stored))
	}
	if h.characterRepo != nil && h.itemService != nil {
		if char, ferr := h.characterRepo.FindByID(ctx.Context, charID); ferr == nil && char != nil {
			rtmputils.RefreshAndPushCharacterStats(ctx, h.itemService, char)
		}
	}
	return nil, nil
}

func extractCoverBuffID(args []interface{}) int {
	if len(args) == 0 || args[0] == nil {
		return 0
	}
	first := unwrapCoverBuffEntry(args[0])
	bid, _ := parseCoverBuffInt(first["bid"])
	return bid
}

func unwrapCoverBuffEntry(raw interface{}) map[string]interface{} {
	switch v := raw.(type) {
	case map[string]interface{}:
		if nested, ok := v["0"].(map[string]interface{}); ok {
			return nested
		}
		if _, hasBid := v["bid"]; hasBid {
			return v
		}
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				return m
			}
		}
		return v
	case []interface{}:
		if len(v) > 0 {
			if m, ok := v[0].(map[string]interface{}); ok {
				return m
			}
		}
	}
	return nil
}

func parseCoverBuffInt(raw interface{}) (int, bool) {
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
