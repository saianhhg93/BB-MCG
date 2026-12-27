// Real-handler E2E test harness for FIX_80A_R1 (wired identically to cmd/gameserver/main.go).
package npc_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appevents "mcgame-server/internal/application/events"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	appscene "mcgame-server/internal/application/scene"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	authhandler "mcgame-server/internal/presentation/rtmp/handlers/auth"
	combathandler "mcgame-server/internal/presentation/rtmp/handlers/combat"
	grouphandler "mcgame-server/internal/presentation/rtmp/handlers/group"
	instancehandler "mcgame-server/internal/presentation/rtmp/handlers/instance"
	itemhandler "mcgame-server/internal/presentation/rtmp/handlers/item"
	npchandler "mcgame-server/internal/presentation/rtmp/handlers/npc"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"
	scenehandler "mcgame-server/internal/presentation/rtmp/handlers/scene"

	"go.uber.org/zap/zaptest"
)

type dtHarness struct {
	t         *testing.T
	gd        *gamedata.Manager
	charRepo  *dtMemCharRepo
	itemRepo  *dtMemItemRepo
	groupRepo *dtMemGroupRepo
	questRepo *dtMemQuestRepo
	bRepo     *dtMemBattleRepo
	runRepo   *dtMemRunRepo
	runSvc    *dungeonrun.Service
	charSvc   *appchar.Service
	itemSvc   *appitem.Service
	questSvc  *appquest.Service
	combatSvc *appcombat.Service
	sceneMgr  *infrartmp.SceneManager
	srv       *infrartmp.Server
	life      *instancehandler.DungeonLifecycle
	npcH      *npchandler.Handler
	sceneH    *scenehandler.Handler
	questH    *questhandler.Handler
	combatH   *combathandler.Handler
	groupH    *grouphandler.Handler
	authH     *authhandler.Handler
	itemH     *itemhandler.Handler
	conns     map[int64]*infrartmp.Connection
	spies     map[int64]*dtSpyTransport
}

