// MCGame server entry point with multi-gateway architecture support.
// Supports three modes: monolith (single server), main (registry + auth), line (game).
// Wires all dependencies and handles graceful shutdown with signal handling.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"sort"
	"strconv"
	"syscall"
	"time"

	"go.uber.org/zap"

	appachievement "mcgame-server/internal/application/achievement"
	appachilles "mcgame-server/internal/application/achilles"
	appactivity "mcgame-server/internal/application/activity"
	appangel "mcgame-server/internal/application/angel"
	appastrology "mcgame-server/internal/application/astrology"
	appasura "mcgame-server/internal/application/asura"
	appauction "mcgame-server/internal/application/auction"
	appauth "mcgame-server/internal/application/auth"
	appautodungeon "mcgame-server/internal/application/autodungeon"
	appawaken "mcgame-server/internal/application/awaken"
	appbattle "mcgame-server/internal/application/battle"
	appbloodybattle "mcgame-server/internal/application/bloodybattle"
	appbossloot "mcgame-server/internal/application/bossloot"
	appbuff "mcgame-server/internal/application/buff"
	appcenter "mcgame-server/internal/application/center"
	appchar "mcgame-server/internal/application/character"
	appclasspassive "mcgame-server/internal/application/classpassive"
	appcombat "mcgame-server/internal/application/combat"
	appcrosspk "mcgame-server/internal/application/crosspk"
	appdailysignin "mcgame-server/internal/application/dailysignin"
	appdemonhall "mcgame-server/internal/application/demonhall"
	appdress "mcgame-server/internal/application/dress"
	appdungeonrun "mcgame-server/internal/application/dungeonrun"
	appevents "mcgame-server/internal/application/events"
	appexpedition "mcgame-server/internal/application/expedition"
	appexplorermedal "mcgame-server/internal/application/explorermedal"
	appfairy "mcgame-server/internal/application/fairy"
	appfarm "mcgame-server/internal/application/farm"
	appfestival "mcgame-server/internal/application/festival"
	appfishing "mcgame-server/internal/application/fishing"
	appflop "mcgame-server/internal/application/floppass"
	appgiftcode "mcgame-server/internal/application/giftcode"
	appgolddigging "mcgame-server/internal/application/golddigging"
	appgroup "mcgame-server/internal/application/group"
	appguild "mcgame-server/internal/application/guild"
	appguildpassive "mcgame-server/internal/application/guildpassive"
	appguildwar "mcgame-server/internal/application/guildwar"
	appheiyaoshi "mcgame-server/internal/application/heiyaoshi"
	appinstance "mcgame-server/internal/application/instance"
	appitem "mcgame-server/internal/application/item"
	applotto "mcgame-server/internal/application/lotto"
	appmagiccrystal "mcgame-server/internal/application/magiccrystal"
	appmagicking "mcgame-server/internal/application/magicking"
	appmagicparty "mcgame-server/internal/application/magicparty"
	appmagicweapon "mcgame-server/internal/application/magicweapon"
	appmail "mcgame-server/internal/application/mail"
	appmarriage "mcgame-server/internal/application/marriage"
	appmaze "mcgame-server/internal/application/maze"
	appmedal "mcgame-server/internal/application/medal"
	appminigame "mcgame-server/internal/application/minigame"
	appmirage "mcgame-server/internal/application/mirage"
	appmonsterheart "mcgame-server/internal/application/monsterheart"
	appmount "mcgame-server/internal/application/mount"
	appmystre "mcgame-server/internal/application/mysterytreasure"
	apppet "mcgame-server/internal/application/pet"
	apppetarena "mcgame-server/internal/application/petarena"
	apppetstone "mcgame-server/internal/application/petstone"
	apppettalent "mcgame-server/internal/application/pettalent"
	appphase6events "mcgame-server/internal/application/phase6events"
	apppk "mcgame-server/internal/application/pk"
	appprabuff "mcgame-server/internal/application/prabuff"
	appprs "mcgame-server/internal/application/prs"
	appquest "mcgame-server/internal/application/quest"
	apprewards "mcgame-server/internal/application/rewards"
	apprune "mcgame-server/internal/application/rune"
	appscene "mcgame-server/internal/application/scene"
	appsb "mcgame-server/internal/application/scheduleboss"
	appshop "mcgame-server/internal/application/shop"
	appskill "mcgame-server/internal/application/skill"
	appskillgem "mcgame-server/internal/application/skillgem"
	appskypark "mcgame-server/internal/application/skypark"
	appsocial "mcgame-server/internal/application/social"
	appsoul "mcgame-server/internal/application/soul"
	appsoultrain "mcgame-server/internal/application/soultrain"
	appstagerun "mcgame-server/internal/application/stagerun"
	appstar "mcgame-server/internal/application/star"
	appstarinstance "mcgame-server/internal/application/starinstance"
	appstatfeature "mcgame-server/internal/application/statfeature"
	appsth "mcgame-server/internal/application/sth"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	appsunken "mcgame-server/internal/application/sunken"
	apptitle "mcgame-server/internal/application/title"
	apptower "mcgame-server/internal/application/tower"
	apptrade "mcgame-server/internal/application/trade"
	apphunt "mcgame-server/internal/application/treasurehunt"
	appvoice "mcgame-server/internal/application/voice"
	appwarspace "mcgame-server/internal/application/warspace"
	appwarsprite "mcgame-server/internal/application/warsprite"
	appwing "mcgame-server/internal/application/wing"
	appworldboss "mcgame-server/internal/application/worldboss"
	appzombielair "mcgame-server/internal/application/zombielair"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainskypark "mcgame-server/internal/domain/skypark"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/adminhttp"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/config/store"
	"mcgame-server/internal/infrastructure/logger"
	"mcgame-server/internal/infrastructure/metrics"
	"mcgame-server/internal/infrastructure/persistence/memory"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	redisstore "mcgame-server/internal/infrastructure/persistence/redis"
	infraredis "mcgame-server/internal/infrastructure/redis"
	"mcgame-server/internal/infrastructure/rtmp"
	infrasb "mcgame-server/internal/infrastructure/scheduleboss"
	"mcgame-server/internal/presentation/rtmp/chatfmt"
	achievementhandler "mcgame-server/internal/presentation/rtmp/handlers/achievement"
	achilleshandler "mcgame-server/internal/presentation/rtmp/handlers/achilles"
	activityhandler "mcgame-server/internal/presentation/rtmp/handlers/activity"
	angelhandler "mcgame-server/internal/presentation/rtmp/handlers/angel"
	astrologyhandler "mcgame-server/internal/presentation/rtmp/handlers/astrology"
	asurahandler "mcgame-server/internal/presentation/rtmp/handlers/asura"
	auctionhandler "mcgame-server/internal/presentation/rtmp/handlers/auction"
	authhandler "mcgame-server/internal/presentation/rtmp/handlers/auth"
	awakenhandler "mcgame-server/internal/presentation/rtmp/handlers/awaken"
	bloodybattlehandler "mcgame-server/internal/presentation/rtmp/handlers/bloodybattle"
	buffhandler "mcgame-server/internal/presentation/rtmp/handlers/buff"
	characterhandler "mcgame-server/internal/presentation/rtmp/handlers/character"
	chathandler "mcgame-server/internal/presentation/rtmp/handlers/chat"
	combathandler "mcgame-server/internal/presentation/rtmp/handlers/combat"
	crosspkhandler "mcgame-server/internal/presentation/rtmp/handlers/crosspk"
	dailysigninhandler "mcgame-server/internal/presentation/rtmp/handlers/dailysignin"
	demonhallhandler "mcgame-server/internal/presentation/rtmp/handlers/demonhall"
	dresshandler "mcgame-server/internal/presentation/rtmp/handlers/dress"
	exchangehandler "mcgame-server/internal/presentation/rtmp/handlers/exchange"
	expeditionhandler "mcgame-server/internal/presentation/rtmp/handlers/expedition"
	fairyhandler "mcgame-server/internal/presentation/rtmp/handlers/fairy"
	farmhandler "mcgame-server/internal/presentation/rtmp/handlers/farm"
	fishinghandler "mcgame-server/internal/presentation/rtmp/handlers/fishing"
	floppasshandler "mcgame-server/internal/presentation/rtmp/handlers/floppass"
	gamedatahandler "mcgame-server/internal/presentation/rtmp/handlers/gamedata"
	golddigginghandler "mcgame-server/internal/presentation/rtmp/handlers/golddigging"
	grouphandler "mcgame-server/internal/presentation/rtmp/handlers/group"
	guildhandler "mcgame-server/internal/presentation/rtmp/handlers/guild"
	guildwarhandler "mcgame-server/internal/presentation/rtmp/handlers/guildwar"
	heiyaoshihandler "mcgame-server/internal/presentation/rtmp/handlers/heiyaoshi"
	instancehandler "mcgame-server/internal/presentation/rtmp/handlers/instance"
	itemhandler "mcgame-server/internal/presentation/rtmp/handlers/item"
	lottohandler "mcgame-server/internal/presentation/rtmp/handlers/lotto"
	magiccrystalhandler "mcgame-server/internal/presentation/rtmp/handlers/magiccrystal"
	magickinghandler "mcgame-server/internal/presentation/rtmp/handlers/magicking"
	magicpartyhandler "mcgame-server/internal/presentation/rtmp/handlers/magicparty"
	magicweaponhandler "mcgame-server/internal/presentation/rtmp/handlers/magicweapon"
	mailhandler "mcgame-server/internal/presentation/rtmp/handlers/mail"
	marriagehandler "mcgame-server/internal/presentation/rtmp/handlers/marriage"
	mazehandler "mcgame-server/internal/presentation/rtmp/handlers/maze"
	medalhandler "mcgame-server/internal/presentation/rtmp/handlers/medal"
	minigamehandler "mcgame-server/internal/presentation/rtmp/handlers/minigame"
	miragehandler "mcgame-server/internal/presentation/rtmp/handlers/mirage"
	monsterhearthandler "mcgame-server/internal/presentation/rtmp/handlers/monsterheart"
	mounthandler "mcgame-server/internal/presentation/rtmp/handlers/mount"
	mysteryexchangehandler "mcgame-server/internal/presentation/rtmp/handlers/mysteryexchange"
	mysterytreasurehandler "mcgame-server/internal/presentation/rtmp/handlers/mysterytreasure"
	npchandler "mcgame-server/internal/presentation/rtmp/handlers/npc"
	onlinecompathandler "mcgame-server/internal/presentation/rtmp/handlers/onlinecompat"
	pethandler "mcgame-server/internal/presentation/rtmp/handlers/pet"
	petarenahandler "mcgame-server/internal/presentation/rtmp/handlers/petarena"
	petstonehandler "mcgame-server/internal/presentation/rtmp/handlers/petstone"
	pettalenthandler "mcgame-server/internal/presentation/rtmp/handlers/pettalent"
	phase6eventshandler "mcgame-server/internal/presentation/rtmp/handlers/phase6events"
	pkhandler "mcgame-server/internal/presentation/rtmp/handlers/pk"
	prabuffhandler "mcgame-server/internal/presentation/rtmp/handlers/prabuff"
	prshandler "mcgame-server/internal/presentation/rtmp/handlers/prs"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"
	rankinghandler "mcgame-server/internal/presentation/rtmp/handlers/ranking"
	runehandler "mcgame-server/internal/presentation/rtmp/handlers/rune"
	scenehandler "mcgame-server/internal/presentation/rtmp/handlers/scene"
	shophandler "mcgame-server/internal/presentation/rtmp/handlers/shop"
	skillgemhandler "mcgame-server/internal/presentation/rtmp/handlers/skillgem"
	skyparkhandler "mcgame-server/internal/presentation/rtmp/handlers/skypark"
	socialhandler "mcgame-server/internal/presentation/rtmp/handlers/social"
	soulhandler "mcgame-server/internal/presentation/rtmp/handlers/soul"
	soultrainhandler "mcgame-server/internal/presentation/rtmp/handlers/soultrain"
	starhandler "mcgame-server/internal/presentation/rtmp/handlers/star"
	starinstancehandler "mcgame-server/internal/presentation/rtmp/handlers/starinstance"
	sthhandler "mcgame-server/internal/presentation/rtmp/handlers/sth"
	stonesealhandler "mcgame-server/internal/presentation/rtmp/handlers/stoneseal"
	stubhandler "mcgame-server/internal/presentation/rtmp/handlers/stub"
	sunkenhandler "mcgame-server/internal/presentation/rtmp/handlers/sunken"
	titlehandler "mcgame-server/internal/presentation/rtmp/handlers/title"
	towerhandler "mcgame-server/internal/presentation/rtmp/handlers/tower"
	tradehandler "mcgame-server/internal/presentation/rtmp/handlers/trade"
	treasurehunthandler "mcgame-server/internal/presentation/rtmp/handlers/treasurehunt"
	voicehandler "mcgame-server/internal/presentation/rtmp/handlers/voice"
	warspacehandler "mcgame-server/internal/presentation/rtmp/handlers/warspace"
	warspritehandler "mcgame-server/internal/presentation/rtmp/handlers/warsprite"
	winghandler "mcgame-server/internal/presentation/rtmp/handlers/wing"
	worldbosshandler "mcgame-server/internal/presentation/rtmp/handlers/worldboss"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"
	"mcgame-server/pkg/gametime"
	"mcgame-server/pkg/guard"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	log, err := logger.New(cfg.Logging)
	if err != nil {
		panic("Failed to create logger: " + err.Error())
	}
	defer log.Sync()

	mode := cfg.Gateway.Mode
	if mode == "" {
		mode = config.ModeMonolith
	}
	switch mode {
	case config.ModeMonolith, config.ModeLine:
	default:
		log.Fatal("Unknown gateway mode", zap.String("mode", string(mode)))
	}

	log.Info("Starting MCGame Server",
		zap.String("environment", cfg.Server.Environment),
		zap.String("name", cfg.Server.Name),
		zap.String("mode", string(mode)),
		zap.Int("line_id", cfg.Gateway.LineID))

	metrics.StartMetricsServer("2112", log)

	runGameServer(cfg, log, mode)
}

