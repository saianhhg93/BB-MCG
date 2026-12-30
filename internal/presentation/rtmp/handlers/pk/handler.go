package pk

import (
	appbattle "mcgame-server/internal/application/battle"
	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	apppk "mcgame-server/internal/application/pk"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type Handler struct {
	service       *apppk.Service
	roomService   *apppk.RoomService
	rtmpServer    *rtmp.Server
	sceneManager  *rtmp.SceneManager
	settingsRepo  domainchar.InterfaceSettingsRepository
	combatService *appcombat.Service
	charService   *appchar.Service
	battleService *appbattle.Service
	replayFn      ReplayProvider
	fieldWar      FieldWar
	achilles      Achilles
	asura         FieldWar
	transporter   rtmputils.SceneTransporter
	openPK        func() bool
	logger        *zap.Logger
}

func NewHandler(service *apppk.Service, rtmpServer *rtmp.Server, logger *zap.Logger) *Handler {
	return &Handler{
		service:    service,
		rtmpServer: rtmpServer,
		logger:     logger,
	}
}

func (h *Handler) SetInterfaceSettingsRepository(repo domainchar.InterfaceSettingsRepository) {
	h.settingsRepo = repo
}

func (h *Handler) SetCombatService(service *appcombat.Service) {
	h.combatService = service
}

func (h *Handler) SetCharacterService(service *appchar.Service) {
	h.charService = service
}

func (h *Handler) SetOpenPKSwitch(enabled func() bool) {
	h.openPK = enabled
}

func (h *Handler) openPKClosed(ctx *rtmp.RPCContext) bool {
	if h.openPK == nil || h.openPK() {
		return false
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onMidNote", "PK tự do đang tạm đóng.")
	}
	return true
}

func (h *Handler) SetBattleService(service *appbattle.Service) {
	h.battleService = service
}

func (h *Handler) SetSceneTransporter(t rtmputils.SceneTransporter) {
	h.transporter = t
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("PVPStartClient", h.PVPStartClient)
	dispatcher.Register("pkInvite", h.PKInvite)
	dispatcher.Register("pkInviteResp", h.PKInviteResp)
	dispatcher.Register("pkReady", h.PKReady)
	dispatcher.Register("pkAction", h.PKAction)
	dispatcher.Register("pkSurrender", h.PKSurrender)
	dispatcher.Register("pkLeave", h.PKLeave)
	dispatcher.Register("initPVPRoom", h.InitPVPRoom)
	dispatcher.Register("createPVPRoom", h.CreatePVPRoom)
	dispatcher.Register("leavePVPRoom", h.LeavePVPRoom)
	dispatcher.Register("leftPVPGroup", h.LeftPVPGroup)
	dispatcher.Register("addPVPGroup", h.AddPVPGroup)
	dispatcher.Register("PVPKickByLeader", h.PVPKickByLeader)
	dispatcher.Register("readyOrStartPVP", h.ReadyOrStartPVP)
	dispatcher.Register("quickEnterRoom", h.QuickEnterRoom)
	dispatcher.Register("updatePVPGroupLimit", h.UpdatePVPGroupLimit)
	dispatcher.Register("updatePVPGroupPass", h.UpdatePVPGroupPass)
	dispatcher.Register("getLastPVPRank", h.GetLastPVPRank)
	dispatcher.Register("getCrossBattleRank", h.GetCrossBattleRank)
	dispatcher.Register("assassinate", h.Assassinate)
	dispatcher.Register("applyReplayInfoByBid", h.ApplyReplayInfoByBid)
	dispatcher.Register("checkPVPLine", h.CheckPVPLine)
}