func newDTHarness(t *testing.T, charIDs []int64, startMap int) *dtHarness {
	t.Helper()
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	loadDTHarnessGameData(gd)

	charRepo := &dtMemCharRepo{chars: map[int64]*domainchar.Character{}}
	for _, cid := range charIDs {
		charRepo.chars[cid] = &domainchar.Character{ID: cid, Name: "P" + strconv.FormatInt(cid, 10), Level: 60, CurrentHP: 5000, MaxHP: 5000, MapID: startMap}
	}
	itemRepo := newDTMemItemRepo()
	groupRepo := newDTMemGroupRepo()
	questRepo := newDTMemQuestRepo()
	bRepo := &dtMemBattleRepo{battles: map[string]*combatdomain.Battle{}}
	runRepo := &dtMemRunRepo{runs: map[int64]*dungeonrun.Run{}}

	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sceneSvc.SetGameDataManager(gd)
	itemSvc := appitem.NewService(itemRepo, logger)
	groupSvc := appgroup.NewService(groupRepo)
	questSvc := appquest.NewService(questRepo, logger)
	questSvc.SetGameDataManager(gd)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetItemService(itemSvc)
	combatSvc := appcombat.NewService(bRepo, dtNoopBattleLogRepo{}, nil, charRepo, nil, dtEmptyPetRepo{}, logger)
	combatSvc.SetGameDataManager(gd)
	runSvc := dungeonrun.NewService(runRepo)
	runSvc.SetLogger(logger)

	eventBus := appevents.NewBus(logger)
	eventBus.Register(runSvc)

	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)
	sceneMgr := srv.GetSceneManager()
	stageDispatcher := stagerun.NewDispatcher()
	for _, spec := range dungeonrun.AllSpecs() {
		stageDispatcher.Register(spec.StageKey, func(ctx context.Context, ev appcombat.StageBattleResult) {
			runSvc.OnStageBattleEnd(ctx, ev, func(c context.Context, cid int64) int {
				if ch, err := charSvc.GetByID(c, cid); err == nil && ch != nil {
					return ch.Level
				}
				return 60
			}, func() float64 { return 0.25 })
		})
	}
	combatSvc.SetStageBattleRecorder(stageDispatcher)

	combatH := combathandler.NewHandler(combatSvc, sceneSvc, charSvc, nil, questSvc, sceneMgr, nil, logger)
	combatH.SetGameDataManager(gd)
	combatH.SetItemService(itemSvc)
	combatH.SetGroupService(groupSvc)
	combatH.SetRTMPServer(srv)
	combatH.SetEventBus(eventBus)

	instH := instancehandler.NewHandler(nil, charRepo, sceneMgr, nil)
	instH.SetItemService(itemSvc)
	instH.SetGameDataManager(gd)
	instH.SetLogger(logger)

	rewardSvc := instancehandler.NewDungeonRewardService(runSvc, charSvc, itemSvc, logger)
	life := instancehandler.NewDungeonLifecycle(runSvc, charSvc, sceneSvc, sceneMgr, srv, logger)
	life.SetRewardFlusher(rewardSvc)
	instH.SetDungeonLifecycle(life, rewardSvc)
	combatH.SetStagePlayEndHook(instH)
	combatH.SetPostBattleClearHook(life.FlushPendingEvictAfterBattle)
	sceneMgr.SetInstanceHooks(runSvc.IsRunMap, life.OnSceneLeaveRun)

	npcH := npchandler.NewHandler(sceneSvc, charSvc, questSvc, sceneMgr, nil, logger)
	npcH.SetItemService(itemSvc)
	npcH.SetGroupService(groupSvc)
	npcH.SetCombatService(combatSvc)
	npcH.SetStageCombatStarter(combatH)
	npcH.SetDungeonRunService(runSvc)
	npcH.SetDungeonChestPayer(rewardSvc)
	npcH.SetRTMPServer(srv)
	npcH.SetGameDataManager(gd)

	sceneH := scenehandler.NewHandler(charSvc, sceneSvc, sceneMgr, logger)
	sceneH.SetQuestService(questSvc)
	sceneH.SetGroupService(groupSvc)
	sceneH.SetGameDataManager(gd)
	sceneH.SetRTMPServer(srv)
	sceneH.SetDungeonRuns(runSvc)
	sceneH.SetCharacterNPCFilter(runSvc)
	life.SetNPCListPusher(sceneH)
	sceneH.SetDungeonSpawns(runSvc)
	life.SetSpawnPayloader(sceneH)
	combatSvc.SetMapBattleRecorder(life)

	questH := questhandler.NewHandler(questSvc, logger)
	questH.SetCharacterService(charSvc)
	questH.SetItemService(itemSvc)
	questH.SetGameDataManager(gd)
	questH.SetEventBus(eventBus)
	questH.SetDungeonRuns(runSvc)

	groupH := grouphandler.NewHandler(logger, groupSvc)
	groupH.SetCharService(charSvc)
	groupH.SetSceneService(sceneSvc)
	groupH.SetSceneManager(sceneMgr)
	groupH.SetRTMPServer(srv)
	groupH.SetDungeonGroupHooks(life)

	authH := authhandler.NewHandler(nil, charSvc, itemSvc, nil, questSvc, nil, nil, logger)
	authH.SetSceneManager(sceneMgr)
	authH.SetRTMPServer(srv)
	authH.SetDungeonLineLeaveHook(life)

	itemH := itemhandler.NewHandler(itemSvc, sceneSvc, charSvc, sceneMgr, gd, logger)
	itemH.SetRTMPServer(srv)

	conns := map[int64]*infrartmp.Connection{}
	spies := map[int64]*dtSpyTransport{}
	for _, cid := range charIDs {
		conn := infrartmp.NewConnection(uint32(cid), nil, nil, logger)
		spy := &dtSpyTransport{}
		conn.SetTransport(spy)
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(strconv.FormatInt(cid, 10))
		conn.SetSceneInfo(startMap, cid)
		sceneMgr.AddToScene(1, startMap, conn)
		srv.RegisterConnection(conn)
		conns[cid] = conn
		spies[cid] = spy
	}

	if len(charIDs) > 1 {
		members := make([]domaingroup.Member, 0, len(charIDs))
		for i, cid := range charIDs {
			members = append(members, domaingroup.Member{CharID: cid, IsLeader: i == 0})
		}
		_, _ = groupRepo.Create(context.Background(), &domaingroup.Group{LeaderID: charIDs[0], Members: members})
	}

	return &dtHarness{
		t: t, gd: gd, charRepo: charRepo, itemRepo: itemRepo, groupRepo: groupRepo,
		questRepo: questRepo, bRepo: bRepo, runRepo: runRepo, runSvc: runSvc, charSvc: charSvc,
		itemSvc: itemSvc, questSvc: questSvc, combatSvc: combatSvc, sceneMgr: sceneMgr,
		srv: srv, life: life, npcH: npcH, sceneH: sceneH, questH: questH,
		combatH: combatH, groupH: groupH, authH: authH, itemH: itemH,
		conns: conns, spies: spies,
	}
}