func runGameServer(cfg *config.Config, log *zap.Logger, mode config.ServerMode) {
	authDb, err := postgres.NewDatabase(cfg.AuthDatabase, log)
	if err != nil {
		log.Fatal("Failed to connect to auth database", zap.Error(err))
	}
	defer authDb.Close()

	gameDb, err := postgres.NewDatabase(cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to game database", zap.Error(err))
	}
	defer gameDb.Close()

	ctx := context.Background()
	configStore, err := store.New(ctx, gameDb.Pool(), log)
	if err != nil {
		log.Fatal("Failed to load runtime config from database", zap.Error(err))
	}
	defer configStore.Close()

	if mode == config.ModeLine {
		if _, ok := configStore.GatewayLine(cfg.Gateway.LineID); !ok {
			log.Fatal("Line mode requires gateway_config row matching MCGAME_GATEWAY_LINE_ID",
				zap.Int("line_id", cfg.Gateway.LineID))
		}
	}

	redisClient, err := infraredis.NewClient(cfg.Redis, log)
	if err != nil {
		log.Fatal("Failed to connect to redis", zap.Error(err))
	}
	defer redisClient.Close()

	gameDataRepo := postgres.NewGameDataRepository(gameDb)
	gameDataManager := gamedata.NewManager(gameDataRepo, log)
	if err := gameDataManager.LoadAll(ctx); err != nil {
		log.Warn("Failed to load game data (may need to run dataimport first)", zap.Error(err))
	} else {
		stats := gameDataManager.Stats()
		log.Info("Game data loaded", zap.Any("stats", stats))
	}

	if err := appheiyaoshi.InitFromGameData(gameDataManager); err != nil {
		log.Warn("failed to initialize heiyaoshi config", zap.Error(err))
	}

	accountRepo := postgres.NewAccountRepository(authDb)
	sessionRepo := postgres.NewInMemorySessionRepository()

	characterRepoBase := postgres.NewCharacterRepository(gameDb)
	characterInterfaceSettingsRepo := postgres.NewCharacterInterfaceSettingsRepository(gameDb)
	npcRepo := postgres.NewNPCRepository(gameDb)
	sceneItemRepo := postgres.NewSceneItemRepository(gameDb)
	itemRepoBase := postgres.NewItemRepository(gameDb)
	skillRepoBase := postgres.NewSkillRepository(gameDb)
	battleRepo := postgres.NewInMemoryBattleRepository()
	battleLogRepo := postgres.NewBattleLogRepository(gameDb)
	petRepoBase := postgres.NewPetRepository(gameDb)
	petArenaRepo := postgres.NewPetArenaRepository(gameDb)
	questRepoBase := postgres.NewQuestRepository(gameDb)
	questLoopRepo := postgres.NewQuestLoopRepository(gameDb)
	relationshipRepo := postgres.NewRelationshipRepository(gameDb)
	marriageRepo := postgres.NewMarriageRepository(gameDb)
	farmRepo := postgres.NewFarmRepository(gameDb)
	magicEstateRepo := postgres.NewMagicEstateRepository(gameDb)
	marriageStore := redisstore.NewMarriageStore(redisClient)
	presenceStore := redisstore.NewSocialPresenceStore(redisClient)

	playerCache := cache.NewPlayerCache(characterRepoBase, itemRepoBase, skillRepoBase, petRepoBase, questRepoBase, redisClient, log)
	if cfg.Performance.DebugLogPlayerData {
		playerCache.StartDebugLogger()
	}
	characterRepo := cache.NewCachedCharacterRepository(playerCache, characterRepoBase)
	itemRepo := cache.NewCachedItemRepository(playerCache, itemRepoBase)
	skillRepo := cache.NewCachedSkillRepository(playerCache, skillRepoBase)
	petRepo := cache.NewCachedPetRepository(playerCache, petRepoBase)
	questRepo := cache.NewCachedQuestRepository(playerCache, questRepoBase)
	eventBus := appevents.NewBus(log)

	centerService := appcenter.NewService(playerCache, 60*time.Second, log)
	centerService.Start(ctx)

	authService := appauth.NewService(accountRepo, sessionRepo, log)
	authService.SetLockoutPolicy(configStore.LoginLockout)
	charService := appchar.NewService(characterRepo, log)
	charService.SetGameDataManager(gameDataManager)
	premiumService := appactivity.NewPremiumService(characterRepo, accountRepo, log)
	premiumService.SetGameDataManager(gameDataManager)
	offlineDelegationService := appactivity.NewOfflineDelegationService(characterRepo, petRepo, log)
	bossDailyService := appactivity.NewBossDailyService(characterRepo, log)
	startedActivityService := appactivity.NewStartedActivityService(postgres.NewActivityRepository(gameDb))

	// Title system: repository + service
	titleRepo := postgres.NewTitleRepository(gameDb)
	titleService := apptitle.NewService(titleRepo, log)
	titleService.SetGameDataProvider(gameDataManager)
	achievementRepo := postgres.NewAchievementRepository(gameDb)
	achievementService := appachievement.NewService(achievementRepo, log)
	achievementService.SetGameDataManager(gameDataManager)
	achievementService.SetEventBus(eventBus)

	sceneService := appscene.NewService(characterRepo, npcRepo, sceneItemRepo, titleRepo, log)
	sceneService.SetGameDataManager(gameDataManager)
	itemService := appitem.NewService(itemRepo, log)
	itemService.SetCharacterRepository(characterRepo)
	itemService.SetGameDataManager(gameDataManager)
	itemService.SetTitleService(titleService)
	itemService.AddCharacterBonusProvider(titleService)
	statFeatureRepo := postgres.NewStatFeatureRepository(gameDb)
	statFeatureService := appstatfeature.NewService(statFeatureRepo, log)
	statFeatureService.SetGameDataManager(gameDataManager)
	statFeatureService.SetItemRepository(itemRepo)
	statFeatureService.SetCharacterRepository(characterRepo)
	itemService.SetCharacterBonusProvider(statFeatureService)
	buffRepo := postgres.NewBuffRepository(gameDb)
	buffService := appbuff.NewService(buffRepo, gameDataManager, log)
	itemService.SetBuffService(buffService)
	itemService.AddCharacterBonusProvider(buffService)
	farmService := appfarm.NewService(farmRepo, characterRepo, itemService, log)
	farmService.SetGameDataManager(gameDataManager)
	magicEstateService := appfarm.NewMagicEstateService(magicEstateRepo, characterRepo, relationshipRepo, gameDataManager, log)
	tradeService := apptrade.NewService(characterRepo, itemRepo, petRepo, log)

	rateAdapter := configStoreRateAdapter{store: configStore}
	combatService := appcombat.NewService(battleRepo, battleLogRepo, skillRepo, characterRepo, npcRepo, petRepo, log)
	combatService.SetGameDataManager(gameDataManager)
	combatService.SetEquipmentStatsProvider(itemService)
	combatService.SetRateProvider(rateAdapter)
	combatService.SetExpBuffProvider(buffService)
	timeoutHandler := appbattle.NewTimeoutHandler(log)
	timeoutHandler.SetSkillGetter(appcombat.NewGamedataSkillAdapter(gameDataManager))
	battleService := appbattle.NewService(battleRepo, timeoutHandler, appbattle.DefaultConfig(), log)
	battleService.SetBattleFinisher(combatService)
	battleService.Start(ctx)
	defer battleService.Stop()
	petService := apppet.NewService(petRepo, log)
	petService.SetCharacterRepository(characterRepo)
	petService.SetItemRepository(itemRepo)
	petService.SetItemService(itemService)
	petService.SetStatFeatureRepository(statFeatureRepo)
	petService.SetGameDataManager(gameDataManager)
	petService.SetFeatureBonusProvider(statFeatureService)
	petService.SetRateProvider(rateAdapter)
	petService.SetActiveBuffChecker(buffService)
	itemService.SetPetService(petService)
	offlineDelegationService.SetPetEnricher(petService.EnrichPet)
	tradeService.SetPetEnricher(petService.EnrichPet)
	tradeService.SetItemDTOBuilder(itemService.BuildClientItemDTO)
	petArenaService := apppetarena.NewService(petArenaRepo, log)
	petArenaService.SetCharacterRepository(characterRepo)
	petArenaService.SetDuelDependencies(petService, combatService)
	openKingArena(petArenaService, log)
	questService := appquest.NewService(questRepo, log)
	questService.SetGameDataManager(gameDataManager)
	questService.SetCharacterRepository(characterRepo)
	questService.SetItemService(itemService)
	questService.SetPetService(petService)
	questService.SetLoopRepository(questLoopRepo)
	questService.SetFeatureStateRepository(statFeatureRepo)
	questService.SetBuffChecker(buffService)
	itemService.SetQuestService(questService)
	combatService.SetItemService(itemService)
	combatService.SetPetService(petService)
	combatService.SetQuestService(questService)
	skillService := appskill.NewService(skillRepo, log)
	skillService.SetCharacterRepository(characterRepo)
	skillService.SetGameDataManager(gameDataManager)
	itemService.SetSkillService(skillService)
	charService.SetSkillLearner(skillService)

	socialPhase4Repo := postgres.NewSocialPhase4Repository(gameDb)
	weddingRepo := postgres.NewWeddingRepository(gameDb)
	voiceRepo := postgres.NewVoiceRepository(gameDb)

	socialService := appsocial.NewService(relationshipRepo, relationshipRepo, log)
	socialService.SetCharacterRepository(characterRepo)
	socialService.SetFeatureRepository(statFeatureRepo)
	socialService.SetPhase4Repository(socialPhase4Repo)
	socialService.SetTitleGranter(socialTitleGranterAdapter{svc: titleService})
	socialService.SetItemConsumer(itemService)
	marriageService := appmarriage.NewService(characterRepo, marriageRepo, marriageStore, log)
	marriageService.SetWeddingRepository(weddingRepo)
	marriageService.SetWeddingItemPort(itemService)
	pkService := apppk.NewService(apppk.DefaultConfig(), log)

	dispatcher := rtmp.NewRPCDispatcher(log)

	rtmpServer := rtmp.NewServer(cfg.RTMP, log, dispatcher)
	rtmpServer.SetPlayerCache(playerCache)
	rtmpServer.SetChatLinkResolver(chatfmt.NewGameDataLinkResolver(gameDataManager, itemRepo))

	var sbService *appsb.Service
	var sbCache *appsb.ConfigCache
	sbConfigRepo := postgres.NewScheduleBossConfigRepository(gameDb)
	var warSpace *appwarspace.Service
	if configStore.ScheduleBossEnabled() {
		sbStateRepo := postgres.NewScheduleBossStateRepository(gameDb)
		sbConfigs, err := sbConfigRepo.List(ctx)
		if err != nil {
			log.Fatal("load schedule boss configs", zap.Error(err))
		}
		sbCache = appsb.NewConfigCache(sbConfigs)
		sbPayloads := infrasb.NewPayloadBuilder(gameDataManager)
		sbService = appsb.New(sbStateRepo, sbCache, rtmpServer.GetSceneManager(), sbPayloads, log)
		gatewayLines := configStore.GatewayLines()
		sbChannelIDs := make([]int, 0, len(gatewayLines))
		for _, line := range gatewayLines {
			sbChannelIDs = append(sbChannelIDs, line.ID)
		}
		if len(sbChannelIDs) > 0 {
			warSpace = appwarspace.New(sbStateRepo, slices.Min(sbChannelIDs), nil)
		}
		if err := appsb.Bootstrap(ctx, sbStateRepo, sbConfigs, sbChannelIDs, time.Now); err != nil {
			log.Fatal("schedule boss bootstrap", zap.Error(err))
		}
		combatService.SetScheduleBossService(sbService)
		sbSched := appsb.NewScheduler(sbService, sbStateRepo, log).WithInterval(configStore.ScheduleBossTick())
		sbSched.Start(ctx)
		defer sbSched.Stop()
	}

	bossLootRepo := postgres.NewBossLootConfigRepository(gameDb)
	bossLootService := appbossloot.NewService(bossLootRepo, bossLootRepo, log)
	if err := bossLootService.Load(ctx); err != nil {
		log.Warn("Failed to load boss loot config", zap.Error(err))
	}

	cleanupCtx, cleanupCancel := context.WithCancel(context.Background())
	defer cleanupCancel()
	go guard.Every(cleanupCtx, log, "runtime data cleanup", 6*time.Hour, func() {
		tCtx, tCancel := context.WithTimeout(cleanupCtx, 30*time.Second)
		defer tCancel()
		if _, err := gameDb.Pool().Exec(tCtx, "select * from player.cleanup_expired_runtime_data(7, $1, 14)", configStore.AuditRetentionDays()); err != nil {
			log.Warn("Runtime data cleanup failed", zap.Error(err))
		}
	})
	combatService.SetBossLootService(bossLootService)
	bossDailyService.SetBossLootResolver(bossLootService)

	var groupHandler *grouphandler.Handler
	var npcHandler *npchandler.Handler
	var mwService *appmagicweapon.Service
	var dailyActService *appactivity.DailyActService
	rtmpServer.SetCharacterDisconnectHandler(func(ctx context.Context, conn *rtmp.Connection, charID int64) {
		battleID, battleEnded, err := combatService.HandleCharacterDisconnect(ctx, charID)
		if err != nil {
			log.Warn("Failed to clean up combat state on disconnect",
				zap.Int64("character_id", charID),
				zap.Error(err))
		} else if battleID != "" {
			if battleEnded {
				battleService.ClearBattleDeadlines(battleID)
			} else {
				participantID := fmt.Sprintf("%d", charID)
				battleService.ClearTurnDeadline(battleID, participantID)
				if activeBattle, getErr := battleRepo.GetByID(battleID); getErr == nil && activeBattle != nil && activeBattle.IsActive() && activeBattle.HasAllPlayerCommands() {
					if procErr := battleService.ProcessPendingRound(ctx, activeBattle, participantID); procErr != nil {
						log.Warn("Failed to process pending round after disconnect",
							zap.Int64("character_id", charID),
							zap.String("battle_id", battleID),
							zap.Error(procErr))
					}
				}
			}
		}
		if presenceStore != nil {
			if err := presenceStore.Delete(ctx, charID); err != nil {
				log.Warn("Failed to delete social presence on disconnect",
					zap.Int64("character_id", charID),
					zap.Error(err))
			}
		}
		if groupHandler != nil {
			groupHandler.HandleCharacterDisconnect(ctx, charID)
		}
		if mwService != nil {
			mwService.ClearPending(charID)
		}
		if dailyActService != nil {
			dailyActService.OnDisconnect(ctx, charID)
		}
		if npcHandler != nil {
			npcHandler.ClearQuestQuiz(charID)
		}
	})

	dbLineProvider := rtmp.NewDBLineProvider(configStore, rtmpServer)
	rtmpServer.SetLineListProvider(dbLineProvider)
	log.Info("Configured DB-backed line provider",
		zap.Int("line_count", len(configStore.GatewayLines())))

	configStore.SetGatewayLineStatusHandler(func(line store.GatewayLine, oldStatus, newStatus string) {
		if newStatus != "offline" && newStatus != "maintenance" {
			return
		}
		log.Info("Gateway line went offline, kicking sessions",
			zap.Int("line_id", line.ID),
			zap.String("line_name", line.Name),
			zap.String("old_status", oldStatus),
			zap.String("new_status", newStatus))
		rtmpServer.KickChannel(line.ID, "line "+newStatus)
	})

	configStore.SetMaintenanceModeHandler(func(oldEnabled, newEnabled bool) {
		if !newEnabled {
			return
		}
		log.Info("Maintenance mode enabled, kicking all sessions",
			zap.Bool("old_enabled", oldEnabled),
			zap.Bool("new_enabled", newEnabled))
		rtmpServer.KickAll("server entering maintenance")
	})

	authHandler := authhandler.NewHandler(authService, charService, itemService, petService, questService, skillService, accountRepo, log)
	authHandler.SetSceneManager(rtmpServer.GetSceneManager())
	authHandler.SetRTMPServer(rtmpServer)
	authHandler.SetPresenceStore(presenceStore)
	authHandler.SetPlayerCache(&playerCacheLoaderAdapter{cache: playerCache})
	authHandler.SetMagicEstateService(magicEstateService)
	authHandler.SetInterfaceSettingsRepository(characterInterfaceSettingsRepo)
	authHandler.SetStartedActivityListProvider(startedActivityService)
	authHandler.SetLoginStateProvider(statFeatureService)
	authHandler.SetLoginEventEmitter(eventBus)
	authHandler.SetAchievementSnapshotProvider(achievementService)
	authHandler.SetPremiumService(premiumService)
	authHandler.SetBuffService(buffService)
	authHandler.SetLineListProvider(dbLineProvider)
	authHandler.SetConfigStore(configStore)
	authHandler.SetSocialService(socialService)
	authHandler.RegisterHandlers(dispatcher)

	questNotify := questhandler.NewQuestNotifyHelper(questService, gameDataManager, log)

	sceneHandler := scenehandler.NewHandler(charService, sceneService, rtmpServer.GetSceneManager(), log)
	sceneHandler.SetRTMPServer(rtmpServer)
	sceneHandler.SetPresenceStore(presenceStore)
	sceneHandler.SetItemService(itemService)
	sceneHandler.SetPetService(petService)
	sceneHandler.SetQuestService(questService)
	sceneHandler.SetFarmService(farmService)
	sceneHandler.SetGameDataManager(gameDataManager)
	sceneHandler.SetQuestNotifyHelper(questNotify)
	sceneHandler.SetScheduleBossService(sbService)
	sceneHandler.RegisterHandlers(dispatcher)

	itemHandler := itemhandler.NewHandler(itemService, sceneService, charService, rtmpServer.GetSceneManager(), gameDataManager, log)
	itemHandler.SetAccountRepository(accountRepo)
	itemHandler.SetInterfaceSettingsRepository(characterInterfaceSettingsRepo)
	itemHandler.SetPetService(petService)
	itemHandler.SetRTMPServer(rtmpServer)
	itemHandler.SetPresenceStore(presenceStore)
	itemHandler.SetSkillService(skillService)
	itemHandler.SetBuffService(buffService)
	itemHandler.SetQuestService(questService)
	itemHandler.SetConfigStore(configStore)
	itemHandler.SetMarriageRepository(marriageRepo)
	itemHandler.SetRelationshipRepository(relationshipRepo)
	itemHandler.SetEventBus(eventBus)
	itemHandler.RegisterHandlers(dispatcher)

	mwService = appmagicweapon.NewService(itemService, gameDataManager, log)
	mwSkillGranter := appmagicweapon.NewSkillGranter(itemService, skillService, gameDataManager, log)
	mwService.SetSkillGranter(mwSkillGranter)
	itemService.AddCharacterBonusProvider(mwSkillGranter)
	authHandler.SetArtifactSkills(mwSkillGranter)
	combatService.SetArtifactEffectProvider(mwSkillGranter)
	mwHandler := magicweaponhandler.NewHandler(mwService, itemService, charService, gameDataManager, log)
	mwHandler.SetSkillService(skillService)
	mwHandler.SetAccountRepository(accountRepo)
	mwHandler.RegisterHandlers(dispatcher)
	itemHandler.SetMWSkillGranter(mwSkillGranter)
	itemHandler.SetMWSkillUpdatePusher(func(ctx context.Context, conn *rtmp.Connection, charID int64) {
		if conn == nil {
			return
		}
		skills, err := skillService.GetSkillsForCallback(ctx, charID)
		if err != nil {
			skills = []map[string]interface{}{}
		}
		_ = conn.SendCallback("onMWeaponSkillUpdate", skills, true)
	})

	farmRPCHandler := farmhandler.NewHandler(farmService, magicEstateService, itemService, charService, log)
	farmRPCHandler.RegisterHandlers(dispatcher)

	pkHandler := pkhandler.NewHandler(pkService, rtmpServer, log)
	pkHandler.SetInterfaceSettingsRepository(characterInterfaceSettingsRepo)
	pkHandler.SetCombatService(combatService)
	pkHandler.SetCharacterService(charService)
	pkHandler.SetBattleService(battleService)
	pkHandler.SetOpenPKSwitch(featureSwitch(configStore, featurePK))
	pkHandler.RegisterHandlers(dispatcher)

	petHandler := pethandler.NewHandler(petService, accountRepo, log)
	petHandler.SetSceneManager(rtmpServer.GetSceneManager())
	petHandler.SetGameDataManager(gameDataManager)
	petHandler.RegisterHandlers(dispatcher)

	buffHandler := buffhandler.NewHandler(buffService, characterRepo, itemService, log)
	buffHandler.RegisterHandlers(dispatcher)

	titleHandler := titlehandler.NewHandler(titleService, rtmpServer.GetSceneManager(), log)
	titleHandler.SetCharacterRepository(characterRepo)
	titleHandler.SetStatFeatureRepository(statFeatureRepo)
	titleHandler.SetItemService(itemService)
	titleHandler.RegisterHandlers(dispatcher)

	achievementService.SetCharacterStore(characterRepo)
	achievementService.SetCallbackPusher(rtmpCallbackPusher{server: rtmpServer})
	achievementHandler := achievementhandler.NewHandler(achievementService, titleService, gameDataManager, log)
	achievementHandler.SetItemService(itemService)
	achievementHandler.SetCharacterService(charService)
	achievementHandler.RegisterHandlers(dispatcher)

	dressService := appdress.NewService(characterRepo, gameDataManager, log)
	itemService.AddCharacterBonusProvider(dressService)
	dressHandler := dresshandler.NewHandler(dressService, charService, itemService, rtmpServer.GetSceneManager(), log)
	decoHoleService := appdress.NewDecoHoleService(statFeatureRepo, characterRepo, gameDataManager, log)
	dressHandler.SetDecoHoleService(decoHoleService)
	dressHandler.SetPetService(petService)
	authHandler.SetDecoHoleService(decoHoleService)
	sceneService.SetVisualStateProvider(decoHoleService)
	combatService.SetVisualStateProvider(decoHoleService)
	dressHandler.RegisterHandlers(dispatcher)

	groupRepo := memory.NewGroupRepository()
	groupService := appgroup.NewService(groupRepo)
	groupHandler = grouphandler.NewHandler(log, groupService)
	groupHandler.SetCharService(charService)
	groupHandler.SetItemService(itemService)
	groupHandler.SetSceneService(sceneService)
	groupHandler.SetSceneManager(rtmpServer.GetSceneManager())
	groupHandler.SetPetService(petService)
	groupHandler.SetRTMPServer(rtmpServer)
	groupHandler.RegisterHandlers(dispatcher)
	itemHandler.SetGroupService(groupService)
	itemHandler.SetGroupStateRefresher(groupHandler.BroadcastGroupJoinedByID)
	itemHandler.SetGroupPersonalLeaveHandler(groupHandler.LeaveGroupForPersonalTransport)
	socialService.SetGroupService(groupService)

	combatHandler := combathandler.NewHandler(combatService, sceneService, charService, battleService, questService, rtmpServer.GetSceneManager(), accountRepo, log)
	combatHandler.SetGameDataManager(gameDataManager)
	combatHandler.SetGroupService(groupService)
	combatHandler.SetRTMPServer(rtmpServer)
	combatHandler.SetQuestNotifyHelper(questNotify)
	combatHandler.SetSkillService(skillService)
	combatHandler.SetArtifactSkills(mwSkillGranter)
	combatHandler.SetItemService(itemService)
	combatHandler.SetPetService(petService)
	combatHandler.SetBuffService(buffService)
	combatHandler.SetConfigStore(configStore)
	combatHandler.SetEventBus(eventBus)
	combatHandler.RegisterHandlers(dispatcher)
	timeoutHandler.SetRoundHooks(combatHandler.ConfigureTurnProcessor, combatHandler.SyncRoundPetStates)
	battleService.SetConnectionResolver(func(characterID string) appbattle.ConnectionSender {
		if conn := rtmpServer.GetConnectionByCharacterID(characterID); conn != nil {
			return conn
		}
		return nil
	})

	npcHandler = npchandler.NewHandler(sceneService, charService, questService, rtmpServer.GetSceneManager(), accountRepo, log)
	npcHandler.SetGameDataManager(gameDataManager)
	npcHandler.SetCombatService(combatService)
	npcHandler.SetGroupService(groupService)
	npcHandler.SetItemService(itemService)
	npcHandler.SetPetService(petService)
	npcHandler.SetFarmService(farmService)
	npcHandler.SetSkillService(skillService)
	npcHandler.SetRTMPServer(rtmpServer)
	npcHandler.SetPresenceStore(presenceStore)
	npcHandler.SetGroupStateRefresher(groupHandler.BroadcastGroupJoinedByID)
	authhandler.SetCharSessionResetHook(npcHandler.ClearQuestQuiz)
	rtmpServer.SetMapChangeHandler(func(conn *rtmp.Connection, charID int64, oldMapID, newMapID int) {
		if gameDataManager != nil {
			if mt := gameDataManager.GetMap(newMapID); mt != nil && int(mt.Flyable) != 1 {
				conn.SetFlying(false)
			}
		}
		if npcHandler != nil {
			npcHandler.ClearQuestQuiz(charID)
		}
	})
	npcHandler.RegisterHandlers(dispatcher)

	sceneHandler.SetGroupService(groupService)
	sceneHandler.SetGroupStateRefresher(groupHandler.BroadcastGroupJoinedByID)

	// Guild service
	guildRepo := postgres.NewGuildRepository(gameDb)
	guildService := appguild.NewService(guildRepo, charService, log)
	guildService.SetQuestService(questService)
	guildService.SetGameDataManager(gameDataManager)
	questService.SetGuildMembership(guildMembershipAdapter{guildService: guildService})
	itemService.SetGuildContributionSync(guildService)
	skillService.SetGuildContributionSync(guildService)
	skillService.SetGuildSkillProvider(guildSkillAdapter{guildService: guildService})
	authHandler.SetGuildService(guildService)
	npcHandler.SetGuildService(guildService)
	npcHandler.SetMarriageService(marriageService)
	guildHandler := guildhandler.NewHandler(log)
	guildHandler.SetCharacterService(charService)
	guildHandler.SetGuildService(guildService)
	guildHandler.SetItemService(itemService)
	guildHandler.SetRTMPServer(rtmpServer)
	guildHandler.SetGameDataManager(gameDataManager)
	guildHandler.SetPhase4Repository(socialPhase4Repo)
	guildHandler.RegisterHandlers(dispatcher)
	npcHandler.SetGuildBuildingBridge(guildHandler)
	sceneHandler.SetGuildBuildStateProvider(guildHandler)

	petArenaHandler := petarenahandler.NewHandler(petArenaService, log)
	petArenaHandler.SetConnectionFinder(rtmpServer)
	petArenaHandler.RegisterHandlers(dispatcher)

	questHandler := questhandler.NewHandler(questService, log)
	questHandler.SetCharacterService(charService)
	questHandler.SetEventBus(eventBus)
	questHandler.SetItemService(itemService)
	questHandler.SetPetService(petService)
	questHandler.SetGameDataManager(gameDataManager)
	questHandler.SetQuestNotifyHelper(questNotify)
	questHandler.SetRTMPServer(rtmpServer)
	questHandler.SetAutoTaskSweepService(appquest.NewAutoTaskSweepService(statFeatureRepo, characterRepo, phase5ItemAdapter{itemSvc: itemService}))
	questHandler.SetOnQuestAbandoned(npcHandler.ClearQuestQuizForQuest)
	questHandler.RegisterHandlers(dispatcher)

	shopService := appshop.NewService()
	shopService.SetCharacterRepository(characterRepo)
	shopService.SetGameDataManager(gameDataManager)
	shopService.SetItemService(itemService)
	shopService.SetGuildContributionSync(guildService)
	shopService.SetVIPShopRepository(postgres.NewVIPShopRepository(gameDb))
	shopService.SetLogger(log)
	shopService.SetCreditUseStore(postgres.NewCreditUseRepository(gameDb))
	shopService.AddEventCreditShop(appskypark.ShopID, func() bool { return domainskypark.IsOpen(gametime.Now()) })
	shopHandler := shophandler.NewHandler(log, shopService)
	shopHandler.SetGameDataManager(gameDataManager)
	shopHandler.SetAccountRepository(accountRepo)
	shopHandler.SetQuestService(questService)
	shopHandler.SetQuestNotifyHelper(questNotify)
	npcHandler.SetQuestNotifyHelper(questNotify)
	npcHandler.SetQuestStartGrantBackfiller(questHandler)
	shopHandler.RegisterHandlers(dispatcher)
	startGMEvents(cleanupCtx, log, configStore, gameDataManager, rtmpServer)

	runeService := apprune.NewService(statFeatureRepo, log)
	runeService.SetDecoRuneSlotWriter(decoHoleService)
	runeService.SetRuneGameData(runeGameDataAdapter{gd: gameDataManager})
	runeService.SetRuneCharProvider(runeCharProviderAdapter{repo: characterRepo})
	itemService.SetRuneGranter(runeService)
	runeRPCHandler := runehandler.NewHandler(runeService, log)
	runeRPCHandler.SetCharacterService(charService)
	runeRPCHandler.SetItemService(itemService)
	runeRPCHandler.SetPetService(petService)
	runeRPCHandler.RegisterHandlers(dispatcher)

	stoneSealService := appstoneseal.NewService(statFeatureRepo, characterRepo, itemService, log)
	stoneSealHandler := stonesealhandler.NewHandler(stoneSealService, log)
	stoneSealHandler.SetItemService(itemService)
	stoneSealHandler.SetBagSource(itemService)
	stoneSealHandler.SetCharacterService(charService)
	stoneSealHandler.RegisterHandlers(dispatcher)

	wingService := appwing.NewService(itemRepo, characterRepo, itemService, gameDataManager, log)
	wingService.SetRateProvider(rateAdapter)
	wingHandler := winghandler.NewHandler(wingService, rtmpServer.GetSceneManager(), log)
	wingHandler.SetStatRefreshDeps(charService, itemService)
	wingHandler.SetPetProvider(petService)
	shopHandler.SetWingGrowthCounter(wingService)
	wingHandler.RegisterHandlers(dispatcher)

	skillGemService := appskillgem.NewService(statFeatureRepo, characterRepo, itemService, stoneSealService, gameDataManager, log)
	skillService.SetSkillGemChecker(skillGemService)
	classPassiveService := appclasspassive.NewService(skillService, skillGemService, gameDataManager, log)
	itemService.AddCharacterBonusProvider(classPassiveService)
	combatService.SetClassPassiveProvider(classPassiveService)
	guildPassiveService := appguildpassive.NewService(skillService, gameDataManager, log)
	itemService.AddCharacterBonusProvider(guildPassiveService)
	petService.SetGuildBonusProvider(guildPassiveService)
	combatService.SetGuildPassiveProvider(guildPassiveService)
	stoneSealHandler.SetGemSource(skillGemService)
	skillGemHandler := skillgemhandler.NewHandler(skillGemService, log)
	skillGemHandler.SetPushDeps(charService, itemService)
	skillGemHandler.RegisterHandlers(dispatcher)

	prsService := appprs.NewService(statFeatureRepo, characterRepo, gameDataManager, log)
	prsService.SetItemConsumer(itemService)
	prsHandler := prshandler.NewHandler(prsService, log)
	prsHandler.SetPetService(petService)
	prsHandler.SetSceneBroadcaster(rtmpServer.GetSceneManager())
	prsHandler.RegisterHandlers(dispatcher)

	medalService := appmedal.NewService(statFeatureRepo, gameDataManager, log)
	medalService.SetCharacterReader(characterRepo)
	medalHandler := medalhandler.NewHandler(medalService, log)
	medalHandler.SetItemService(itemService)
	medalHandler.SetCharacterService(charService)
	medalHandler.SetPetService(petService)
	medalHandler.RegisterHandlers(dispatcher)
	itemService.SetMedalGranter(medalService)
	questService.SetMedalGranter(medalService)

	praBuffService := appprabuff.NewService(statFeatureRepo, characterRepo, log)
	praBuffHandler := prabuffhandler.NewHandler(praBuffService, log)
	praBuffHandler.SetItemService(itemService)
	praBuffHandler.SetCharacterService(charService)
	praBuffHandler.RegisterHandlers(dispatcher)

	awakenService := appawaken.NewService(statFeatureRepo, gameDataManager, log)
	awakenService.SetCharacterRepository(characterRepo)
	awakenService.SetItemPort(itemService)
	awakenService.SetProgressionWriter(awakenProgressionAdapter{repo: characterRepo})
	awakenHandler := awakenhandler.NewHandler(awakenService, log)
	awakenHandler.SetStatRefreshDeps(charService, itemService)
	awakenHandler.RegisterHandlers(dispatcher)

	petTalentService := apppettalent.NewService(statFeatureRepo, characterRepo, itemService, gameDataManager, log)
	petTalentHandler := pettalenthandler.NewHandler(petTalentService, log)
	petTalentHandler.SetPetService(petService)
	petTalentHandler.RegisterHandlers(dispatcher)

	petStoneService := apppetstone.NewService(statFeatureRepo, characterRepo, itemService, gameDataManager, log)
	itemService.SetPetStoneGranters(petTalentService, petStoneService)
	petStoneHandler := petstonehandler.NewHandler(petStoneService, log)
	petStoneHandler.SetPetService(petService)
	petStoneHandler.RegisterHandlers(dispatcher)

	fairyService := appfairy.NewService(statFeatureRepo, characterRepo, itemService, gameDataManager, log)
	fairyService.SetCritRates(rateAdapter.FairyCritRates)
	appdungeonrun.SetRareBoxRate(rateAdapter.DungeonRareBoxRate)
	fairyService.SetSkillData(gameDataManager)
	itemService.SetFairyGranter(fairyService)
	fairyHandler := fairyhandler.NewHandler(fairyService, log)
	fairyHandler.SetSceneManager(rtmpServer.GetSceneManager())
	fairyHandler.SetItemService(itemService)
	fairyHandler.SetCharacterService(charService)
	combatService.SetFairySkillProvider(fairyService)
	sceneService.SetFairyVisualProvider(fairyService)
	authHandler.SetFairyVisualProvider(fairyService)
	fairyHandler.RegisterHandlers(dispatcher)
	npcHandler.SetFairyService(fairyService)
	npcHandler.SetScheduleBossService(sbService)

	mysteryTreasureService := appmystre.NewService(statFeatureRepo, log)
	mysteryTreasureService.SetChipBagProvider(runeService)
	mysteryTreasureService.SetGameData(gameDataManager)
	mysteryTreasureService.SetItemBag(itemService)
	itemService.SetMysteryCodexUnlocker(mysteryTreasureService)
	authHandler.SetMysteryTreasureService(mysteryTreasureService)
	itemHandler.SetMysteryTreasureService(mysteryTreasureService)
	mysteryTreasureHandler := mysterytreasurehandler.NewHandler(mysteryTreasureService, runeService, log)
	mysteryTreasureHandler.SetItemService(itemService)
	mysteryTreasureHandler.SetCharacterService(charService)
	mysteryTreasureHandler.SetGameDataManager(gameDataManager)
	mysteryTreasureHandler.RegisterHandlers(dispatcher)

	mysteryExchangeHandler := mysteryexchangehandler.NewHandler(accountRepo, mysteryTreasureService, log)
	mysteryExchangeHandler.SetCharacterService(charService)
	mysteryExchangeHandler.SetInventoryService(itemService)
	mysteryExchangeHandler.SetGameDataManager(gameDataManager)
	mysteryExchangeHandler.RegisterHandlers(dispatcher)

	magicCrystalService := appmagiccrystal.NewService(statFeatureRepo, charService, log)
	magicCrystalHandler := magiccrystalhandler.NewHandler(log)
	magicCrystalHandler.SetService(magicCrystalService)
	magicCrystalHandler.SetItemService(itemService)
	magicCrystalHandler.SetCharacterService(charService)
	magicCrystalHandler.RegisterHandlers(dispatcher)

	heiyaoshiService := appheiyaoshi.NewService(statFeatureRepo, charService, log)
	heiyaoshiHandler := heiyaoshihandler.NewHandler(heiyaoshiService, log)
	heiyaoshiHandler.SetItemService(itemService)
	heiyaoshiHandler.SetCharacterService(charService)
	heiyaoshiHandler.RegisterHandlers(dispatcher)

	soulProgressionAdapter := appsoultrain.NewProgressionAdapter(statFeatureRepo)
	soulTrainService := appsoultrain.NewService(charService, soulProgressionAdapter, gameDataManager)
	soulTrainHandler := soultrainhandler.NewHandler(log)
	soulTrainHandler.SetService(soulTrainService)
	soulTrainHandler.SetCharacterService(charService)
	soulTrainHandler.SetItemService(itemService)
	soulTrainHandler.RegisterHandlers(dispatcher)

	warSpriteService := appwarsprite.NewService(statFeatureRepo, charService, gameDataManager, log)
	warSpriteHandler := warspritehandler.NewHandler(warSpriteService, log)
	warSpriteHandler.SetItemService(itemService)
	warSpriteHandler.RegisterHandlers(dispatcher)

	monsterHeartService := appmonsterheart.NewService(statFeatureRepo, log)
	monsterHeartService.SetCharacterRepository(characterRepo)
	monsterHeartService.SetItemService(itemService)
	monsterHeartService.SetGameDataManager(gameDataManager)
	monsterHeartService.SetRateProvider(rateAdapter)
	itemService.SetMonsterHeartService(monsterHeartService)
	monsterHeartHandler := monsterhearthandler.NewHandler(monsterHeartService, log)
	monsterHeartHandler.SetItemService(itemService)
	monsterHeartHandler.SetCharacterService(charService)
	monsterHeartHandler.RegisterHandlers(dispatcher)
	charService.SetWarSpriteInitializer(warSpriteService)

	starService := appstar.NewService(statFeatureRepo, characterRepo, gameDataManager, log)
	starService.SetItemService(itemService)
	starHandler := starhandler.NewHandler(starService, log)
	starHandler.SetItemService(itemService)
	starHandler.RegisterHandlers(dispatcher)
	authHandler.SetStarService(starService)
	authHandler.SetMagicCrystalService(magicCrystalService)
	authHandler.SetStatFeatureService(statFeatureService)
	authHandler.SetStatFeatureRepository(statFeatureRepo)
	authHandler.SetGameDataManager(gameDataManager)
	authHandler.SetTitleService(titleService)

	astrologyService := appastrology.NewService(statFeatureRepo, characterRepo, log)
	astrologyHandler := astrologyhandler.NewHandler(astrologyService, log)
	astrologyHandler.RegisterHandlers(dispatcher)

	starInstanceService := appstarinstance.NewService(characterRepo, statFeatureRepo, starService, log)
	authHandler.SetStarInstanceService(starInstanceService)
	starInstanceHandler := starinstancehandler.NewHandler(starInstanceService, starService, characterRepo, log)
	starInstanceHandler.SetBattles(combatHandler, gameDataManager)
	starInstanceHandler.RegisterHandlers(dispatcher)
	combatHandler.SetStarInstanceService(starInstanceService)

	mountService := appmount.NewService(statFeatureRepo, characterRepo, gameDataManager, log)
	mountService.SetItemService(itemService)
	itemService.SetMountGranter(mountService)
	mountService.SetRateProvider(rateAdapter)
	authHandler.SetMountService(mountService)
	mountHandler := mounthandler.NewHandler(mountService, log)
	mountHandler.SetStatRefreshDeps(charService, itemService)
	mountHandler.RegisterHandlers(dispatcher)
	mountHandler.SetSceneBroadcaster(rtmpServer.GetSceneManager())
	mountHandler.RegisterRiding(dispatcher, petHandler.BeginMounting, nil)

	lottoService := applotto.NewService(statFeatureRepo, log)
	lottoService.SetItemService(itemService)
	lottoService.SetGameData(gameDataManager)
	lottoService.SetCharRepository(characterRepo)
	authHandler.SetLottoService(lottoService)
	npcHandler.SetLottoService(lottoService)
	itemHandler.SetSummonBattleStarter(npcHandler.StartSummonBattle)
	itemHandler.SetTunnelScrollRunner(npcHandler)
	lottoHandler := lottohandler.NewHandler(lottoService, log)
	lottoHandler.RegisterHandlers(dispatcher)

	soulService := appsoul.NewService(statFeatureRepo, characterRepo, gameDataManager, log)
	soulService.SetPetLookup(petRepo)
	authHandler.SetSoulService(soulService)
	petService.SetSoulProvider(soulService)
	soulHandler := soulhandler.NewHandler(soulService, log)
	soulHandler.SetPetService(petService)
	soulHandler.RegisterHandlers(dispatcher)

	tradeHandler := tradehandler.NewHandler(tradeService, charService, rtmpServer, log)
	tradeHandler.SetAccountRepository(accountRepo)
	tradeHandler.RegisterHandlers(dispatcher)

	socialHandler := socialhandler.NewHandler(socialService, log)
	socialHandler.SetRTMPServer(rtmpServer)
	socialHandler.SetGroupService(groupService)
	socialHandler.RegisterHandlers(dispatcher)

	marriageHandler := marriagehandler.NewHandler(marriageService, log)
	marriageHandler.SetRTMPServer(rtmpServer)
	marriageHandler.SetSwitch(featureSwitch(configStore, featureMarriage))
	marriageHandler.SetTransporter(sceneHandler.TransportPlayer)
	marriageHandler.RegisterHandlers(dispatcher)

	chatHandler := chathandler.NewHandler(charService, itemService, rtmpServer.GetSceneManager(), rtmpServer, gameDataManager, log)
	chatHandler.SetGroupService(groupService)
	chatHandler.SetGuildService(guildService)
	chatHandler.SetSkillService(skillService)
	chatHandler.SetAccountRepository(accountRepo)
	chatHandler.SetModerationStore(socialPhase4Repo)
	chatHandler.SetAnnouncementProvider(configStore)
	chatHandler.RegisterHandlers(dispatcher)

	voiceService := appvoice.NewService(voiceRepo, groupService, log)
	voiceHandler := voicehandler.NewHandler(voiceService, rtmpServer, log)
	voiceHandler.RegisterHandlers(dispatcher)

	explorerMedalService := appexplorermedal.NewService(statFeatureRepo, gameDataManager)
	explorerMedalService.SetCharacterRepository(characterRepo)

	ppveService := apppet.NewPPVEService(statFeatureRepo, characterRepo, log)
	ppveService.SetGameData(gameDataManager)
	ppveService.SetRankProvider(statFeatureRepo)
	ppveService.SetDuelDependencies(petService, combatService)

	activityHandler := NewActivityHandler(itemService, log)
	activityHandler.SetPremiumService(premiumService)
	activityHandler.SetOfflineDelegationService(offlineDelegationService)
	activityHandler.SetBossDailyService(bossDailyService)
	activityHandler.SetCombatService(combatService)
	activityHandler.SetBattleService(battleService)
	activityHandler.SetCharacterRepository(characterRepo)
	activityHandler.SetStatFeatureRepository(statFeatureRepo)
	activityHandler.SetBuffService(buffService)
	activityHandler.SetGameDataManager(gameDataManager)
	activityHandler.SetExplorerMedalService(explorerMedalService)
	activityHandler.SetRTMPServer(rtmpServer)
	activityHandler.SetStartedActivityService(startedActivityService)
	activityHandler.SetEventBus(eventBus)
	activityHandler.SetPPVEService(ppveService)
	activityHandler.SetGuildWarRankRepository(postgres.NewGuildWarRepository(gameDb))
	activityHandler.RegisterHandlers(dispatcher)
	sceneHandler.SetActivityHandler(activityHandler)

	dailySigninRepo := postgres.NewDailySigninRepository(gameDb)
	dailySigninRewardRepo := postgres.NewDailySigninRewardRepository(gameDb)
	dailySigninLuckyTierRepo := postgres.NewDailySigninLuckyTierRepository(gameDb)
	dailySigninService := appdailysignin.NewService(dailySigninRepo, dailySigninRewardRepo, dailySigninLuckyTierRepo, characterRepo, itemService, log)
	dailySigninHandler := dailysigninhandler.NewHandler(dailySigninService, log)
	dailySigninHandler.SetCharacterRepository(characterRepo)
	dailySigninHandler.RegisterHandlers(dispatcher)

	dailyActRepo := postgres.NewDailyActRepository(gameDb)
	dailyActAwardRepo := postgres.NewDailyActAwardRepository(gameDb)
	dailyActService = appactivity.NewDailyActService(
		dailyActRepo,
		dailyActAwardRepo,
		itemService,
		gameDataManager,
		log,
	)
	dailyActService.SetBroadcaster(rtmpServer)
	itemService.SetDailyActPointGranter(dailyActService)
	itemDailyUseRepo := postgres.NewItemDailyUseRepository(gameDb)
	itemService.SetDailyUseLimiter(itemDailyUseRepo)
	npcHandler.SetDailyUseLimiter(itemDailyUseRepo)
	tetCfg := tetConfig(time.Now(), log)
	combatService.SetTetDropConfig(tetCfg)
	festivalService := appfestival.NewService(characterRepo, itemService, petService, gameDataManager, itemDailyUseRepo, playerCache, tetCfg, log)
	npcHandler.SetFestivalService(festivalService)
	npcHandler.SetEventBus(eventBus)
	questService.SetDailyActSpender(dailyActService)
	activityHandler.SetDailyActService(dailyActService)
	npcHandler.SetActivityPoints(dailyActService)
	petArenaHandler.SetPPVEReplayProvider(ppveService)
	petArenaHandler.SetDailyActRecorder(dailyActService)
	astrologyHandler.SetDailyActRecorder(dailyActService)
	eventBus.Register(dailyActService)
	eventBus.Register(appactivity.NewLevelUpActivityPusher(startedActivityService, rtmpServer, log))

	gamedataHandler := gamedatahandler.NewHandler(gameDataManager, itemService, log)
	gamedataHandler.SetGuildService(guildService)
	gamedataHandler.SetPetService(petService)
	gamedataHandler.RegisterHandlers(dispatcher)

	charHandler := characterhandler.NewHandler(charService, log)
	charHandler.SetCharacterRepository(characterRepo)
	charHandler.SetAccountRepository(accountRepo)
	charHandler.SetItemService(itemService)
	charHandler.SetPetService(petService)
	charHandler.SetRTMPServer(rtmpServer)
	charHandler.SetSceneManager(rtmpServer.GetSceneManager())
	charHandler.SetStatFeatureRepo(statFeatureRepo)
	charHandler.SetPhase4ReportFunc(func(charID int64, kind string, payload json.RawMessage) {
		_, _ = socialPhase4Repo.InsertGMReport(context.Background(), charID, kind, payload)
	})
	charHandler.SetEventBus(eventBus)
	charHandler.RegisterHandlers(dispatcher)

	exchangeHandler := exchangehandler.NewHandler(accountRepo, log)
	exchangeHandler.RegisterHandlers(dispatcher)

	stubHandler := stubhandler.NewHandler(log)
	stubHandler.RegisterHandlers(dispatcher)

	onlineCompatHandler := onlinecompathandler.NewHandler(log)
	onlineCompatHandler.RegisterHandlers(dispatcher)

	phase5PVERepo := postgres.NewPhase5PVERepository(gameDb)
	phase5PVPRepo := postgres.NewPhase5PVPRepository(gameDb)
	phase5SunkenMKRepo := postgres.NewPhase5SunkenMagicKingRepository(gameDb)
	p5ItemAdapter := phase5ItemAdapter{itemSvc: itemService, gameData: gameDataManager, rtmpServer: rtmpServer}
	rewardDelivery := apprewards.NewDelivery(p5ItemAdapter, log)

	combatHandler.SetStatFeatureRepo(statFeatureRepo)
	giftCodeRepo := postgres.NewGiftCodeRepository(gameDb)
	giftCodeService := appgiftcode.NewService(giftCodeRepo, charService, itemService, gameDataManager, log)
	giftCodeService.SetGuildContribSync(guildService)
	giftCodeService.SetPlayerSaver(playerCache)
	combatHandler.SetGiftCodeService(giftCodeService)

	pkRoomService := apppk.NewRoomService(phase5PVPRepo, characterRepo, log)
	combatService.SetTeamPVPEndRecorder(pkRoomService)
	pkRoomService.SetTeamPVPSettlementNotifier(func(settlements []apppk.TeamPVPSettlement) {
		for _, s := range settlements {
			if conn := rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(s.CharID, 10)); conn != nil {
				_ = conn.SendCallback("onUPP", map[string]interface{}{
					"threePvpPoint": float64(s.Tokens),
				})
				if s.IsWinner {
					_ = conn.SendCallback("onSystemSay", fmt.Sprintf("Thắng đấu đội 3v3! Điểm: %d (+%d Điểm 3v3)", s.NewScore, s.Tokens))
				} else {
					_ = conn.SendCallback("onSystemSay", fmt.Sprintf("Kết thúc đấu đội 3v3! Điểm: %d (+%d Điểm 3v3)", s.NewScore, s.Tokens))
				}
			}
		}
	})
	pkHandler.SetRoomService(pkRoomService)
	pkHandler.SetReplayProvider(combatService.GetBattleReplay)
	pkHandler.SetSceneManager(rtmpServer.GetSceneManager())
	pkHandler.SetSceneTransporter(sceneHandler)

	worldBossService := appworldboss.NewService(phase5PVERepo, characterRepo, buffService, log)
	worldBossService.SetRateProvider(rateAdapter)
	worldBossService.SetItemGranter(rewardDelivery)
	worldBossService.SetStrictWindowProvider(configStore.WorldBossStrictWindow)
	worldBossService.SetBroadcaster(rtmpServer)
	worldBossHandler := worldbosshandler.NewHandler(worldBossService, rtmpServer.GetSceneManager(), buffService)
	worldBossHandler.SetItemService(itemService)
	worldBossHandler.SetSceneTransporter(sceneHandler)
	worldBossHandler.RegisterHandlers(dispatcher)

	bloodyBattleService := appbloodybattle.NewService(phase5PVERepo, characterRepo, log)
	bloodyBattleService.SetBroadcaster(rtmpServer)
	bloodyBattleService.SetStrictWindowProvider(configStore.WorldBossStrictWindow)
	combatService.SetBloodyBattleRecorder(bloodyBattleService)
	bloodyBattleHandler := bloodybattlehandler.NewHandler(bloodyBattleService, rtmpServer.GetSceneManager())
	bloodyBattleHandler.SetSceneTransporter(sceneHandler)
	bloodyBattleHandler.RegisterHandlers(dispatcher)

	instanceService := appinstance.NewService(statFeatureRepo, characterRepo, rewardDelivery, log)
	instanceService.SetItemService(itemService)
	instanceService.SetSafePointResolver(sceneService.GetSafePoint)
	instanceService.SetDailyActRecorder(dailyActService.RecordTask)
	portraitOf := func(classID, gender int) int64 {
		classData := gameDataManager.GetClass(classID)
		if classData == nil {
			return 0
		}
		if gender == 1 {
			return int64(classData.IconCodeFemale)
		}
		return int64(classData.IconCodeMale)
	}
	instanceService.SetPortraitResolver(portraitOf)
	corridorService := appstagerun.NewCorridorService(instanceService.StateStore(), itemService)
	corridorService.SetLogger(log)
	stageDispatcher := appstagerun.NewDispatcher()
	stageDispatcher.Register(appstagerun.StageCorridor, corridorService.OnStageBattleEnd)
	stageDispatcher.Register(appstagerun.StageNineFloor, instanceService.OnNineFloorBattleEnd)
	stageDispatcher.Register(appstagerun.StageTrials, instanceService.OnTrialsBattleEnd)
	combatService.SetStageBattleRecorder(stageDispatcher)
	instanceHandler := instancehandler.NewHandler(instanceService, characterRepo, rtmpServer.GetSceneManager(), combatHandler.WatchBattle)
	instanceHandler.SetSceneTransporter(sceneHandler)
	instanceHandler.SetDailyActRecorder(dailyActService)
	instanceHandler.SetStageCombatStarter(combatHandler)
	instanceHandler.SetGameDataManager(gameDataManager)
	instanceHandler.SetItemService(itemService)
	instanceHandler.SetCorridorService(corridorService)
	instanceHandler.SetLogger(log)
	instanceHandler.RegisterHandlers(dispatcher)
	combatHandler.SetStagePlayEndHook(instanceHandler)
	npcHandler.SetCorridorService(corridorService)
	npcHandler.SetStageCombatStarter(combatHandler)
	npcHandler.SetTrialsTrainerHandler(instanceHandler)

	dungeonRunRepo := postgres.NewDungeonRunRepository(gameDb)
	dungeonRunService := appdungeonrun.NewService(dungeonRunRepo)
	dungeonRunService.SetLogger(log)
	dungeonRunService.SetDailyTaskRecorder(func(ctx context.Context, charID int64, taskID string) error {
		return dailyActService.RecordTask(ctx, charID, taskID, 1)
	})
	if loadedRuns, err := dungeonRunService.LoadActiveRuns(context.Background()); err != nil {
		log.Error("Failed to load active dungeon runs on startup", zap.Error(err))
	} else {
		log.Info("Loaded active dungeon runs on startup", zap.Int("count", loadedRuns))
	}
	dungeonRewardService := instancehandler.NewDungeonRewardService(dungeonRunService, charService, itemService, log)
	dungeonLifecycle := instancehandler.NewDungeonLifecycle(dungeonRunService, charService, sceneService, rtmpServer.GetSceneManager(), rtmpServer, log)
	dungeonLifecycle.SetRewardFlusher(dungeonRewardService)
	instanceHandler.SetDungeonLifecycle(dungeonLifecycle, dungeonRewardService)
	rtmpServer.GetSceneManager().SetInstanceHooks(dungeonRunService.IsRunMap, dungeonLifecycle.OnSceneLeaveRun)
	npcHandler.SetDungeonRunService(dungeonRunService)
	npcHandler.SetDungeonChestPayer(dungeonRewardService)
	npcHandler.SetVitalsChanger(func(ctx context.Context, charID int64, change func(petID int64, hp, maxHP int) int) error {
		return combatHandler.ChangeVitals(ctx, charID, change)
	})
	sceneHandler.SetDungeonRuns(dungeonRunService)
	sceneHandler.SetCharacterNPCFilter(dungeonRunService)
	dungeonLifecycle.SetNPCListPusher(sceneHandler)
	sceneHandler.SetDungeonSpawns(dungeonRunService)
	dungeonLifecycle.SetSpawnPayloader(sceneHandler)
	combatService.SetMapBattleRecorder(dungeonLifecycle)
	combatService.SetMapExpMultiEnabled(appdungeonrun.IsMapExpMultiEnabled)
	combatService.SetLootRateRule(appdungeonrun.WarSpaceLootRate)
	questHandler.SetDungeonRuns(dungeonRunService)
	autoDungeonService := appautodungeon.NewService(statFeatureRepo, characterRepo, dungeonRunRepo, dungeonRunService, itemService, gameDataManager, log)
	questHandler.SetAutoDungeonService(autoDungeonService)
	groupHandler.SetDungeonGroupHooks(dungeonLifecycle)
	authHandler.SetDungeonLineLeaveHook(dungeonLifecycle)
	eventBus.Register(dungeonRunService)
	dungeonLevelLookup := func(c context.Context, cid int64) int {
		if ch, err := charService.GetByID(c, cid); err == nil && ch != nil {
			return ch.Level
		}
		return 0
	}
	for _, spec := range appdungeonrun.AllSpecs() {
		stageDispatcher.Register(spec.StageKey, func(ctx context.Context, ev appcombat.StageBattleResult) {
			dungeonRunService.OnStageBattleEnd(ctx, ev, dungeonLevelLookup, nil)
		})
	}
	var zombieLairHandler *zombielairhandler.Handler
	authHandler.SetStagePreLoginHook(func(ctx *rtmp.RPCContext, char *domainchar.Character) {
		instanceHandler.FlushStagePendingOnLogin(ctx, char)
		if zombieLairHandler != nil {
			zombieLairHandler.OnPreLogin(ctx, char)
		}
		dungeonLifecycle.HandlePreLogin(ctx, char)
	})

	crossPKService := appcrosspk.NewService(phase5PVPRepo, characterRepo, statFeatureRepo, rewardDelivery, log)
	crossPKHandler := crosspkhandler.NewHandler(crossPKService, groupService, rtmpServer, rtmpServer.GetSceneManager(), combatService.GetBattleReplay)
	crossPKHandler.SetSceneTransporter(sceneHandler)
	crossPKHandler.RegisterHandlers(dispatcher)

	sunkenService := appsunken.NewService(dungeonRunService, postgres.NewSunkenWeeklyRepository(gameDb), phase5SunkenMKRepo, charService, gameDataManager, log)
	if route := os.Getenv("SUNKEN_TEST_ROUTE"); route != "" {
		if err := sunkenService.SetTestRoute(route); err != nil {
			log.Error("SUNKEN_TEST_ROUTE ignored, floors stay random", zap.String("route", route), zap.Error(err))
		} else {
			log.Warn("SUNKEN_TEST_ROUTE is set: every new Sunken City run uses these floors", zap.String("route", route))
		}
	}
	sunkenHandler := sunkenhandler.NewHandler(sunkenhandler.Deps{
		City: sunkenService, Runs: dungeonRunService, Groups: groupService, Chars: charService, Items: itemService, Gifts: rewardDelivery,
		Titles: titleService, Battles: combatHandler, Scenes: sceneHandler, Places: sceneService, Server: rtmpServer, Logger: log,
	})
	sunkenHandler.RegisterHandlers(dispatcher)
	stageDispatcher.Register(appsunken.StageKey, sunkenHandler.OnStageBattleEnd)
	npcHandler.AddSpawnRunner(appsunken.DungeonKey, sunkenHandler)
	skyParkHandler := skyparkhandler.NewHandler(skyparkhandler.Deps{
		Park: appskypark.NewService(dungeonRunService, postgres.NewSkyParkRepository(gameDb), charService, gameDataManager, log), Runs: dungeonRunService,
		Groups: groupService, Chars: charService, Items: itemService, Achievements: achievementService, Battles: combatHandler, Scenes: sceneHandler,
		Places: sceneService, Server: rtmpServer, Logger: log,
	})
	skyParkHandler.RegisterHandlers(dispatcher)
	stageDispatcher.Register(appskypark.StageKey, skyParkHandler.OnStageBattleEnd)
	npcHandler.AddSpawnRunner(appskypark.DungeonKey, skyParkHandler)
	npcHandler.SetSkyPark(skyParkHandler)

	towerService := apptower.NewService(dungeonRunService, postgres.NewTowerRepository(gameDb), gameDataManager, log)
	instanceService.SetTowerRecords(towerService)
	towerHandler := towerhandler.NewHandler(towerhandler.Deps{
		Tower: towerService, Runs: dungeonRunService, Groups: groupService, Chars: charService, Items: itemService, Battles: combatHandler,
		Scenes: sceneHandler, Places: sceneService, Reset: instanceHandler, Data: gameDataManager, Server: rtmpServer, Logger: log,
	})
	stageDispatcher.Register(apptower.StageKey, towerHandler.OnStageBattleEnd)
	npcHandler.AddSpawnRunner(apptower.DungeonKey, towerHandler)
	npcHandler.SetTowerDesk(towerHandler)
	mazeHandler := mazehandler.NewHandler(mazehandler.Deps{
		Maze: appmaze.NewService(dungeonRunService, statFeatureRepo, gameDataManager, log), Runs: dungeonRunService, Groups: groupService,
		Chars: charService, Items: itemService, Battles: combatHandler, Scenes: sceneHandler, Places: sceneService, Rewards: dungeonRewardService,
		Medals: medalService, Daily: dailyActService, Data: gameDataManager, Server: rtmpServer, Logger: log,
	})
	mazeHandler.RegisterHandlers(dispatcher)
	stageDispatcher.Register(appmaze.StageKey, mazeHandler.OnStageBattleEnd)
	npcHandler.AddSpawnRunner(appmaze.DungeonKey, mazeHandler)
	zombieLairCfg := appzombielair.DefaultConfig()
	if os.Getenv("ZOMBIE_LAIR_TEST_OPEN") == "1" {
		zombieLairCfg.TestOpen = true
		log.Warn("ZOMBIE_LAIR_TEST_OPEN=1 is set: Sào Huyệt Cương Thi is forced open outside schedule")
	}
	zombieLairService := appzombielair.NewService(appzombielair.Deps{
		Runs: dungeonRunService, Chars: charService, Items: itemService, Pets: petService, Daily: itemDailyUseRepo,
		Data: gameDataManager, Cfg: zombieLairCfg, Logger: log,
	})
	zombieLairHandler = zombielairhandler.NewHandler(zombielairhandler.Deps{
		Lair: zombieLairService, Runs: dungeonRunService, Groups: groupService, Chars: charService, Items: itemService,
		Battles: combatHandler, Scenes: sceneHandler, Places: sceneService, Data: gameDataManager, Server: rtmpServer,
		OpenShop: npcHandler.OpenShop, Logger: log,
	})
	shopService.AddShopGate(appzombielair.ShopID, zombieLairService.IsOpen)
	npcHandler.SetZombieLair(zombieLairHandler)
	angelService := appangel.NewService(appangel.Deps{
		Data: gameDataManager, Quests: questRepo, Daily: itemDailyUseRepo, Logger: log,
	})
	if rawRate := os.Getenv("ANGEL_TEST_RATE"); rawRate != "" {
		if err := angelService.SetTestRate(rawRate); err != nil {
			log.Error("ANGEL_TEST_RATE ignored, encounter rate stays default", zap.String("rate", rawRate), zap.Error(err))
		} else {
			log.Warn("ANGEL_TEST_RATE is set: Angel Blessing encounter rate overridden", zap.String("rate", rawRate))
		}
	}
	combatService.SetAngelEncounterRoller(angelService)
	questService.SetAngelQuestGate(angelService)
	angelHandler := angelhandler.NewHandler(angelhandler.Deps{
		Angel: angelService, Quests: questService, Callbacks: questHandler, Battles: combatHandler,
		Data: gameDataManager, Server: rtmpServer, Logger: log,
	})
	npcHandler.SetAngelBlessing(angelHandler)
	sceneHandler.AddEventSpawns(zombieLairHandler)
	npcHandler.AddSpawnRunner(appzombielair.DungeonKey, zombieLairHandler)
	stageDispatcher.Register(appzombielair.StageKey, zombieLairHandler.OnStageBattleEnd)
	dungeonLifecycle.SetLeaveHook(func(run *appdungeonrun.Run, charID int64) {
		mazeHandler.OnLeave(run, charID)
		zombieLairHandler.OnLeave(run, charID)
	})
	dungeonLifecycle.SetPreLoginCloseHook(zombieLairHandler.OnPreLoginClose)
	dungeonLifecycle.SetStepOutHook(sunkenHandler.OnStepOut)
	var demonHallHandler *demonhallhandler.Handler
	var expeditionHandler *expeditionhandler.Handler
	var guildWarHandler *guildwarhandler.Handler
	var treasureHuntHandler *treasurehunthandler.Handler
	var mirageHandler *miragehandler.Handler
	var achillesHandler *achilleshandler.Handler
	var asuraHandler *asurahandler.Handler
	expirySweeper := itemhandler.NewExpirySweeper(rtmpServer, itemHandler, log)
	expirySweeper.SetPetPurger(petService)
	expirySweeper.SetMountPurger(mountService)
	expirySweeper.SetInBattleCheck(combatHandler.IsCharacterInBattle)
	combatHandler.SetPostBattleClearHook(func(ctx context.Context, charID int64) {
		sunkenHandler.AfterBattle(ctx, charID)
		skyParkHandler.AfterBattle(ctx, charID)
		towerHandler.AfterBattle(ctx, charID)
		mazeHandler.AfterBattle(ctx, charID)
		demonHallHandler.AfterBattle(ctx, charID)
		expeditionHandler.AfterBattle(ctx, charID)
		guildWarHandler.AfterBattle(ctx, charID)
		treasureHuntHandler.AfterBattle(ctx, charID)
		mirageHandler.AfterBattle(ctx, charID)
		achillesHandler.AfterBattle(ctx, charID)
		asuraHandler.AfterBattle(ctx, charID)
		zombieLairHandler.AfterBattle(ctx, charID)
		angelHandler.AfterBattle(ctx, charID)
		dungeonLifecycle.FlushPendingEvictAfterBattle(ctx, charID)
		expirySweeper.SweepCharacterByID(ctx, charID)
	})
	authHandler.SetStageLoginHook(func(ctx *rtmp.RPCContext, char *domainchar.Character) {
		instanceHandler.HandleStageLogin(ctx, char)
		dungeonLifecycle.HandlePostLogin(ctx, char)
		sunkenHandler.OnLogin(ctx, char.ID)
		skyParkHandler.OnLogin(ctx, char.ID)
		towerHandler.OnLogin(char.ID)
		mazeHandler.OnLogin(char.ID)
		demonHallHandler.OnLogin(char.ID)
		expeditionHandler.OnLogin(char.ID)
		zombieLairHandler.OnLogin(char.ID)
	})

	fishingService := appfishing.NewService(appfishing.Deps{
		Store: postgres.NewFishingRepository(gameDb), Chars: charService, Items: itemService, Buffs: buffService, Skills: skillService,
		Titles: titleService, Achievements: achievementService, Data: gameDataManager, Logger: log,
	})
	fishingHandler := fishinghandler.NewHandler(fishinghandler.Deps{
		Contest: fishingService, Items: itemService, Scenes: sceneHandler, Places: sceneService, Data: gameDataManager,
		Levels: eventBus, Server: rtmpServer, OpenShop: npcHandler.OpenShop, Logger: log,
	})
	itemService.SetFishingContestGate(fishingService)
	shopService.SetFishingContestDesk(fishingService)
	npcHandler.SetFishingContest(fishingHandler)
	sceneHandler.AddEventSpawns(fishingHandler)

	goldDiggingService := appgolddigging.NewService(postgres.NewGoldDiggingRepository(gameDb), charService, itemService, log)
	golddigginghandler.NewHandler(goldDiggingService, itemService).RegisterHandlers(dispatcher)

	magicKingService := appmagicking.NewService(phase5SunkenMKRepo, characterRepo, petRepo, rewardDelivery, log)
	magicKingHandler := magickinghandler.NewHandler(magicKingService, rtmpServer.GetSceneManager())
	magicKingHandler.SetSceneTransporter(sceneHandler)
	magicKingHandler.RegisterHandlers(dispatcher)

	phase6aSTHRepo := postgres.NewPhase6ASTHRepository(gameDb)

	sthService := appsth.NewService(phase6aSTHRepo, statFeatureRepo, characterRepo, gameDataManager, rewardDelivery, log)
	sthHandler := sthhandler.NewHandler(sthService, rtmpServer)
	sthHandler.SetGroupService(groupService)
	sthHandler.RegisterHandlers(dispatcher)

	phase6bMinigameRepo := postgres.NewPhase6BMinigameRepository(gameDb)
	minigameService := appminigame.NewService(statFeatureRepo, characterRepo, phase6bMinigameRepo, gameDataManager, rewardDelivery, log)
	minigameHandler := minigamehandler.NewHandler(minigameService, rtmpServer.GetSceneManager())
	minigameHandler.SetSceneTransporter(sceneHandler)
	minigameHandler.SetDailyActRecorder(dailyActService)
	minigameHandler.RegisterHandlers(dispatcher)

	magicPartyHandler := magicpartyhandler.NewHandler(magicpartyhandler.Deps{
		Party: appmagicparty.New(appmagicparty.Deps{Store: postgres.NewMagicPartyRepository(gameDb), Items: itemService, Logger: log}),
		Bag:   itemService, Data: gameDataManager, Logger: log,
	})
	magicPartyHandler.RegisterHandlers(dispatcher)
	sceneHandler.AddEventSpawns(magicPartyHandler)

	phase6cEventsRepo := postgres.NewPhase6CEventsRepository(gameDb)
	flopPassService := appflop.NewService(statFeatureRepo, characterRepo, phase6cEventsRepo, rewardDelivery, log)
	flopPassService.SetRankLister(flopPassRankAdapter{repo: phase6cEventsRepo})
	flopPassHandler := floppasshandler.NewHandler(flopPassService)
	flopPassHandler.RegisterHandlers(dispatcher)

	rankingStore := postgres.NewRankingRepository(gameDb)
	phase6EventsService := appphase6events.NewService(statFeatureRepo, characterRepo, phase6cEventsRepo, gameDataManager, rewardDelivery, log)
	phase6EventsService.SetFailureNotifier(p5ItemAdapter.noteNotDelivered)
	phase6EventsService.SetActivityLister(startedActivityService)
	phase6EventsService.SetItemConsumer(p5ItemAdapter)
	phase6EventsService.SetRankingProvider(phase6RankingAdapter{store: rankingStore})
	phase6EventsService.SetDailyActivityProvider(dailyActService)
	phase6EventsService.SetConfigProvider(configStore)
	authHandler.SetReturnLoginRecorder(phase6EventsService)
	activityHandler.SetConsumeTotalProvider(phase6EventsService)
	shopHandler.SetTreasureOffers(phase6EventsService)
	activityHandler.SetShowTimeProvider(socialService)
	activityHandler.SetNineBossRankProvider(nineBossRankAdapter{store: rankingStore})
	phase6EventsHandler := phase6eventshandler.NewHandler(phase6EventsService)
	phase6EventsHandler.SetItemService(itemService)
	phase6EventsHandler.SetCharacterService(charService)
	phase6EventsHandler.RegisterHandlers(dispatcher)

	mailRepo := postgres.NewMailRepository(gameDb)
	mailService := appmail.NewService(mailRepo, characterRepo, itemService, gameDataManager, log)
	bloodyBattleService.SetMailSender(mailService)
	mailHandler := mailhandler.NewHandler(mailService, log)
	mailHandler.SetAccountRepository(accountRepo)
	mailHandler.SetRTMPServer(rtmpServer)
	mailHandler.SetGameDataManager(gameDataManager)
	mailHandler.SetItemService(itemService)
	mailHandler.RegisterHandlers(dispatcher)
	rewardDelivery.SetMailer(mailService, p5ItemAdapter.mailNotifier(mailHandler))
	marriageService.SetInvitationDelivery(rewardDelivery)

	starInstanceService.SetShardDelivery(p5ItemAdapter, mailService)

	demonHallHandler = demonhallhandler.NewHandler(demonhallhandler.Deps{
		Hall: appdemonhall.New(appdemonhall.Deps{
			Store: postgres.NewDemonHallRepository(gameDb), Chars: charService, Items: itemService, Medals: medalService,
			Achievements: achievementService, Mail: mailService, Creatures: gameDataManager, Logger: log,
		}),
		Chars: charService, Items: itemService, Groups: groupService, Battles: combatHandler, Scenes: sceneHandler, Places: sceneService,
		Data: gameDataManager, Levels: eventBus, Server: rtmpServer, Logger: log,
	})
	stageDispatcher.Register(appdemonhall.StageKey, demonHallHandler.OnStageBattleEnd)
	npcHandler.SetDemonHall(demonHallHandler)
	sceneHandler.AddEventSpawns(demonHallHandler)

	guildWarHandler = guildwarhandler.NewHandler(guildwarhandler.Deps{
		War: appguildwar.New(appguildwar.Deps{
			Store: postgres.NewGuildWarEventRepository(gameDb), Chars: charService, Items: itemService, Guilds: guildService,
			Titles: titleService, Channels: func() []int { return channelIDs(guildWarLines(configStore)) }, Logger: log,
		}),
		Chars: charService, Items: itemService, Groups: groupService, Guilds: guildService, Fights: pkHandler, Battles: combatHandler,
		Healer: npcHandler, Scenes: sceneHandler, Places: sceneService, Data: gameDataManager, Levels: eventBus,
		Lines: func() []guildwarhandler.Line { return guildWarLines(configStore) }, Server: rtmpServer, Logger: log,
	})
	treasureHuntHandler = treasurehunthandler.NewHandler(treasurehunthandler.Deps{
		Hunt: apphunt.New(apphunt.Deps{
			Store: postgres.NewTreasureHuntRepository(gameDb), Chars: charService, Items: itemService, Pets: petService, Mail: mailService,
			Data: gameDataManager, Logger: log,
		}),
		Chars: charService, Items: itemService, Buffs: buffService, Groups: groupService, Duels: pkHandler, Battles: combatHandler,
		Healer: npcHandler, Scenes: sceneHandler, Places: sceneService, Data: gameDataManager,
		Lines: func() []treasurehunthandler.Line { return treasureHuntLines(configStore) }, Server: rtmpServer, Logger: log,
	})
	stageDispatcher.Register(apphunt.StageKey, treasureHuntHandler.OnStageBattleEnd)
	npcHandler.SetTreasureHunt(treasureHuntHandler)
	sceneHandler.AddEventSpawns(treasureHuntHandler)
	achillesHandler = achilleshandler.NewHandler(achilleshandler.Deps{
		Arena: appachilles.New(appachilles.Deps{
			Store: postgres.NewAchillesRepository(gameDb), Chars: charService, Items: itemService, Achievements: achievementService, Logger: log,
		}),
		Chars: charService, Items: itemService, Buffs: buffService, Groups: groupService, Duels: pkHandler, Battles: combatHandler, Healer: npcHandler,
		Scenes: sceneHandler, Places: sceneService, Data: gameDataManager, Lines: func() []achilleshandler.Line { return achillesLines(configStore) },
		Server: rtmpServer, Logger: log,
	})
	npcHandler.SetAchilles(achillesHandler)
	pkHandler.SetAchilles(achillesHandler)
	asuraHandler = asurahandler.NewHandler(asurahandler.Deps{
		War:   appasura.New(appasura.Deps{Store: postgres.NewAsuraRepository(gameDb), Items: itemService, Data: gameDataManager, Logger: log}),
		Chars: charService, Bag: itemService, Groups: groupService, Duels: pkHandler, Battles: combatHandler, Healer: npcHandler, Scenes: sceneHandler,
		Places: sceneService, Data: gameDataManager, Daily: dailyActService, Closed: closedToTravel,
		Lines: func() []asurahandler.Line { return asuraLines(configStore) }, Server: rtmpServer, Logger: log,
	})
	asuraHandler.RegisterHandlers(dispatcher)
	stageDispatcher.Register(appasura.StageKey, asuraHandler.OnStageBattleEnd)
	npcHandler.SetAsura(asuraHandler)
	pkHandler.SetAsura(asuraHandler)
	dispatcher.SetForbids(func(ctx *rtmp.RPCContext) bool { return achillesHandler.Forbids(ctx) || asuraHandler.Forbids(ctx) })
	mirageHandler = miragehandler.NewHandler(miragehandler.Deps{
		Maze: appmirage.New(appmirage.Deps{
			Store: postgres.NewMirageRepository(gameDb), Chars: charService, Items: itemService, Achievements: achievementService, Mail: mailService,
			Buffs: buffService, Data: gameDataManager, Logger: log,
		}),
		Chars: charService, Items: itemService, Buffs: buffService, Groups: groupService, Battles: combatHandler, Healer: npcHandler, Scenes: sceneHandler,
		Places: sceneService, Data: gameDataManager, Levels: eventBus, Lines: func() []miragehandler.Line { return mirageLines(configStore) },
		Server: rtmpServer, Logger: log,
	})
	stageDispatcher.Register(appmirage.StageKey, mirageHandler.OnStageBattleEnd)
	npcHandler.SetMirage(mirageHandler)
	sceneHandler.AddEventSpawns(mirageHandler)
	itemHandler.SetMazeCharms(mirageHandler)
	sthHandler.SetMaze(mirageHandler)
	combatService.SetPVPEndObserver(everyPVPEnd(guildWarHandler.OnPVPEnd, treasureHuntHandler.OnPVPEnd, achillesHandler.OnPVPEnd, asuraHandler.OnPVPEnd))
	pkHandler.SetFieldWar(guildWarHandler)
	npcHandler.SetGuildWar(guildWarHandler)
	guildService.SetWarGate(guildWarHandler.AtWar)
	sceneHandler.AddEventSpawns(guildWarHandler)

	expeditionHandler = expeditionhandler.NewHandler(expeditionhandler.Deps{
		War: appexpedition.New(appexpedition.Deps{
			Store: postgres.NewExpeditionRepository(gameDb), Chars: charService, Items: itemService, Attempts: appstagerun.NewStateStore(statFeatureRepo),
			Stones: petTalentService, Mail: mailService, Data: gameDataManager, Portrait: portraitOf, Logger: log,
		}),
		Chars: charService, Items: itemService, Groups: groupService, Battles: combatHandler, Data: gameDataManager, Levels: eventBus,
		Server: rtmpServer, Logger: log,
	})
	expeditionHandler.RegisterHandlers(dispatcher)
	stageDispatcher.Register(appexpedition.StageKey, expeditionHandler.OnStageBattleEnd)

	warSpaceHandler := warspacehandler.NewHandler(warspacehandler.Deps{
		Space: warSpace,
		Workshop: &appwarspace.Workshop{Items: itemService, Pets: petService, Name: func(id int) string {
			if tpl := gameDataManager.GetItem(id); tpl != nil {
				return tpl.Name
			}
			return strconv.Itoa(id)
		}},
		Battles: combatHandler, Enemies: combatService, Doors: npcHandler, Data: gameDataManager, Server: rtmpServer, Logger: log,
	})
	npcHandler.SetEntryBuffs(buffService)
	npcHandler.SetWarSpace(warSpaceHandler)
	sceneHandler.AddEventSpawns(warSpaceHandler)
	if sbService != nil {
		sbService.SetKillObserver(warSpaceHandler.OnBossKilled)
	}

	auctionRepo := postgres.NewAuctionRepository(gameDb)
	auctionService := appauction.NewService(auctionRepo, characterRepo, itemService, mailService, gameDataManager, log)
	auctionService.SetPlayerPersister(playerCache)
	auctionHandler := auctionhandler.NewHandler(auctionService, log)
	auctionHandler.SetItemService(itemService)
	auctionHandler.RegisterHandlers(dispatcher)
	npcHandler.SetAuctionProvider(auctionHandler)
	gamedataHandler.SetAuctionItemViewer(auctionService)

	auctionSweepCtx, auctionSweepCancel := context.WithCancel(context.Background())
	defer auctionSweepCancel()
	go func() {
		runSweep := func() {
			sCtx, sCancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer sCancel()
			if swept, err := auctionService.SweepExpired(sCtx, 50); err != nil {
				log.Warn("Auction expired sweep failed", zap.Error(err))
			} else if swept > 0 {
				log.Info("Swept expired auction listings", zap.Int("count", swept))
			}
		}
		guard.Do(log, "auction sweep", runSweep)
		guard.Every(auctionSweepCtx, log, "auction sweep", 5*time.Minute, runSweep)
	}()

	eventLifecycleScheduler := appevents.NewLifecycleScheduler(worldBossService, bloodyBattleService, magicKingService, log)
	eventLifecycleScheduler.SetDXDLifecycle(appinstance.NewDXDLifecycle(instanceService, rtmpServer))
	eventLifecycleScheduler.SetDungeonRunLifecycle(dungeonLifecycle)
	eventLifecycleScheduler.SetFishingLifecycle(fishingHandler)
	eventLifecycleScheduler.SetTrialsLifecycle(&trialsTimeoutAdapter{
		svc:        instanceService,
		rtmpServer: rtmpServer,
		inBattle:   combatHandler.IsCharacterInBattle,
	}, instanceHandler.EvictTimedOutTrialsPlayer)
	lifecycleCtx, lifecycleCancel := context.WithCancel(context.Background())
	defer lifecycleCancel()
	eventLifecycleScheduler.Start(lifecycleCtx)
	expirySweeper.Run(lifecycleCtx)
	go sunkenHandler.Run(lifecycleCtx)
	go skyParkHandler.Run(lifecycleCtx)
	go zombieLairHandler.Run(lifecycleCtx)
	go demonHallHandler.Run(lifecycleCtx)
	go guildWarHandler.Run(lifecycleCtx)
	go treasureHuntHandler.Run(lifecycleCtx)
	go mirageHandler.Run(lifecycleCtx)
	go achillesHandler.Run(lifecycleCtx)
	go asuraHandler.Run(lifecycleCtx)
	go warSpaceHandler.Run(lifecycleCtx)

	rankingHandler := rankinghandler.NewHandler(log)
	rankingHandler.SetRankingStore(rankingStore)
	rankingHandler.SetClimb(mirageHandler.Ranking)
	rankingHandler.RegisterHandlers(dispatcher)

	socialService.SetOnlineChecker(rtmpServer)
	marriageService.SetOnlineChecker(rtmpServer)

	serverErr := make(chan error, 1)
	go func() {
		if err := rtmpServer.Start(); err != nil {
			serverErr <- err
		}
	}()

	rtmpServer.SetWSAllowedOrigins(cfg.AdminHTTP.ParsedWSAllowedOrigins())

	adminServer := adminhttp.NewServer(cfg.AdminHTTP, cfg.Server.Environment, log, rtmpServer, playerCache, characterRepo, characterRepo, playerCache, sceneHandler, itemRepo, itemRepo, itemService, petRepo, playerCache, statFeatureRepo, relationshipRepo, startedActivityService)
	adminServer.SetGameDataReloader(gameDataManager)
	adminServer.SetConfigReloader(configStore)
	adminServer.SetStatRefresher(itemService)
	adminServer.SetPetGranter(petService)
	adminServer.SetTitleGranter(titleService)
	adminServer.SetMedalManager(medalService)
	adminServer.SetActivePetReader(petService)
	adminServer.SetVoiceProvider(voiceService)
	adminServer.SetWebSocketHandler(rtmpServer)
	live := liveData{log: log, gameData: gameDataManager, bossLoot: bossLootService, bosses: sbCache, bossRepo: sbConfigRepo, server: rtmpServer}
	adminServer.SetOnGameDataReload(live.refreshCopies)
	configStore.SetGameDataHandler(live.reload)
	adminErr := make(chan error, 1)
	go func() {
		if err := adminServer.Start(); err != nil {
			adminErr <- err
		}
	}()

	log.Info("Monolith server started",
		zap.String("rtmp_address", cfg.RTMP.Address()),
		zap.String("public_http_address", cfg.AdminHTTP.Address()),
		zap.String("admin_http_address", cfg.AdminHTTP.AdminAddress()))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		log.Info("Received shutdown signal")
	case err := <-serverErr:
		log.Error("Server error", zap.Error(err))
	case err := <-adminErr:
		log.Error("Admin HTTP server error", zap.Error(err))
	}

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := rtmpServer.Stop(); err != nil {
		log.Error("Error stopping RTMP server", zap.Error(err))
	}

	lifecycleCancel()
	eventLifecycleScheduler.Stop()
	battleService.Stop()
	adminServer.Stop()
	playerCache.FlushAndStopAllHotStates(ctx)
	centerService.Stop()

	if err := authDb.HealthCheck(ctx); err != nil {
		log.Warn("Auth database health check failed on shutdown", zap.Error(err))
	}
	if err := gameDb.HealthCheck(ctx); err != nil {
		log.Warn("Game database health check failed on shutdown", zap.Error(err))
	}

	log.Info("Server stopped")
}

