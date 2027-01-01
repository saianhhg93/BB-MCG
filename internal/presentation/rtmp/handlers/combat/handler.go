// Combat RTMP handlers.
package combat

import (
	"context"

	appbattle "mcgame-server/internal/application/battle"
	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appevents "mcgame-server/internal/application/events"
	appgiftcode "mcgame-server/internal/application/giftcode"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	appscene "mcgame-server/internal/application/scene"
	appskill "mcgame-server/internal/application/skill"
	appstarinstance "mcgame-server/internal/application/starinstance"
	"mcgame-server/internal/domain/auth"
	domainbuff "mcgame-server/internal/domain/buff"
	combatdomain "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	configstore "mcgame-server/internal/infrastructure/config/store"
	"mcgame-server/internal/infrastructure/rtmp"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"

	"go.uber.org/zap"
)

type buffLister interface {
	ListActive(ctx context.Context, characterID int64) ([]*domainbuff.Buff, error)
}

type Handler struct {
	stagePlayEnd        StagePlayEndHook
	postBattleClear     func(ctx context.Context, charID int64)
	combatService       *appcombat.Service
	sceneService        *appscene.Service
	charService         *appchar.Service
	battleService       *appbattle.Service
	groupService        *appgroup.Service
	questService        *appquest.Service
	skillService        *appskill.Service
	artifactSkills      ArtifactSkillSyncer
	itemService         *appitem.Service
	petService          *apppet.Service
	buffService         buffLister
	starInstanceService *appstarinstance.Service
	skillAdapter        combatdomain.SkillGetter
	skillOwnership      skillOwnershipChecker
	sceneManager        *rtmp.SceneManager
	rtmpServer          *rtmp.Server
	gameData            *gamedata.Manager
	configStore         *configstore.Store
	questNotify         *questhandler.QuestNotifyHelper
	accountRepo         auth.AccountRepository
	featureRepo         domainfeature.Repository
	giftCodeService     *appgiftcode.Service
	battleInfoLookup    func(string) (*combatdomain.Battle, error)
	eventBus            *appevents.Bus
	logger              *zap.Logger
}

func NewHandler(combatService *appcombat.Service, sceneService *appscene.Service, charService *appchar.Service, battleService *appbattle.Service, questService *appquest.Service, sceneManager *rtmp.SceneManager, accountRepo auth.AccountRepository, logger *zap.Logger) *Handler {
	return &Handler{
		combatService: combatService,
		sceneService:  sceneService,
		charService:   charService,
		battleService: battleService,
		questService:  questService,
		sceneManager:  sceneManager,
		accountRepo:   accountRepo,
		logger:        logger,
	}
}

func (h *Handler) SetQuestNotifyHelper(qnh *questhandler.QuestNotifyHelper) {
	h.questNotify = qnh
}

func (h *Handler) SetSkillService(skillService *appskill.Service) {
	h.skillService = skillService
	h.skillOwnership = skillService
}

func (h *Handler) SetGameDataManager(manager *gamedata.Manager) {
	h.gameData = manager
	if manager != nil {
		h.skillAdapter = appcombat.NewGamedataSkillAdapter(manager)
	}
}

func (h *Handler) SetGroupService(groupService *appgroup.Service) {
	h.groupService = groupService
}

func (h *Handler) SetRTMPServer(server *rtmp.Server) {
	h.rtmpServer = server
}

func (h *Handler) SetItemService(itemService *appitem.Service) {
	h.itemService = itemService
}

func (h *Handler) SetPetService(petService *apppet.Service) {
	h.petService = petService
}

func (h *Handler) SetBuffService(buffService buffLister) {
	h.buffService = buffService
}

func (h *Handler) SetStarInstanceService(svc *appstarinstance.Service) {
	h.starInstanceService = svc
}

func (h *Handler) SetConfigStore(cs *configstore.Store) {
	h.configStore = cs
}

func (h *Handler) SetEventBus(bus *appevents.Bus) {
	h.eventBus = bus
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("hitNpc", h.HitNpc)
	dispatcher.Register("clickBoss", h.HitNpc)
	dispatcher.Register("cb", h.CheckBattle)
	dispatcher.Register("cbom", h.CheckBattleOnMove)
	dispatcher.Register("battleFieldGetInfo", h.GetBattleInfo)
	dispatcher.Register("battlePlayEnd", h.EndBattle)
	dispatcher.Register("battleReplayEnd", h.BattleReplayEnd)
	dispatcher.Register("getBattleReplay", h.GetBattleReplay)
	dispatcher.Register("getRecentBattles", h.GetRecentBattles)
	dispatcher.Register("battleUpdateCmd", h.BattleUpdateCmd)
	dispatcher.Register("skillLearnByClient", h.LearnSkill)
	dispatcher.Register("skillLearn", h.LearnSkillFromNPC)
	dispatcher.Register("addTrainingSkill", h.AddTrainingSkill)
	dispatcher.Register("addMagicWeaponSkill", h.AddMagicWeaponSkill)
	dispatcher.Register("addGuildSkill", h.AddGuildSkill)
	dispatcher.Register("improveGuildSkill", h.ImproveGuildSkill)
	dispatcher.Register("reliveSwitch", h.ReliveSwitch)
	dispatcher.Register("useBloodBag", h.UseBloodBag)
	dispatcher.Register("bbGoldRelive", h.BBGoldRelive)
	dispatcher.Register("bbNormalRelive", h.BBNormalRelive)
	dispatcher.Register("freeRelive", h.FreeRelive)
	dispatcher.Register("reliveUseItem", h.ReliveUseItem)
	dispatcher.Register("quitWatch", h.QuitWatch)
	dispatcher.Register("watchBattle", h.WatchBattle)
	dispatcher.Register("battleRoundReady", h.BattleRoundReady)
	dispatcher.Register("battleEscaped", h.BattleEscaped)
	dispatcher.Register("autoBattleByRandom", h.AutoBattleByRandom)
	dispatcher.Register("bloodBagInfo", h.BloodBagInfo)
	dispatcher.Register("buyBloodBag", h.BuyBloodBag)
	dispatcher.Register("inInstanceMap", h.InInstanceMap)
	dispatcher.Register("ex", h.LegacyEx)
	dispatcher.Register("gg", h.ExchangeAccountPointsToGold)
	dispatcher.Register("gtg", h.ClaimSystemGift)
	dispatcher.Register("uc", h.RedeemGiftCodeRPC)
}
