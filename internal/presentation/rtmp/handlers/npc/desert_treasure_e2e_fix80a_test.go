// FIX_80A Part E1 E2E test: 2-player party runs Kho Báu Đại Mạc end-to-end through real handlers.
package npc

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

func TestDesertTreasure_FullTwoPlayerE2E(t *testing.T) {
	logger := zaptest.NewLogger(t)
	ctx := context.Background()

	gd := gamedata.NewManager(nil, logger)
	rawCreatures := []json.RawMessage{}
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
		rawCreatures = append(rawCreatures, b)
	}
	_ = gd.GetCache().LoadTable(models.TableCreature, rawCreatures)

	rawNC := []json.RawMessage{}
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
		rawNC = append(rawNC, b)
	}
	_ = gd.GetCache().LoadTable(models.TableNpcCreature, rawNC)

	rawItems := []json.RawMessage{}
	for _, si := range []models.SceneitemInstanceTemplate{
		{ID: 1427, Name: "Quang Linh Trận", PosMapID: 502, PosX: 3388, PosY: 1342, From: 0},
		{ID: 1428, Name: "Quang Linh Trận", PosMapID: 502, PosX: 2735, PosY: 287, From: 0},
	} {
		b, _ := json.Marshal(si)
		rawItems = append(rawItems, b)
	}
	_ = gd.GetCache().LoadTable(models.TableSceneitemInstance, rawItems)

	charRepo := &dtTestCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "Leader", Level: 60, CurrentHP: 5000, MapID: 14},
		2: {ID: 2, Name: "Partner", Level: 60, CurrentHP: 5000, MapID: 14},
	}}
	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sceneSvc.SetGameDataManager(gd)
	itemRepo := newDTTestItemRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	_, _ = itemSvc.AddItemToSlot(ctx, 1, 293, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)
	_, _ = itemSvc.AddItemToSlot(ctx, 2, 293, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)

	g := &domaingroup.Group{ID: 1, LeaderID: 1, Members: []domaingroup.Member{{CharID: 1, IsLeader: true}, {CharID: 2}}}
	groupSvc := appgroup.NewService(&staticGroupRepo{group: g})

	qRepo := &dtTestQuestRepo{
		progress: []*domainquest.QuestProgress{{CharacterID: 1, QuestID: 1462, Status: 0}},
	}
	qSvc := appquest.NewService(qRepo, logger)
	qSvc.SetGameDataManager(gd)

	bRepo := newSpyDTBattleRepo()
	combatSvc := appcombat.NewService(bRepo, nil, nil, charRepo, nil, &dtEmptyPetRepo{}, logger)
	combatSvc.SetGameDataManager(gd)
	starter := &realDTStageStarter{svc: combatSvc}

	dRepo := &npcMemDungeonRepo{runs: map[int64]*dungeonrun.Run{}}
	dSvc := dungeonrun.NewService(dRepo)

	sm := infrartmp.NewSceneManager()
	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)
	h := NewHandler(sceneSvc, charSvc, qSvc, sm, nil, logger)
	h.SetItemService(itemSvc)
	h.SetGroupService(groupSvc)
	h.SetCombatService(combatSvc)
	h.SetStageCombatStarter(starter)
	h.SetDungeonRunService(dSvc)
	h.SetRTMPServer(srv)
	h.SetGameDataManager(gd)

	conns := map[int64]*infrartmp.Connection{}
	for _, cid := range []int64{1, 2} {
		conn := infrartmp.NewConnection(uint32(cid), nil, nil, logger)
		conn.SetTransport(&spyNPCTransport{})
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(string(rune('0' + cid)))
		conn.SetSceneInfo(14, cid)
		sm.AddToScene(1, 14, conn)
		srv.RegisterConnection(conn)
		conns[cid] = conn
	}
	ctx1 := &infrartmp.RPCContext{Context: ctx, ConnID: 1, CharacterID: "1", Connection: conns[1]}
	ctx2 := &infrartmp.RPCContext{Context: ctx, ConnID: 2, CharacterID: "2", Connection: conns[2]}

	if handled, err := h.handleInstanceDoorScript(ctx1, 1, "inst_door_enter_kho_bau_dai_mac"); !handled || err != nil {
		t.Fatalf("entry failed: handled=%v err=%v", handled, err)
	}
	run, ok := dSvc.ActiveRunForChar(1)
	if !ok {
		t.Fatal("expected active run after entering via NPC 198")
	}
	noneDone := func(context.Context, int64) ([]int, error) { return nil, nil }
	winBoss := func(npcID, mapID int) {
		for _, cid := range []int64{1, 2} {
			conns[cid].SetSceneInfo(mapID, cid)
		}
		starter.last = nil
		if _, _, err := h.tryHandleDesertTreasureBattleClick(ctx1, 1, npcID); err != nil || starter.last == nil {
			t.Fatalf("boss/treasure %d battle failed to start: err=%v", npcID, err)
		}
		if len(starter.last.GetParticipantsBySide(combatdomain.SidePlayer)) != 2 {
			t.Fatalf("expected 2 players in encounter %d", npcID)
		}
		dSvc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{
			StageKey: dungeonrun.StageKeyDesertTreasure, InstanceRunID: run.ID, BossNID: npcID, PlayerIDs: []int64{1, 2}, Won: true,
		}, func(context.Context, int64) int { return 60 }, func() float64 { return 0.25 })
		_ = bRepo.Remove(starter.last.ID)
	}

	winBoss(684, 500)
	winBoss(685, 500)
	_ = dSvc.OnQuestFinished(ctx, 1, 1457)
	if ok, r := dSvc.CheckAndUnlockGate(ctx, 1, 500, 1418, noneDone); !ok {
		t.Fatalf("gate 1418 should open after 1457: %s", r)
	}

	winBoss(898, 501)
	winBoss(686, 501)
	_ = dSvc.OnQuestFinished(ctx, 1, 1458)
	_ = dSvc.OnQuestFinished(ctx, 1, 1459)
	if ok, r := dSvc.CheckAndUnlockGate(ctx, 1, 501, 1420, noneDone); !ok {
		t.Fatalf("gate 1420 should open after 1459: %s", r)
	}

	dest, err := sceneSvc.GetTeleportDestination(1427)
	if err != nil || dest == nil || dest.MapID != 502 || dest.X != 2835 || dest.Y != 387 {
		t.Fatalf("elemental portal 1427->1428 mismatch: %+v err=%v", dest, err)
	}
	_ = dSvc.OnQuestFinished(ctx, 1, 1460)
	winBoss(687, 502)
	_ = dSvc.OnQuestFinished(ctx, 1, 1461)
	winBoss(688, 502)
	_ = dSvc.OnQuestFinished(ctx, 1, 5418)
	if ok, r := dSvc.CheckAndUnlockGate(ctx, 1, 502, 1422, noneDone); !ok {
		t.Fatalf("gate 1422 should open after 5418: %s", r)
	}

	conns[1].SetSceneInfo(503, 1)
	if handled, err := h.tryHandleDesertTreasureChestClick(ctx1, 1, 195); !handled || err != nil {
		t.Fatalf("chest 195 failed: handled=%v err=%v", handled, err)
	}
	if countBagTemplate(t, itemSvc, 1, 295) != 1 {
		t.Fatal("expected item 295 from chest 195")
	}
	_ = dSvc.OnQuestFinished(ctx, 1, 1462)
	if ok, r := dSvc.CheckAndUnlockGate(ctx, 1, 503, 1425, noneDone); !ok {
		t.Fatalf("gate 1425 should open after 1462: %s", r)
	}

	winBoss(689, 504)
	_ = dSvc.OnQuestFinished(ctx, 1, 1463)

	if _, err := dSvc.MarkLeft(ctx, run.ID, 1); err != nil {
		t.Fatalf("MarkLeft(1): %v", err)
	}
	if _, err := dSvc.MarkLeft(ctx, run.ID, 2); err != nil {
		t.Fatalf("MarkLeft(2): %v", err)
	}
	if _, err := h.handleInstanceDoorScript(ctx1, 1, "inst_exit_194"); err != nil {
		t.Fatalf("exit 194 p1: %v", err)
	}
	if _, err := h.handleInstanceDoorScript(ctx2, 2, "inst_exit_194"); err != nil {
		t.Fatalf("exit 194 p2: %v", err)
	}
	if _, still := dSvc.ActiveRunForChar(1); still {
		t.Fatal("run should be ended after both players leave")
	}
}