type awakenProgressionAdapter struct {
	repo domainchar.Repository
}

func (a awakenProgressionAdapter) UpsertCharacterAwakenProgression(ctx context.Context, charID int64, awakenLevel, awakenPoints, awakenPointsUsed int) error {
	c, err := a.repo.FindByID(ctx, charID)
	if err != nil {
		return err
	}
	if c == nil {
		return fmt.Errorf("awaken progression: character %d not found", charID)
	}
	c.AwakenLevel = awakenLevel
	c.AwakenPoints = awakenPoints
	c.AwakenPointsUsed = awakenPointsUsed
	return a.repo.Update(ctx, c)
}

type guildMembershipAdapter struct {
	guildService *appguild.Service
}

func (a guildMembershipAdapter) IsInGuild(ctx context.Context, characterID int64) (bool, error) {
	g, err := a.guildService.GetGuildByMember(ctx, characterID)
	if err != nil {
		return false, err
	}
	return g != nil, nil
}

func (a guildMembershipAdapter) GrantGuildLoopReward(ctx context.Context, characterID int64, guildExp, guildFunds, personalContrib int64) (*appquest.GuildLoopRewardResult, error) {
	guildID, memberIDs, ch, err := a.guildService.GrantGuildLoopReward(ctx, characterID, guildExp, guildFunds, personalContrib)
	if err != nil || guildID == 0 {
		return nil, err
	}
	res := &appquest.GuildLoopRewardResult{
		GuildID:         guildID,
		GuildExp:        guildExp,
		GuildFunds:      guildFunds,
		PersonalContrib: personalContrib,
		MemberIDs:       memberIDs,
	}
	if ch != nil {
		res.CharName = ch.Name
		res.NewNormalContrib = ch.GuildContrib
		res.NewDonateContrib = ch.DonateContrib
	}
	return res, nil
}

