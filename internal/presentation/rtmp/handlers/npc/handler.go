// NPC RTMP handlers.
package npc

import (
	"context"
	"strconv"
	"sync"

	appbuff "mcgame-server/internal/application/buff"
	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appevents "mcgame-server/internal/application/events"
	appfairy "mcgame-server/internal/application/fairy"
	appfarm "mcgame-server/internal/application/farm"
	appfestival "mcgame-server/internal/application/festival"
	appgroup "mcgame-server/internal/application/group"
	appguild "mcgame-server/internal/application/guild"
	appitem "mcgame-server/internal/application/item"
	applotto "mcgame-server/internal/application/lotto"
	appmarriage "mcgame-server/internal/application/marriage"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	appscene "mcgame-server/internal/application/scene"
	appscheduleboss "mcgame-server/internal/application/scheduleboss"
	appskill "mcgame-server/internal/application/skill"
	"mcgame-server/internal/application/stagerun"
	"mcgame-server/internal/domain/auth"
	"mcgame-server/internal/gamedata"
	redisstore "mcgame-server/internal/infrastructure/persistence/redis"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type auctionListProvider interface {
	BuildMyAuctionList(ctx context.Context, sellerID int64) (map[string]interface{}, error)
}

type questNotifyPusher interface {
	PushCollectQuestNpcStates(ctx *rtmp.RPCContext, charID int64)
	PushNpcQuestStates(ctx *rtmp.RPCContext, charID int64, npcIDs []int)
}

type questStartGrantBackfiller interface {
	BackfillQuestStartItemsForNPC(ctx *rtmp.RPCContext, characterID int64, npcID int)
}

type Handler struct {
	sceneService        *appscene.Service
	charService         *appchar.Service
	combatService       *appcombat.Service
	questService        *appquest.Service
	farmService         *appfarm.Service
	sceneManager        *rtmp.SceneManager
	rtmpServer          *rtmp.Server
	presenceStore       *redisstore.SocialPresenceStore
	gameData            *gamedata.Manager
	guildService        *appguild.Service
	guildBuilding       guildBuildingBridge
	groupService        *appgroup.Service
	itemService         *appitem.Service
	petService          *apppet.Service
	skillService        *appskill.Service
	fairyService        *appfairy.Service
	marriageService     *appmarriage.Service
	lottoService        *applotto.Service
	festivalService     *appfestival.Service
	eventBus            *appevents.Bus
	scheduleBoss        *appscheduleboss.Service
	dungeonRuns         *dungeonrun.Service
	dailyUseLimiter     appitem.DailyUseLimiter
	dungeonChests       dungeonChestPayer
	quizDesk            quizDesk
	questQuiz           questQuizDesk
	spawnRunners        map[string]SpawnRunner
	towerDesk           TowerDesk
	fishingContest      FishingContest
	demonHall           DemonHall
	guildWar            GuildWar
	activityPoints      ActivityPoints
	treasureHunt        TreasureHunt
	mirage              Mirage
	achilles            Achilles
	asura               Achilles
	warSpace            WarSpace
	zombieLair          ZombieLair
	skyPark             SkyPark
	angelBlessing       AngelBlessing
	entryBuffs          *appbuff.Service
	corridorService     *stagerun.CorridorService
	stageCombat         StageCombatStarter
	changeVitals        VitalsChanger
	trialsTrainer       TrialsTrainerHandler
	accountRepo         auth.AccountRepository
	farmHarvestMu       sync.Mutex
	farmHarvests        map[uint32]*farmHarvestTask
	farmAchieveMu       sync.Mutex
	farmAchieves        map[int64]int
	fishingTaskMu       sync.Mutex
	fishingTasks        map[uint32]*fishingTask
	herbTaskMu          sync.Mutex
	herbTasks           map[uint32]*herbTask
	questNotify         questNotifyPusher
	questStartGrants    questStartGrantBackfiller
	auctionProvider     auctionListProvider
	groupStateRefresher func(ctx context.Context, groupID int64)
	logger              *zap.Logger
	callbackFn          func(conn *rtmp.Connection, method string, args ...interface{}) error
}

func NewHandler(sceneService *appscene.Service, charService *appchar.Service, questService *appquest.Service, sceneManager *rtmp.SceneManager, accountRepo auth.AccountRepository, logger *zap.Logger) *Handler {
	return &Handler{
		sceneService: sceneService,
		charService:  charService,
		questService: questService,
		sceneManager: sceneManager,
		accountRepo:  accountRepo,
		farmHarvests: make(map[uint32]*farmHarvestTask),
		farmAchieves: make(map[int64]int),
		fishingTasks: make(map[uint32]*fishingTask),
		herbTasks:    make(map[uint32]*herbTask),
		logger:       logger,
	}
}

func (h *Handler) SetGameDataManager(manager *gamedata.Manager) {
	h.gameData = manager
}

func (h *Handler) SetCombatService(combatService *appcombat.Service) {
	h.combatService = combatService
}

func (h *Handler) SetGroupService(groupService *appgroup.Service) {
	h.groupService = groupService
}

func (h *Handler) SetGroupStateRefresher(fn func(ctx context.Context, groupID int64)) {
	h.groupStateRefresher = fn
}

func (h *Handler) SetGuildService(guildService *appguild.Service) {
	h.guildService = guildService
}

func (h *Handler) SetGuildBuildingBridge(bridge guildBuildingBridge) {
	h.guildBuilding = bridge
}

func (h *Handler) SetItemService(itemService *appitem.Service) {
	h.itemService = itemService
}

func (h *Handler) SetDailyUseLimiter(limiter appitem.DailyUseLimiter) {
	h.dailyUseLimiter = limiter
}

func (h *Handler) SetQuestNotifyHelper(helper questNotifyPusher) {
	h.questNotify = helper
}

func (h *Handler) SetQuestStartGrantBackfiller(backfiller questStartGrantBackfiller) {
	h.questStartGrants = backfiller
}

func (h *Handler) SetAuctionProvider(provider auctionListProvider) {
	h.auctionProvider = provider
}

func (h *Handler) buildMyAuctionList(ctx *rtmp.RPCContext) map[string]interface{} {
	if h.auctionProvider == nil || ctx == nil || ctx.CharacterID == "" {
		return map[string]interface{}{}
	}
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return map[string]interface{}{}
	}
	list, err := h.auctionProvider.BuildMyAuctionList(ctx.Context, charID)
	if err != nil || list == nil {
		if err != nil {
			h.logger.Warn("Failed to load seller auction list", zap.Int64("char_id", charID), zap.Error(err))
		}
		return map[string]interface{}{}
	}
	return list
}

