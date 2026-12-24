// Open-sourced by BaoLT

// Stone Seal (Ấn Thạch DURRAS) RPC handler. All methods reply via the inline
// Responder result, not a CallBack push: stoneSealGetData -> {data,watch,equip,slot};
// the six mutators -> {flag:bool, data:<stone map>}. The server-initiated
// stoneSealOnEquipChange push (equip loadout change) is out of scope here.
package stoneseal

import (
	"context"
	"strconv"

	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type characterLoader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type gemSource interface {
	Gems(ctx context.Context, charID int64) (map[string]interface{}, error)
}

type Handler struct {
	service     *appstoneseal.Service
	itemService rtmputils.StatRefreshService
	bags        rtmputils.TempBagSource
	gems        gemSource
	chars       characterLoader
	logger      *zap.Logger
}

func NewHandler(service *appstoneseal.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{service: service, logger: logger}
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) SetBagSource(source rtmputils.TempBagSource) {
	h.bags = source
}

func (h *Handler) SetGemSource(source gemSource) {
	h.gems = source
}

func (h *Handler) itemDTO(it *domainitem.Item) map[string]interface{} {
	if h.bags != nil {
		return h.bags.BuildClientItemDTO(it)
	}
	return it.ToDTO()
}

func (h *Handler) SetCharacterService(loader characterLoader) {
	h.chars = loader
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("stoneSealGetData", h.GetData)
	d.Register("stoneSealSetStone", h.SetStone)
	d.Register("stoneSealRemoveStone", h.RemoveStone)
	d.Register("stoneSealRemoveAllStone", h.RemoveAllStone)
	d.Register("stoneSealSwapStone", h.SwapStone)
	d.Register("stoneSealBore", h.Bore)
	d.Register("stoneSealSuccinct", h.Succinct)
}

func okResp(data map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"flag": true, "data": data}
}

func failResp() map[string]interface{} {
	return map[string]interface{}{"flag": false}
}

func getDataResp(data map[string]interface{}) map[string]interface{} {
	if data == nil {
		data = map[string]interface{}{}
	}
	return map[string]interface{}{
		"data":  data,
		"watch": false,
		"equip": nil,
		"slot":  nil,
	}
}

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

func intArg(args []interface{}, idx int) (int, bool) {
	if idx < 0 || idx >= len(args) {
		return 0, false
	}
	switch v := args[idx].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func int64Arg(args []interface{}, idx int) (int64, bool) {
	if idx < 0 || idx >= len(args) {
		return 0, false
	}
	switch v := args[idx].(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func boolArg(args []interface{}, idx int) bool {
	if idx < 0 || idx >= len(args) {
		return false
	}
	switch v := args[idx].(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case string:
		return v == "true" || v == "1"
	}
	return false
}