func (a guildMembershipAdapter) SyncMemberContributionDelta(ctx context.Context, characterID int64, normalDelta, donateDelta int64, countInTotal bool) error {
	return a.guildService.SyncMemberContributionDelta(ctx, characterID, normalDelta, donateDelta, countInTotal)
}

type guildSkillAdapter struct {
	guildService *appguild.Service
}

func (a guildSkillAdapter) GetCharacterGuildSkillContext(ctx context.Context, charID int64) (*appskill.GuildSkillContext, error) {
	g, _, err := a.guildService.GetGuildByMemberForClient(ctx, charID)
	if err != nil || g == nil {
		return nil, err
	}
	return &appskill.GuildSkillContext{
		GuildID:      g.ID,
		GuildLevel:   g.Level,
		DevelopedIDs: g.SkillLevels,
	}, nil
}

func (a guildSkillAdapter) SpendMemberContribution(ctx context.Context, charID int64, amount int64) (int64, int64, *domainchar.Character, error) {
	return a.guildService.SpendMemberContribution(ctx, charID, amount)
}

func (a guildSkillAdapter) RefundMemberContribution(ctx context.Context, charID int64, normalAmount, donateAmount int64) error {
	_, _, err := a.guildService.AdjustMemberContribution(ctx, charID, normalAmount, donateAmount, false)
	return err
}

