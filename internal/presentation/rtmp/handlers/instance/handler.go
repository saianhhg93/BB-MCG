// Instance RTMP handlers covering Dota, Trials, Nine Floor, HMT/Adv, Watch, and DXD (15 RPCs).
package instance

import (
	appinstance "mcgame-server/internal/application/instance"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

type WatchStarter func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error)

type Handler struct {
	service      *appinstance.Service
	charRepo     domainchar.Repository
	sceneManager *rtmp.SceneManager
	watchStarter WatchStarter
}

func NewHandler(service *appinstance.Service, charRepo domainchar.Repository, sceneManager *rtmp.SceneManager, watchStarter WatchStarter) *Handler {
	return &Handler{
		service:      service,
		charRepo:     charRepo,
		sceneManager: sceneManager,
		watchStarter: watchStarter,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("dotaGotoMap", h.DotaGotoMap)
	dispatcher.Register("dotaPlayerVSNPC", h.DotaPlayerVSNPC)
	dispatcher.Register("trialsStart", h.TrialsStart)
	dispatcher.Register("trialsOut", h.TrialsOut)
	dispatcher.Register("trialsAwardTake", h.TrialsAwardTake)
	dispatcher.Register("trialsFirstKillAwardTake", h.TrialsFirstKillAwardTake)
	dispatcher.Register("trialsTimerAward", h.TrialsTimerAward)
	dispatcher.Register("attachThisFloorBoss", h.AttachThisFloorBoss)
	dispatcher.Register("getNineBossAward", h.GetNineBossAward)
	dispatcher.Register("endHMTXLRoom", h.EndHMTXLRoom)
	dispatcher.Register("getHMTAward", h.GetHMTAward)
	dispatcher.Register("enterAdvRoom", h.EnterAdvRoom)
	dispatcher.Register("onResetHMTProgress", h.OnResetHMTProgress)
	dispatcher.Register("startWatch", h.StartWatch)
	dispatcher.Register("dxdRegister", h.DXDRegister)
}

func (h *Handler) DotaGotoMap(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	ok, dotaData, panelData := h.service.DotaGotoMap(ctx.Context, charID)
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần cấp độ 80 trở lên để vào Chiến Trường Dota.")
		return nil, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appinstance.DotaMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appinstance.DotaMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appinstance.DotaMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appinstance.DotaMapID, "posX": 1200, "posY": 900})
	_ = ctx.Connection.SendCallback("onGetDotaData", dotaData)
	_ = ctx.Connection.SendCallback("onDataGetPanelData", panelData)
	return nil, nil
}

func (h *Handler) DotaPlayerVSNPC(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	idx, ok := parseInstInt(args[0])
	if !ok || idx <= 0 {
		return nil, nil
	}
	npcEnd, syncData, dealt := h.service.DotaAttackNPC(ctx.Context, ctx.Connection.GetCharacterID(), idx)
	if dealt {
		_ = ctx.Connection.SendCallback("onDotaNpcBattleWithPlayerEnd", npcEnd)
		_ = ctx.Connection.SendCallback("onDotaSynchroData", syncData)
	}
	return nil, nil
}