func (h *dtHarness) ctx(cid int64) *infrartmp.RPCContext {
	return &infrartmp.RPCContext{
		Context:     context.Background(),
		ConnID:      h.conns[cid].ID,
		CharacterID: strconv.FormatInt(cid, 10),
		Connection:  h.conns[cid],
		Timestamp:   time.Now(),
	}
}

func loadDTHarnessGameData(gd *gamedata.Manager) {
	var creatures, ncs, gates, maps, npcs, quests []json.RawMessage
	for _, c := range []models.CreatureTemplate{
		{ID: 324, Name: "Bất Hủ Vương", Life: 3500, GrowBase: 1, AttStrength: 900, AttAgility: 200, AttStamina: 600, AttIntelligence: 300, AttEnergy: 200, AptStrength: 4000, AptAgility: 3000, AptStamina: 3000, AptIntelligence: 3500, AptEnergy: 3500},
		{ID: 323, Name: "Độc Xà Lãnh Chúa", Life: 3500, GrowBase: 1, AttStrength: 620, AttAgility: 200, AttStamina: 600, AttIntelligence: 300, AttEnergy: 200, AptStrength: 4000, AptAgility: 3000, AptStamina: 4000, AptIntelligence: 3000, AptEnergy: 3000},
		{ID: 326, Name: "Xác Ướp Hồi Sinh", Life: 3500, GrowBase: 1, AttStrength: 600, AttAgility: 200, AttStamina: 600, AttIntelligence: 400, AttEnergy: 200, AptStrength: 3500, AptAgility: 3500, AptStamina: 3500, AptIntelligence: 3500, AptEnergy: 3500},
		{ID: 325, Name: "Đồng Bì Thiết Vệ", Life: 3500, GrowBase: 1, AttStrength: 400, AttAgility: 200, AttStamina: 600, AttIntelligence: 250, AttEnergy: 200, AptStrength: 3000, AptAgility: 3000, AptStamina: 4000, AptIntelligence: 3500, AptEnergy: 3500},
		{ID: 327, Name: "Hướng Dẫn Vong Hồn", Life: 3500, GrowBase: 1, AttStrength: 400, AttAgility: 200, AttStamina: 600, AttIntelligence: 500, AttEnergy: 300, AptStrength: 3000, AptAgility: 3000, AptStamina: 3500, AptIntelligence: 4000, AptEnergy: 3500},
		{ID: 321, Name: "Pharaoh Cabu III", Life: 3500, GrowBase: 1, AttStrength: 900, AttAgility: 300, AttStamina: 600, AttIntelligence: 400, AttEnergy: 800, AptStrength: 4000, AptAgility: 3000, AptStamina: 4000, AptIntelligence: 3000, AptEnergy: 3000},
		{ID: 204, Name: "Tư Tế Bồi Táng", Life: 3500, GrowBase: 0.8, AttStrength: 1000, AttAgility: 1000, AttStamina: 1000, AttIntelligence: 1000, AttEnergy: 1000, AptStrength: 5000, AptAgility: 5000, AptStamina: 5000, AptIntelligence: 5000, AptEnergy: 5000},
	} {
		b, _ := json.Marshal(c)
		creatures = append(creatures, b)
	}
	for _, nc := range []models.NpcCreatureTemplate{
		{ID: 1451, Nid: 684, Cid: 324, Level: 60, BossFlag: 1},
		{ID: 1461, Nid: 685, Cid: 323, Level: 60, BossFlag: 1},
		{ID: 1471, Nid: 686, Cid: 326, Level: 60, BossFlag: 1},
		{ID: 1481, Nid: 687, Cid: 325, Level: 60, BossFlag: 1},
		{ID: 1491, Nid: 688, Cid: 327, Level: 60, BossFlag: 1},
		{ID: 1501, Nid: 689, Cid: 321, Level: 60, BossFlag: 1},
		{ID: 48, Nid: 898, Cid: 204, Level: 60, BossFlag: 1},
	} {
		b, _ := json.Marshal(nc)
		ncs = append(ncs, b)
	}
	for _, m := range []models.MapTemplate{
		{ID: 9, Name: "Đông Huyền Thành", SafeX: 2057, SafeY: 1309, Width: 4000, Height: 2745},
		{ID: 14, Name: "Hư Không Mạc", SafeX: 2057, SafeY: 1309, Width: 4070, Height: 2624},
		{ID: 500, Name: "Tầng 1", SafeX: 4435, SafeY: 3538, Width: 5000, Height: 4000},
		{ID: 501, Name: "Tầng 2", SafeX: 866, SafeY: 3516, Width: 5000, Height: 4000},
		{ID: 502, Name: "Tầng 3", SafeX: 3864, SafeY: 326, Width: 5000, Height: 4500},
		{ID: 503, Name: "Tầng 4", SafeX: 3147, SafeY: 1032, Width: 4000, Height: 3000},
		{ID: 504, Name: "Tầng 5", SafeX: 1418, SafeY: 916, Width: 2200, Height: 1500},
	} {
		b, _ := json.Marshal(m)
		maps = append(maps, b)
	}
	for _, si := range []models.SceneitemInstanceTemplate{
		{ID: 1418, PosMapID: 500, PosX: 621, PosY: 0, From: 1419},
		{ID: 1419, PosMapID: 501, PosX: 579, PosY: 3677, From: 1418},
		{ID: 1420, PosMapID: 501, PosX: 4540, PosY: 930, From: 1421},
		{ID: 1421, PosMapID: 502, PosX: 3620, PosY: 159, From: 1420},
		{ID: 1422, PosMapID: 502, PosX: 2645, PosY: 2015, From: 1424},
		{ID: 1424, PosMapID: 503, PosX: 3303, PosY: 1063, From: 1422},
		{ID: 1425, PosMapID: 503, PosX: 2069, PosY: 1768, From: 1426},
		{ID: 1426, PosMapID: 504, PosX: 1825, PosY: 1177, From: 1425},
		{ID: 1427, PosMapID: 502, PosX: 3388, PosY: 1342, From: 0},
		{ID: 1428, PosMapID: 502, PosX: 2735, PosY: 287, From: 0},
	} {
		b, _ := json.Marshal(si)
		gates = append(gates, b)
	}
	for _, n := range []models.NpcTemplate{
		{ID: 190, PosMapID: 500}, {ID: 191, PosMapID: 501}, {ID: 192, PosMapID: 502},
		{ID: 1706, PosMapID: 502}, {ID: 193, PosMapID: 503}, {ID: 194, PosMapID: 504},
	} {
		b, _ := json.Marshal(n)
		npcs = append(npcs, b)
	}
	for _, q := range []models.QuestTemplate{
		{ID: 1457, Type: 6, StartNPC: 190, FinishNPC: 190},
		{ID: 1458, Type: 6, StartNPC: 191, FinishNPC: 191},
		{ID: 1459, Type: 6, StartNPC: 191, FinishNPC: 191},
		{ID: 1460, Type: 6, StartNPC: 191, FinishNPC: 192},
		{ID: 1461, Type: 6, StartNPC: 192, FinishNPC: 192},
		{ID: 5418, Type: 6, StartNPC: 192, FinishNPC: 1706},
		{ID: 1462, Type: 6, StartNPC: 193, FinishNPC: 193},
		{ID: 1463, Type: 6, StartNPC: 194, FinishNPC: 194},
	} {
		b, _ := json.Marshal(q)
		quests = append(quests, b)
	}
	_ = gd.GetCache().LoadTable(models.TableCreature, creatures)
	_ = gd.GetCache().LoadTable(models.TableNpcCreature, ncs)
	_ = gd.GetCache().LoadTable(models.TableMap, maps)
	_ = gd.GetCache().LoadTable(models.TableSceneitemInstance, gates)
	_ = gd.GetCache().LoadTable(models.TableNpc, npcs)
	_ = gd.GetCache().LoadTable(models.TableQuest, quests)
}