type runeGameDataAdapter struct {
	gd *gamedata.Manager
}

func (a runeGameDataAdapter) GetDecoRune(id int) *apprune.RuneTemplate {
	m := a.gd.GetDecoRune(id)
	if m == nil {
		return nil
	}
	return &apprune.RuneTemplate{
		ID:       int(m.ID),
		Kind:     int(m.Kind),
		NextID:   int(m.NextID),
		Exp:      int(m.Exp),
		UpExp:    int(m.UpExp),
		PropType: int(m.PropType),
		PropNum:  int(m.PropNum),
	}
}

func (a runeGameDataAdapter) GetRuneChipInfo(chipID int) *apprune.RuneChipInfo {
	m := a.gd.GetRuneChip(chipID)
	if m == nil {
		return nil
	}
	return &apprune.RuneChipInfo{
		ChipID: int(m.ID),
		RuneID: int(m.Rid),
		Num:    int(m.Num),
	}
}

type runeCharProviderAdapter struct {
	repo domainchar.Repository
}

func (a runeCharProviderAdapter) GetRuneExp(ctx context.Context, charID int64) (int, error) {
	c, err := a.repo.FindByID(ctx, charID)
	if err != nil {
		return 0, err
	}
	if c == nil {
		return 0, fmt.Errorf("rune exp: character %d not found", charID)
	}
	return c.RuneExp, nil
}

