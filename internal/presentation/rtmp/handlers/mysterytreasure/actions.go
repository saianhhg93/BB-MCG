// Open-sourced by BaoLT

// Mystery Treasure RPC action implementations.
// All handlers reply via _result (Responder pattern).
// onGetChipBagData delegates to the rune service to avoid duplicating the chip-bag store.
// getMysTreBuffByKind validates kind in [1,64] and returns a documented-empty buff list.
// updateMysTreBagPush is a shared helper for outbound bag pushes.
package mysterytreasure

import (
	"sort"
	"strconv"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	apprune "mcgame-server/internal/application/rune"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	minBuffKind = 1
	maxBuffKind = 64
)

func charIDFromCtx(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.CharacterID == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func (h *Handler) GetMysBookData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("onGetMysBookData called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, pkgerrors.ErrUnauthorized
	}

	st, err := h.mysService.Load(ctx.Context, charID)
	if err != nil {
		h.logger.Error("onGetMysBookData: load failed", zap.Int64("char_id", charID), zap.Error(err))
		return map[string]interface{}{}, nil
	}

	return appmystre.MysBookToWire(st.MysBook), nil
}

func (h *Handler) GetMysMakeData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("onGetMysMakeData called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, pkgerrors.ErrUnauthorized
	}

	st, err := h.mysService.Load(ctx.Context, charID)
	if err != nil {
		h.logger.Error("onGetMysMakeData: load state failed",
			zap.Int64("char_id", charID),
			zap.Error(err))
		st = appmystre.DefaultState()
	}

	learnedRec := make(map[string]interface{}, len(st.LearnedRec))
	for k, v := range st.LearnedRec {
		learnedRec[k] = float64(v)
	}

	return map[string]interface{}{
		"learnedRec": learnedRec,
		"skiLvl":     float64(st.SkilLvl),
		"skiPt":      float64(st.SkiPt),
	}, nil
}

func (h *Handler) GetMysBagData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("onGetMysBagData called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, pkgerrors.ErrUnauthorized
	}

	st, err := h.mysService.Load(ctx.Context, charID)
	if err != nil {
		h.logger.Error("onGetMysBagData: load state failed",
			zap.Int64("char_id", charID),
			zap.Error(err))
		return appmystre.BagToWire(map[string]appmystre.BagSlot{}), nil
	}

	return appmystre.BagToWire(st.Bag), nil
}

func (h *Handler) GetChipBagData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("onGetChipBagData called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, pkgerrors.ErrUnauthorized
	}

	if h.runeService == nil {
		return apprune.ChipBagToWire(map[string]apprune.ChipSlot{}), nil
	}

	chipBag, err := h.runeService.GetChipBag(ctx.Context, charID)
	if err != nil {
		h.logger.Error("onGetChipBagData: load chip bag failed",
			zap.Int64("char_id", charID),
			zap.Error(err))
		return apprune.ChipBagToWire(map[string]apprune.ChipSlot{}), nil
	}

	return apprune.ChipBagToWire(chipBag), nil
}

func (h *Handler) GetMysTreBuffByKind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("getMysTreBuffByKind called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	if ctx.CharacterID == "" {
		return nil, pkgerrors.ErrUnauthorized
	}

	if len(args) != 1 {
		h.logger.Warn("getMysTreBuffByKind: wrong arg count",
			zap.Int("count", len(args)))
		return nil, pkgerrors.ErrInvalidArgs
	}

	var kind int
	switch v := args[0].(type) {
	case float64:
		kind = int(v)
	case int:
		kind = v
	case int64:
		kind = int(v)
	default:
		h.logger.Warn("getMysTreBuffByKind: non-numeric kind arg")
		return nil, pkgerrors.ErrInvalidArgs
	}
	if kind < minBuffKind || kind > maxBuffKind {
		h.logger.Warn("getMysTreBuffByKind: kind out of range",
			zap.Int("kind", kind))
		return nil, pkgerrors.ErrInvalidArgs
	}

	out := map[string]interface{}{}
	charID, okID := charIDFromCtx(ctx)
	if !okID || h.mysService == nil || h.gameData == nil {
		return out, nil
	}
	st, err := h.mysService.Load(ctx.Context, charID)
	if err != nil || st == nil {
		return out, nil
	}
	kindKey := strconv.Itoa(kind)
	bookEntries := st.MysBook[kindKey]
	if len(bookEntries) == 0 {
		return out, nil
	}
	ids := make([]int, 0, len(bookEntries))
	for _, mid := range bookEntries {
		if mid > 0 {
			ids = append(ids, mid)
		}
	}
	sort.Ints(ids)

	totalsByProp := make(map[int]float64)
	propOrder := make([]int, 0)
	for _, mid := range ids {
		tpl := h.gameData.MysGetMystre(mid)
		if tpl == nil || int(tpl.PropType) <= 0 || tpl.PropNum == 0 {
			continue
		}
		pt := int(tpl.PropType)
		if _, exists := totalsByProp[pt]; !exists {
			propOrder = append(propOrder, pt)
		}
		totalsByProp[pt] += tpl.PropNum
	}
	sort.Ints(propOrder)
	for idx, pt := range propOrder {
		out[strconv.Itoa(idx)] = map[string]interface{}{
			"t":       pt,
			"propVal": totalsByProp[pt],
		}
	}
	return out, nil
}

var mysSimpleStatKeys = map[int]string{
	1:  "hp",
	4:  "attack",
	5:  "mAttack",
	8:  "hit",
	9:  "dodge",
	11: "speed",
	13: "critical",
	31: "resiCritical",
	32: "debuffSuccRate",
	58: "resiDizzy2",
	59: "praDef",
	60: "praMagDef",
	62: "enhPhyHurtPer",
	63: "enhMagicHurtPer",
}

func (h *Handler) GetMysTreBuffSimpleData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("getMysTreBuffSimpleData called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	if ctx.CharacterID == "" {
		return nil, pkgerrors.ErrUnauthorized
	}

	out := map[string]interface{}{}
	charID, okID := charIDFromCtx(ctx)
	if !okID || h.mysService == nil || h.gameData == nil {
		return out, nil
	}
	st, err := h.mysService.Load(ctx.Context, charID)
	if err != nil || st == nil {
		return out, nil
	}
	for _, entries := range st.MysBook {
		for _, mid := range entries {
			tpl := h.gameData.MysGetMystre(mid)
			if tpl == nil || tpl.PropNum == 0 {
				continue
			}
			key, ok := mysSimpleStatKeys[int(tpl.PropType)]
			if !ok {
				continue
			}
			prev, _ := out[key].(float64)
			out[key] = prev + tpl.PropNum
		}
	}
	return out, nil
}

func SendUpdateMysTreBag(conn *rtmp.Connection, bag map[string]appmystre.BagSlot, logger *zap.Logger) {
	if conn == nil {
		return
	}
	wire := appmystre.BagToWire(bag)
	if err := conn.SendCallback("updateMysTreBag", wire); err != nil {
		if logger != nil {
			logger.Warn("updateMysTreBag: push failed", zap.Error(err))
		}
	}
}
