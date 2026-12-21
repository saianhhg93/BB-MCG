// RTMP handlers package and dispatcher registration for Wing & Feather RPCs.
package wing

import (
	"fmt"
	"strconv"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appwing "mcgame-server/internal/application/wing"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type Handler struct {
	wingService  *appwing.Service
	sceneManager *rtmp.SceneManager
	charService  *appchar.Service
	itemService  *appitem.Service
	log          *zap.Logger
}

func (h *Handler) SetStatRefreshDeps(charService *appchar.Service, itemService *appitem.Service) {
	h.charService = charService
	h.itemService = itemService
}

func (h *Handler) pushWingStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.charService == nil || h.itemService == nil || charID <= 0 {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	h.itemService.ApplyCharacterElementState(ctx.Context, char)
	h.itemService.ApplyCharacterMakerSetState(ctx.Context, char)
	bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, char.ID)
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	props := h.charService.BuildViewPropertiesWithEquipment(char, bonuses)
	_ = ctx.Connection.SendCallback("onInitViewProp", props)
}

func NewHandler(wingService *appwing.Service, sceneManager *rtmp.SceneManager, log *zap.Logger) *Handler {
	if log == nil {
		log = zap.NewNop()
	}
	return &Handler{
		wingService:  wingService,
		sceneManager: sceneManager,
		log:          log,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	if dispatcher == nil {
		return
	}
	dispatcher.Register("wingJoin", h.WingJoin)
	dispatcher.Register("wingSeniorJoin", h.WingSeniorJoin)
	dispatcher.Register("changeWingPrefix", h.ChangeWingPrefix)
	dispatcher.Register("sureChangeWingPrefix", h.SureChangeWingPrefix)
	dispatcher.Register("changeWingBind", h.ChangeWingBind)
	dispatcher.Register("sureChangeWingBind", h.SureChangeWingBind)
	dispatcher.Register("addWingHole", h.AddWingHole)
	dispatcher.Register("addWingStar", h.AddWingStar)
	dispatcher.Register("featherUpdate", h.FeatherUpdate)
	dispatcher.Register("getFeatherData", h.GetFeatherData)
	dispatcher.Register("addWingFeather", h.AddWingFeather)
	dispatcher.Register("featherDel", h.FeatherDel)
	dispatcher.Register("featherMix", h.FeatherMix)
	dispatcher.Register("showNewWingPro", h.ShowNewWingPro)
	dispatcher.Register("newWingAdvanced", h.NewWingAdvanced)
	dispatcher.Register("changeWingRes", h.ChangeWingRes)
	dispatcher.Register("changeWingColor", h.ChangeWingColor)
	dispatcher.Register("changeRMBWingColor", h.ChangeRMBWingColor)
	dispatcher.Register("onSureChangeWingColor", h.OnSureChangeWingColor)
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

func emitSilverUPP(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if ctx == nil || ctx.Connection == nil || char == nil {
		return
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"moneyBind": char.MoneyBind,
		"money":     char.Money,
	})
}

func (h *Handler) broadcastWingOn(ctx *rtmp.RPCContext, charID, resCode int64) {
	if ctx == nil || ctx.Connection == nil || resCode <= 0 {
		return
	}
	payload := map[string]interface{}{
		"cid":     charID,
		"resCode": resCode,
	}
	_ = ctx.Connection.SendCallback("onWingOn", payload)
	if h.sceneManager == nil {
		return
	}
	roomID, _ := ctx.Connection.GetSceneInfo()
	if roomID > 0 {
		h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, "onWingOn", payload)
	}
}

func toInt64Arg(raw interface{}) (int64, bool) {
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

func toIntArg(raw interface{}) (int, bool) {
	n, ok := toInt64Arg(raw)
	return int(n), ok
}

func toBoolArg(raw interface{}) bool {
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

func toStringArg(raw interface{}) string {
	if raw == nil {
		return ""
	}
	if s, ok := raw.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", raw)
}

func parseIDListArg(raw interface{}) []int64 {
	var out []int64
	switch v := raw.(type) {
	case []interface{}:
		for _, item := range v {
			if n, ok := toInt64Arg(item); ok && n > 0 {
				out = append(out, n)
			}
		}
	case map[string]interface{}:
		for _, item := range v {
			if n, ok := toInt64Arg(item); ok && n > 0 {
				out = append(out, n)
			}
		}
	}
	return out
}

func parseSlotRefMap(raw interface{}) appwing.FeatherSlotRef {
	m, ok := raw.(map[string]interface{})
	if !ok || m == nil {
		return appwing.FeatherSlotRef{}
	}
	idx, _ := toInt64Arg(m["idx"])
	return appwing.FeatherSlotRef{
		Idx:  idx,
		Flag: toBoolArg(m["flag"]),
	}
}
