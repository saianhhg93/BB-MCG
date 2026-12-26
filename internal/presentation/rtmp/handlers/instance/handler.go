// Instance RTMP handlers covering Dota, Trials, Nine Floor, HMT/Adv, Watch, and DXD (18 RPCs).
// Trials handlers live in trials.go, HMT rooms in hmt.go, scene transport in scene_transport.go.
// Clients have no onChangeScene callback, so map changes use onSceneEnter (FIX_26).
package instance

import (
	"context"

	appinstance "mcgame-server/internal/application/instance"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

type DailyTaskRecorder interface {
	RecordTask(ctx context.Context, charID int64, taskID string, countDelta int) error
}

type WatchStarter func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error)

type Handler struct {
	service          *appinstance.Service
	charRepo         domainchar.Repository
	sceneManager     *rtmp.SceneManager
	watchStarter     WatchStarter
	transporter      SceneTransporter
	dailyActRecorder DailyTaskRecorder
}

func (h *Handler) SetDailyActRecorder(r DailyTaskRecorder) {
	h.dailyActRecorder = r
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
	dispatcher.Register("dotaGetPanelData", h.DotaGetPanelData)
	dispatcher.Register("dotaGetRankAward", h.DotaGetRankAward)
	dispatcher.Register("dotaGetWinAward", h.DotaGetWinAward)
	dispatcher.Register("dotaGetLossAward", h.DotaGetLossAward)
	dispatcher.Register("trialsStart", h.TrialsStart)
	dispatcher.Register("trialsPanelInit", h.TrialsPanelInit)
	dispatcher.Register("trialsOut", h.TrialsOut)
	dispatcher.Register("trialsAwardTake", h.TrialsAwardTake)
	dispatcher.Register("trialsFirstKillAwardTake", h.TrialsFirstKillAwardTake)
	dispatcher.Register("trialsTimerAward", h.TrialsTimerAward)
	dispatcher.Register("attachThisFloorBoss", h.AttachThisFloorBoss)
	dispatcher.Register("getNineBossAward", h.GetNineBossAward)
	dispatcher.Register("endHMTXLRoom", h.EndHMTXLRoom)
	dispatcher.Register("getHMTXLSData", h.GetHMTXLSData)
	dispatcher.Register("enterPubRoom", h.EnterPubRoom)
	dispatcher.Register("getHMTAward", h.GetHMTAward)
	dispatcher.Register("enterAdvRoom", h.EnterAdvRoom)
	dispatcher.Register("onResetHMTProgress", h.OnResetHMTProgress)
	dispatcher.Register("startWatch", h.StartWatch)
	dispatcher.Register("dxdRegister", h.DXDRegister)
	dispatcher.Register("dxdGetIn", h.DXDGetIn)
	dispatcher.Register("initNineFloorPanel", h.InitNineFloorPanel)
}

func (h *Handler) DotaGotoMap(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	if !appinstance.DotaOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	ok, dotaData, panelData := h.service.DotaGotoMap(ctx.Context, charID)
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần cấp độ 80 trở lên để vào Chiến Trường Dota.")
		return nil, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	h.transportTo(ctx, charID, oldMap, appinstance.DotaMapID, 1200, 900)
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, charID, "43", 1)
	}
	_ = ctx.Connection.SendCallback("onGetDotaData", dotaData)
	_ = ctx.Connection.SendCallback("onDataGetPanelData", panelData)
	return nil, nil
}

func (h *Handler) DotaPlayerVSNPC(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	if !appinstance.DotaOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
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

func (h *Handler) InitNineFloorPanel(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"f": 0, "df": map[string]interface{}{"1": 0, "2": "", "3": appinstance.NineFloorDailyMax}}, nil
	}
	return h.service.InitNineFloorPanel(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) AttachThisFloorBoss(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	if !appinstance.NineFloorOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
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
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, ctx.Connection.GetCharacterID(), "38", 1)
	}
	_ = topFloor
	return nil, nil
}

func (h *Handler) GetNineBossAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"f": 0, "df": map[string]interface{}{"1": 0, "2": "", "3": appinstance.NineFloorDailyMax}}, nil
	}
	if !appinstance.NineFloorOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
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

func (h *Handler) DXDGetIn(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	ok, msg := h.service.EnterDXD(ctx.Context, charID)
	if !ok {
		if msg != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		}
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	h.transportTo(ctx, charID, oldMap, appinstance.DXDMapID, appinstance.DXDEnterX, appinstance.DXDEnterY)
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, charID, "43", 1)
	}
	return true, nil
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