func (a runeCharProviderAdapter) AddRuneExp(ctx context.Context, charID int64, amount int) error {
	c, err := a.repo.FindByID(ctx, charID)
	if err != nil {
		return err
	}
	if c == nil {
		return fmt.Errorf("rune exp: character %d not found", charID)
	}
	if err := c.AddCurrency(domainchar.CurrencyRuneExp, amount); err != nil {
		return err
	}
	return a.repo.Update(ctx, c)
}

func (a runeCharProviderAdapter) DeductRuneExp(ctx context.Context, charID int64, amount int) error {
	c, err := a.repo.FindByID(ctx, charID)
	if err != nil {
		return err
	}
	if c == nil {
		return fmt.Errorf("rune exp: character %d not found", charID)
	}
	if err := c.DeductCurrency(domainchar.CurrencyRuneExp, amount); err != nil {
		return err
	}
	return a.repo.Update(ctx, c)
}

type playerCacheLoaderAdapter struct {
	cache *cache.PlayerCache
}

func NewActivityHandler(itemService *appitem.Service, logger *zap.Logger) *activityhandler.Handler {
	return activityhandler.NewHandler(itemService, logger)
}

func (a *playerCacheLoaderAdapter) LoadPlayer(ctx context.Context, charID int64) error {
	_, err := a.cache.LoadPlayer(ctx, charID)
	return err
}