func (h *Handler) TrialsStart(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return false, nil
	}
	floor, ok := parseInstInt(args[0])
	if !ok {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	targetMap, patch, hud, started := h.service.TrialsStart(ctx.Context, charID, floor)
	if !started {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ điều kiện mở tầng Thí Luyện này.")
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != targetMap {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, targetMap, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(targetMap, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": targetMap, "posX": 500, "posY": 500})
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", patch)
	_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", hud)
	return true, nil
}

func (h *Handler) TrialsOut(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.service.TrialsOut(ctx.Context, charID)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appinstance.SafeReturnMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appinstance.SafeReturnMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appinstance.SafeReturnMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appinstance.SafeReturnMapID, "posX": appinstance.SafeReturnX, "posY": appinstance.SafeReturnY})
	return true, nil
}

func (h *Handler) TrialsAwardTake(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	weekKey, ok := h.service.TrialsAwardTake(ctx.Context, ctx.Connection.GetCharacterID())
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn đã nhận thưởng tuần Thí Luyện này rồi.")
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", map[string]interface{}{"at": weekKey})
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã nhận phần thưởng tuần Thí Luyện.")
	return true, nil
}

func (h *Handler) TrialsFirstKillAwardTake(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return false, nil
	}
	floor, ok := parseInstInt(args[0])
	if !ok {
		return false, nil
	}
	patch, granted := h.service.TrialsFirstKillAwardTake(ctx.Context, ctx.Connection.GetCharacterID(), floor)
	if !granted {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Chưa đủ điều kiện nhận thưởng vượt tầng lần đầu.")
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", patch)
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã nhận thưởng qua ải lần đầu.")
	return true, nil
}

func (h *Handler) TrialsTimerAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	return h.service.TrialsTimerAward(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) AttachThisFloorBoss(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	floor, ok := parseInstInt(args[0])
	if !ok {
		return nil, nil
	}
	topFloor, cleared := h.service.AttachNineFloorBoss(ctx.Context, ctx.Connection.GetCharacterID(), floor)
	if !cleared {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần cấp 130 trở lên và mở khóa tầng trước đó.")
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Khiêu chiến Boss Cửu Tầng thành công.")
	_ = topFloor
	return nil, nil
}

func (h *Handler) GetNineBossAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"f": 0, "df": map[string]interface{}{"1": 0, "2": "", "3": appinstance.NineFloorDailyMax}}, nil
	}
	floorID, awardType := 9, 2
	if len(args) >= 1 {
		if v, ok := parseInstInt(args[0]); ok {
			floorID = v
		}
	}
	if len(args) >= 2 {
		if v, ok := parseInstInt(args[1]); ok {
			awardType = v
		}
	}
	char, payload, ok := h.service.GetNineBossAward(ctx.Context, ctx.Connection.GetCharacterID(), floorID, awardType)
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ điều kiện hoặc đã hết lượt nhận thưởng Cửu Tầng.")
	} else if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold, "moneyBind": char.MoneyBind})
	}
	return payload, nil
}

func (h *Handler) EndHMTXLRoom(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || h.charRepo == nil {
		return nil, nil
	}
	roomType := 1
	if len(args) >= 1 {
		if v, ok := parseInstInt(args[0]); ok {
			roomType = v
		}
	}
	char, _ := h.charRepo.FindByID(ctx.Context, ctx.Connection.GetCharacterID())
	payload := h.service.EndHMTRoom(ctx.Context, char, roomType)
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	_ = ctx.Connection.SendCallback("onHMTXLSMSG", "Đã kết thúc phiên tu luyện Ảo Ma Tháp.")
	return nil, nil
}

func (h *Handler) GetHMTAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	char, payload, ok := h.service.ClaimHMTAward(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"exp": char.CumulativeExpCapped(), "moneyBind": char.MoneyBind})
		_ = ctx.Connection.SendCallback("onHMTXLSMSG", "Đã nhận phần thưởng tu luyện Ảo Ma Tháp.")
	}
	return nil, nil
}

func (h *Handler) EnterAdvRoom(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	seatNum, ok := parseInstInt(args[0])
	if !ok {
		return nil, nil
	}
	char, payload, msg := h.service.EnterHMTAdvRoom(ctx.Context, ctx.Connection.GetCharacterID(), seatNum)
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"chival": char.Chivalry})
	}
	if msg != "" {
		_ = ctx.Connection.SendCallback("onHMTXLSMSG", msg)
	}
	return nil, nil
}

func (h *Handler) OnResetHMTProgress(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	_, ok := h.service.ResetHMTProgress(ctx.Context, ctx.Connection.GetCharacterID())
	if ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã đặt lại tiến độ Ảo Ma Tháp.")
	}
	return nil, nil
}

func (h *Handler) StartWatch(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.watchStarter != nil {
		return h.watchStarter(ctx, args)
	}
	return nil, nil
}

func (h *Handler) DXDRegister(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	accept := false
	if len(args) >= 2 {
		if b, ok := args[1].(bool); ok {
			accept = b
		}
	}
	if !accept {
		return nil, nil
	}
	char, ok, msg := h.service.RegisterDXD(ctx.Context, ctx.Connection.GetCharacterID(), true)
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "money": char.Money})
		_ = ctx.Connection.SendCallback("onStartDXDRegister", map[string]interface{}{"canRegister": false})
	}
	if msg != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
	}
	return nil, nil
}

func parseInstInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}