func (h *Handler) sendCallback(conn *rtmp.Connection, method string, args ...interface{}) error {
	if h.callbackFn != nil {
		return h.callbackFn(conn, method, args...)
	}
	return conn.SendCallback(method, args...)
}

func (h *Handler) SetLottoService(lottoService *applotto.Service) {
	h.lottoService = lottoService
}

func (h *Handler) SetFestivalService(festivalService *appfestival.Service) {
	h.festivalService = festivalService
}

func (h *Handler) SetEventBus(bus *appevents.Bus) {
	h.eventBus = bus
}

func (h *Handler) SetScheduleBossService(svc *appscheduleboss.Service) {
	h.scheduleBoss = svc
}

func (h *Handler) SetPetService(petService *apppet.Service) {
	h.petService = petService
}

func (h *Handler) SetSkillService(skillService *appskill.Service) {
	h.skillService = skillService
}

func (h *Handler) SetFarmService(farmService *appfarm.Service) {
	h.farmService = farmService
}

func (h *Handler) SetFairyService(fairyService *appfairy.Service) {
	h.fairyService = fairyService
}

func (h *Handler) SetMarriageService(marriageService *appmarriage.Service) {
	h.marriageService = marriageService
}

func (h *Handler) SetRTMPServer(rtmpServer *rtmp.Server) {
	h.rtmpServer = rtmpServer
}

func (h *Handler) SetPresenceStore(store *redisstore.SocialPresenceStore) {
	h.presenceStore = store
}

func (h *Handler) sendSceneResetCallbacks(conn *rtmp.Connection) error {
	if err := conn.SendCallback("onCreateNpcs", map[string]interface{}{}); err != nil {
		return err
	}
	return conn.SendCallback("onCreateBoss", map[string]interface{}{})
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("clickNpc", h.ClickNpc)
	dispatcher.Register("npcScript", h.NpcScript)
	dispatcher.Register("npcFuncClick", h.NpcFuncClick)
	dispatcher.Register("npcFuncOther", h.NpcFuncOther)
	dispatcher.Register("doDoubleHarvest", h.DoDoubleHarvest)
	dispatcher.Register("ripenImmediately", h.RipenImmediately)
	dispatcher.Register("uproot", h.Uproot)
	dispatcher.Register("onProductReady", h.OnProductReady)
	dispatcher.Register("onProductCancel", h.OnProductCancel)
	dispatcher.Register("queryFishPool", h.QueryFishPool)
	dispatcher.Register("queryHerb", h.QueryHerb)
	dispatcher.Register("queryGather", h.QueryGather)
	dispatcher.Register("quitGatheringClinet", h.QuitGatheringClinet)
}