func (a *playerCacheLoaderAdapter) LoadHotState(ctx context.Context, charID int64) (*cache.HotStateBuffer, error) {
	return a.cache.LoadHotState(ctx, charID)
}

func (a *playerCacheLoaderAdapter) SaveAndEvictHotState(ctx context.Context, charID int64) error {
	return a.cache.SaveAndEvictHotState(ctx, charID)
}

type socialTitleGranterAdapter struct {
	svc *apptitle.Service
}

func (a socialTitleGranterAdapter) GrantTitle(ctx context.Context, characterID int64, titleID int) error {
	if a.svc == nil {
		return nil
	}
	_, err := a.svc.GrantTitle(ctx, characterID, titleID)
	return err
}

type rtmpCallbackPusher struct {
	server *rtmp.Server
}

func (p rtmpCallbackPusher) SendToCharacter(charID int64, method string, args ...interface{}) {
	if p.server == nil || charID <= 0 {
		return
	}
	if conn := p.server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10)); conn != nil {
		_ = conn.SendCallback(method, args...)
	}
}

type phase5ItemAdapter struct {
	itemSvc    *appitem.Service
	gameData   *gamedata.Manager
	rtmpServer *rtmp.Server
}

func (a phase5ItemAdapter) resolveItemType(templateID int) domainitem.ItemType {
	if a.gameData != nil {
		if a.gameData.GetEquipment(templateID) != nil {
			return domainitem.ItemTypeEquipment
		}
		if tpl := a.gameData.GetItem(templateID); tpl != nil && tpl.UseType > 0 {
			return domainitem.ItemTypeConsumable
		}
	}
	return domainitem.ItemTypeMaterial
}

