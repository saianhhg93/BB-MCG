// RTMP handlers for Skill Gems initialization, socketing, and removal.
package skillgem

import (
	"fmt"
	"strconv"

	appskillgem "mcgame-server/internal/application/skillgem"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	service *appskillgem.Service
	log     *zap.Logger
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
	res, slotUpdate, opErr := h.service.SetWithSlotUpdate(ctx.Context, charID, int(equipSid64), rowID, isTempBag)
	if opErr != nil {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	if slotUpdate != nil && !slotUpdate.IsTempBag {
		if slotUpdate.Deleted {
			_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(slotUpdate.ItemID), slotUpdate.SlotSID)
		} else {
			_ = ctx.Connection.SendCallback("onUpChaSlotStackNum", float64(slotUpdate.ItemID), float64(slotUpdate.RemainingStack), slotUpdate.SlotSID)
		}
	}
	return res, nil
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
	res, opErr := h.service.Remove(ctx.Context, charID, int(equipSid64))
	if opErr != nil {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	return res, nil
}
