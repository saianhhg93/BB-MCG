// RTMP handlers for Skill Gems initialization, socketing, and removal.
package skillgem

import (
	"errors"
	"fmt"
	"strconv"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appskillgem "mcgame-server/internal/application/skillgem"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type Handler struct {
	service *appskillgem.Service
	chars   *appchar.Service
	items   *appitem.Service
	log     *zap.Logger
}

func (h *Handler) SetPushDeps(chars *appchar.Service, items *appitem.Service) {
	h.chars = chars
	h.items = items
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.items == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.items, char)
	rtmputils.SendInitViewProp(ctx, h.items, char)
}

func (h *Handler) finish(ctx *rtmp.RPCContext, charID int64, response map[string]interface{}, ledger *appitem.Ledger, err error) map[string]interface{} {
	if ledger != nil {
		dto := (*domainitem.Item).ToDTO
		if h.items != nil {
			dto = h.items.BuildClientItemDTO
		}
		changes := rtmputils.SendLedger(ctx.Connection, ledger, dto)
		if changes.TempBag && h.chars != nil && h.items != nil {
			if char, loadErr := h.chars.GetByID(ctx.Context, charID); loadErr == nil {
				rtmputils.SendTempBag(ctx, h.items, char)
			}
		}
	}
	if err != nil {
		h.log.Warn("skill gem operation failed", zap.Int64("char_id", charID), zap.Error(err))
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Túi đồ không đủ chỗ trống!")
		}
		return map[string]interface{}{"flag": false, "type": 1}
	}
	if flag, _ := response["flag"].(bool); flag {
		h.pushStatRefresh(ctx, charID)
	}
	return response
}

func NewHandler(service *appskillgem.Service, log *zap.Logger) *Handler {
	if log == nil {
		log = zap.NewNop()
	}
	return &Handler{
		service: service,
		log:     log,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	if dispatcher == nil {
		return
	}
	dispatcher.Register("skillGemInit", h.SkillGemInit)
	dispatcher.Register("skillGemSet", h.SkillGemSet)
	dispatcher.Register("skillGemRemove", h.SkillGemRemove)
}

func currentCharID(ctx *rtmp.RPCContext) (int64, error) {
	if ctx == nil || ctx.Connection == nil {
		return 0, fmt.Errorf("missing connection")
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return 0, fmt.Errorf("no active character")
	}
	return charID, nil
}

func parseInt64Arg(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func parseBoolArg(raw interface{}) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v == "true" || v == "1"
	default:
		return false
	}
}

func (h *Handler) SkillGemInit(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil {
		return map[string]interface{}{"books": []appskillgem.BookEntry{}, "gems": map[string]interface{}{}}, nil
	}
	res, opErr := h.service.Init(ctx.Context, charID)
	if opErr != nil {
		return map[string]interface{}{"books": []appskillgem.BookEntry{}, "gems": map[string]interface{}{}}, nil
	}
	return res, nil
}

func (h *Handler) SkillGemSet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	equipSid64, ok1 := parseInt64Arg(args[0])
	rowID, ok2 := parseInt64Arg(args[1])
	if !ok1 || !ok2 {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	isTempBag := false
	if len(args) >= 3 {
		isTempBag = parseBoolArg(args[2])
	}
	res, ledger, opErr := h.service.Set(ctx.Context, charID, int(equipSid64), rowID, isTempBag)
	return h.finish(ctx, charID, res, ledger, opErr), nil
}

func (h *Handler) SkillGemRemove(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	equipSid64, ok := parseInt64Arg(args[0])
	if !ok {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	res, ledger, opErr := h.service.Remove(ctx.Context, charID, int(equipSid64))
	return h.finish(ctx, charID, res, ledger, opErr), nil
}
