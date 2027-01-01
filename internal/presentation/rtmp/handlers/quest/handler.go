package quest

import (
	"mcgame-server/internal/application/autodungeon"
	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appevents "mcgame-server/internal/application/events"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	questService     *appquest.Service
	autoTaskSweep    *appquest.AutoTaskSweepService
	autoDungeon      *autodungeon.Service
	dungeonRuns      *dungeonrun.Service
	charService      *appchar.Service
	itemService      *appitem.Service
	petService       *apppet.Service
	gameDataManager  *gamedata.Manager
	questNotify      *QuestNotifyHelper
	eventBus         *appevents.Bus
	rtmpServer       *rtmp.Server
	onQuestAbandoned func(charID int64, questID int)
	logger           *zap.Logger
}

func NewHandler(questService *appquest.Service, logger *zap.Logger) *Handler {
	return &Handler{questService: questService, logger: logger}
}

func (h *Handler) SetCharacterService(charService *appchar.Service) {
	h.charService = charService
}

func (h *Handler) SetItemService(itemService *appitem.Service) {
	h.itemService = itemService
}

func (h *Handler) SetPetService(petService *apppet.Service) {
	h.petService = petService
}

func (h *Handler) SetGameDataManager(manager *gamedata.Manager) {
	h.gameDataManager = manager
}

func (h *Handler) SetQuestNotifyHelper(qnh *QuestNotifyHelper) {
	h.questNotify = qnh
}

func (h *Handler) SetEventBus(bus *appevents.Bus) {
	h.eventBus = bus
}

func (h *Handler) SetRTMPServer(server *rtmp.Server) {
	h.rtmpServer = server
}

func (h *Handler) SetAutoTaskSweepService(svc *appquest.AutoTaskSweepService) {
	h.autoTaskSweep = svc
}

func (h *Handler) SetOnQuestAbandoned(fn func(charID int64, questID int)) {
	h.onQuestAbandoned = fn
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("initQuestManager", h.InitQuestManager)
	dispatcher.Register("takeQuest", h.TakeQuest)
	dispatcher.Register("takeBuildQuest", h.TakeBuildQuest)
	dispatcher.Register("finishQuest", h.FinishQuest)
	dispatcher.Register("getLoopQuestStartTime", h.GetLoopQuestStartTime)
	dispatcher.Register("canQuest", h.CanQuest)
	dispatcher.Register("initCB", h.InitCB)
	dispatcher.Register("initCBByItem", h.InitCBByItem)
	dispatcher.Register("takeCBQuest", h.TakeCBQuest)
	dispatcher.Register("cancelQuest", h.CancelQuest)
	dispatcher.Register("takeLoop", h.TakeLoop)
	dispatcher.Register("cancelLoop", h.CancelLoop)
	dispatcher.Register("loopRepaire", h.LoopRepaire)
	dispatcher.Register("getAutoTaskData", h.GetAutoTaskData)
	dispatcher.Register("autoTaskStart", h.AutoTaskStart)
	dispatcher.Register("autoTaskCancel", h.AutoTaskCancel)
	dispatcher.Register("autoTaskComplete", h.AutoTaskComplete)
	dispatcher.Register("autoTaskCompleteByGold", h.AutoTaskCompleteByGold)
	dispatcher.Register("autoTaskGetAward", h.AutoTaskGetAward)
	dispatcher.Register("initTaskSweepPanelByClient", h.InitTaskSweepPanelByClient)
	dispatcher.Register("getTaskBattleTime", h.GetTaskBattleTime)
	dispatcher.Register("taskSweepSure", h.TaskSweepSure)
	dispatcher.Register("taskSweepCancel", h.TaskSweepCancel)
	dispatcher.Register("taskSweepEnd", h.TaskSweepEnd)
	dispatcher.Register("taskSweepLeftTimeCheck", h.TaskSweepLeftTimeCheck)
	dispatcher.Register("taskFinishByGold", h.TaskFinishByGold)
}
