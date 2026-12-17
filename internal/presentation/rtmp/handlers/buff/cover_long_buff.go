// Buff overlap confirmation RPC handler (coverLongBuff).
package buff

import (
	"strconv"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) CoverLongBuff(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h == nil || h.buffService == nil || ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	charID, err := h.characterID(ctx)
	if err != nil {
		return nil, err
	}
	bid, durSec, buffType := extractCoverBuffParams(args)
	if bid <= 0 {
		return nil, pkgerrors.ErrInvalidInput
	}
	if buffType <= 0 {
		buffType = domainbuff.TypePermanent
	}
	req := appbuff.AddRequest{
		BuffID:   bid,
		BuffType: buffType,
		Source:   "coverLongBuff",
	}
	if durSec > 0 {
		req.Duration = time.Duration(durSec) * time.Second
	}
	removedIDs, stored, err := h.buffService.CoverLongBuff(ctx.Context, charID, bid, req)
	if err != nil {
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
			rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
		}
	}
	return nil, nil
}

func extractCoverBuffParams(args []interface{}) (int, int, int) {
	if len(args) == 0 || args[0] == nil {
		return 0, 0, 0
	}
	first := unwrapCoverBuffEntry(args[0])
	if first == nil {
		return 0, 0, 0
	}
	bid, _ := parseCoverBuffInt(first["bid"])
	if bid <= 0 {
		bid, _ = parseCoverBuffInt(first["buffId"])
	}
	dur, _ := parseCoverBuffInt(first["timeLeft"])
	if dur <= 0 {
		dur, _ = parseCoverBuffInt(first["timeAll"])
	}
	bt, _ := parseCoverBuffInt(first["type"])
	return bid, dur, bt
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