func (a phase5ItemAdapter) characterConn(charID int64) *rtmp.Connection {
	if a.rtmpServer == nil || charID <= 0 {
		return nil
	}
	return a.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

type p5ConsumedStack struct {
	itemID    int64
	oldSID    int64
	taken     int
	deleted   bool
	remaining int
	updated   *domainitem.Item
}

func (a phase5ItemAdapter) ConsumeBagTemplate(ctx context.Context, charID int64, templateID, qty int) bool {
	if a.itemSvc == nil || templateID <= 0 || qty <= 0 {
		return false
	}
	items, err := a.itemSvc.GetAllItems(ctx, charID)
	if err != nil {
		return false
	}
	var matching []*domainitem.Item
	total := 0
	for _, it := range items {
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == templateID && it.StackCount > 0 {
			matching = append(matching, it)
			total += it.StackCount
		}
	}
	if total < qty {
		return false
	}
	sort.SliceStable(matching, func(i, j int) bool { return matching[i].SlotIndex < matching[j].SlotIndex })

	left := qty
	consumedTotal := 0
	var deltas []p5ConsumedStack
	for _, it := range matching {
		if left <= 0 {
			break
		}
		take := left
		if it.StackCount < take {
			take = it.StackCount
		}
		oldSID := int64(it.CalculateSID())
		updated, deleted, cErr := a.itemSvc.ConsumeItemStackByID(ctx, charID, it.ID, take)
		if cErr != nil {
			if consumedTotal > 0 {
				_, _ = a.itemSvc.AddItem(ctx, charID, templateID, a.resolveItemType(templateID), consumedTotal)
			}
			return false
		}
		rem := 0
		if !deleted && updated != nil {
			rem = updated.StackCount
		}
		deltas = append(deltas, p5ConsumedStack{
			itemID:    it.ID,
			oldSID:    oldSID,
			taken:     take,
			deleted:   deleted,
			remaining: rem,
			updated:   updated,
		})
		consumedTotal += take
		left -= take
	}
	if left != 0 {
		if consumedTotal > 0 {
			_, _ = a.itemSvc.AddItem(ctx, charID, templateID, a.resolveItemType(templateID), consumedTotal)
		}
		return false
	}
	if conn := a.characterConn(charID); conn != nil {
		for _, d := range deltas {
			if d.deleted {
				_ = conn.SendCallback("onDelCharactorSlot", float64(d.itemID), float64(d.oldSID))
			} else if d.updated != nil {
				_ = conn.SendCallback("onAddCharactorSlot", a.itemSvc.BuildClientItemDTO(d.updated))
			}
		}
	}
	return true
}

func (a phase5ItemAdapter) ConsumeItemByTemplate(ctx context.Context, charID int64, templateID, qty int) bool {
	return a.ConsumeBagTemplate(ctx, charID, templateID, qty)
}

func (a phase5ItemAdapter) HasPermanentEquip(ctx context.Context, charID int64, templateID int) bool {
	if a.itemSvc == nil || charID <= 0 || templateID <= 0 {
		return false
	}
	items, err := a.itemSvc.GetAllItems(ctx, charID)
	if err != nil {
		return false
	}
	for _, it := range items {
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeEquipped {
			continue
		}
		if it.Properties != nil {
			switch tv := it.Properties["t"].(type) {
			case int:
				if tv > 0 {
					continue
				}
			case int64:
				if tv > 0 {
					continue
				}
			case float64:
				if tv > 0 {
					continue
				}
			}
		}
		return true
	}
	return false
}

type phase6RankingAdapter struct {
	store *postgres.RankingRepository
}

func (a phase6RankingAdapter) ListCharacterRankings(ctx context.Context, category string, limit int) ([]appphase6events.RankEntry, error) {
	if a.store == nil {
		return nil, nil
	}
	rows, err := a.store.ListCharacterRankings(ctx, category, limit)
	if err != nil {
		return nil, err
	}
	out := make([]appphase6events.RankEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, appphase6events.RankEntry{
			Rank:        r.Rank,
			CharacterID: r.CharacterID,
			Name:        r.Name,
			GuildName:   r.GuildName,
			Score:       r.Score,
		})
	}
	return out, nil
}

type flopPassRankAdapter struct {
	repo *postgres.Phase6CEventsRepository
}

func (a flopPassRankAdapter) ListFlopPassRanks(ctx context.Context, seasonKey string, limit int) ([]appflop.FlopPassRankEntry, error) {
	if a.repo == nil {
		return nil, nil
	}
	rows, err := a.repo.ListFlopPassRanks(ctx, seasonKey, limit)
	if err != nil {
		return nil, err
	}
	out := make([]appflop.FlopPassRankEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, appflop.FlopPassRankEntry{
			Rank:        r.Rank,
			CharacterID: r.CharacterID,
			CharName:    r.CharName,
			ClearCount:  r.ClearCount,
		})
	}
	return out, nil
}

type nineBossRankAdapter struct {
	store *postgres.RankingRepository
}

func (a nineBossRankAdapter) ListNineBossRanks(ctx context.Context, limit int) ([]activityhandler.NineBossRankRow, error) {
	if a.store == nil {
		return nil, nil
	}
	rows, err := a.store.ListCharacterRankings(ctx, "level", limit)
	if err != nil {
		return nil, err
	}
	out := make([]activityhandler.NineBossRankRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, activityhandler.NineBossRankRow{
			Rank:  r.Rank,
			Name:  r.Name,
			Guild: r.GuildName,
			Score: r.Score,
		})
	}
	return out, nil
}
