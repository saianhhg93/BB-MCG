// FIX_84 Part E end-to-end test covering all 6 class quest categories from master click through reward payout.
package npc_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	npchandler "mcgame-server/internal/presentation/rtmp/handlers/npc"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestClassQuest_AllSixCategoriesEndToEnd(t *testing.T) {
	gm := gamedata.NewManager(nil, zap.NewNop())
	var mRaws, nRaws, qRaws, rRaws, iRaws, cRaws []json.RawMessage
	for _, m := range []models.MapTemplate{{ID: 32, Name: "Thiên Khung"}, {ID: 3, Name: "Xuất Vân Thôn"}} {
		b, _ := json.Marshal(m)
		mRaws = append(mRaws, b)
	}
	for _, n := range []models.NpcTemplate{
		{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32},
		{ID: 231, Name: "NPC Thăm Hỏi", Type: 1, PosMapID: 3},
		{ID: 1681, Name: "DL1", Type: 1, PosMapID: 12},
		{ID: 1682, Name: "DL2", Type: 1, PosMapID: 13},
		{ID: 1683, Name: "DL3", Type: 1, PosMapID: 11},
	} {
		b, _ := json.Marshal(n)
		nRaws = append(nRaws, b)
	}
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 3260, Name: "DL1", Kind: 5, StackMax: 99999},
		{ID: 3261, Name: "DL2", Kind: 5, StackMax: 99999},
		{ID: 3262, Name: "DL3", Kind: 5, StackMax: 99999},
		{ID: 500, Name: "Vật tư", Kind: 5, StackMax: 99999},
	} {
		b, _ := json.Marshal(it)
		iRaws = append(iRaws, b)
	}
	for _, c := range []models.CreatureTemplate{
		{ID: 700, Name: "Thỏ", GrowBase: 1.2, QLevel: 1},
		{
			ID: 1068, Name: "Quái Tuần Tra", Life: 3500,
			AttStamina: 160, AttStrength: 250, AttIntelligence: 200, AttAgility: 160, AttEnergy: 200,
			AptStamina: 1800, AptStrength: 2500, AptIntelligence: 2000, AptAgility: 1800, AptEnergy: 2000,
			PropHit: 100, PropDodge: 0, PropSpeed: 5, PropCritical: 5,
			GrowBase: 1.0, QLevel: 3,
		},
		{
			ID: 635, Name: "Phản Đồ", Life: 3500,
			AttStamina: 250, AttStrength: 150, AttIntelligence: 100, AttAgility: 100, AttEnergy: 100,
			AptStamina: 2300, AptStrength: 2300, AptIntelligence: 2300, AptAgility: 2300, AptEnergy: 2300,
			PropHit: 20, PropDodge: 10, PropSpeed: 10, PropCritical: 10,
			GrowBase: 1.0, QLevel: 3,
		},
	} {
		b, _ := json.Marshal(c)
		cRaws = append(cRaws, b)
	}
	qList := []models.QuestTemplate{
		{ID: 6001, Name: "Thăm Hỏi", Type: 3, StartNPC: -1, FinishNPC: 231, MinLevel: 20, MaxLevel: 49, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6101, Name: "Tìm Vật Tư", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 30, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6401, Name: "Bắt Pet", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6701, Name: "Tuần Tra", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6801, Name: "Phản Đồ", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 80, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
	}
	for _, q := range qList {
		b, _ := json.Marshal(q)
		qRaws = append(qRaws, b)
	}
	reqList := []models.QuestRequireTemplate{
		{ID: 1, Qid: 6051, Kind: 1, Type: 29, ItemID: 3260, Num: 2, Q: -1},
		{ID: 2, Qid: 6051, Kind: 1, Type: 29, ItemID: 3261, Num: 2, Q: -1},
		{ID: 3, Qid: 6051, Kind: 1, Type: 29, ItemID: 3262, Num: 2, Q: -1},
		{ID: 4, Qid: 6101, Kind: 1, Type: 29, ItemID: 500, Num: 2, Q: -1},
		{ID: 5, Qid: 6401, Kind: 3, Type: 12, ItemID: 700, Num: 1, Q: 1},
		{ID: 6, Qid: 6701, Kind: 2, Type: 12, ItemID: 1068, Num: 2, Q: -1},
		{ID: 7, Qid: 6801, Kind: 2, Type: 12, ItemID: 635, Num: 1, Q: -1},
	}
	for _, r := range reqList {
		b, _ := json.Marshal(r)
		rRaws = append(rRaws, b)
	}
	_ = gm.GetCache().LoadTable(models.TableMap, mRaws)
	_ = gm.GetCache().LoadTable(models.TableNpc, nRaws)
	_ = gm.GetCache().LoadTable(models.TableQuest, qRaws)
	_ = gm.GetCache().LoadTable(models.TableQuestRequire, rRaws)
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, iRaws)
	_ = gm.GetCache().LoadTable(models.TableCreature, cRaws)

	char := domainchar.NewCharacter(uuid.New(), "E2EHero", 4, 0)
	char.ID, char.Level, char.ClassID, char.MapID = 500, 40, 4, 32
	char.MaxHP, char.CurrentHP, char.MaxMP, char.CurrentMP = 5000, 5000, 2000, 2000
	charRepo := memrepo.NewCharacters(char)
	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gm)
	petRepo := &e2ePetRepo{pets: []*domainpet.Pet{{ID: 1, CharacterID: 500, TemplateID: 700, Name: "Thỏ", GrowRate: 1.2}}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetCharacterRepository(charRepo)
	petSvc.SetGameDataManager(gm)
	featRepo := &e2eFeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
	qRepo := newE2EQuestRepo()
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gm)
	qs.SetCharacterRepository(charRepo)
	qs.SetItemService(itemSvc)
	qs.SetPetService(petSvc)
	qs.SetFeatureStateRepository(featRepo)
	qs.SetRNGFunc(func(int) int { return 0 })
	qs.SetNowFunc(func() time.Time { return time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC) })
	cs := appcombat.NewService(postgres.NewInMemoryBattleRepository(), e2eBattleLogRepo{}, nil, charRepo, nil, petRepo, zap.NewNop())
	cs.SetGameDataManager(gm)

	npcH := npchandler.NewHandler(nil, appchar.NewService(charRepo, zap.NewNop()), qs, nil, nil, zap.NewNop())
	npcH.SetGameDataManager(gm)
	npcH.SetItemService(itemSvc)
	npcH.SetCombatService(cs)
	questH := questhandler.NewHandler(qs, zap.NewNop())
	questH.SetGameDataManager(gm)
	questH.SetItemService(itemSvc)
	questH.SetPetService(petSvc)
	questH.SetQuestNotifyHelper(questhandler.NewQuestNotifyHelper(qs, gm, zap.NewNop()))

	tr := &e2eTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("500")
	conn.SetSceneInfo(32, 500)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "500", Connection: conn}

	directRes, _ := questH.TakeQuest(ctx, []interface{}{float64(6101), float64(489)})
	if m, ok := directRes.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("direct TakeQuest unoffered class quest must fail, got %#v", directRes)
	}
	directBuildRes, _ := questH.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(6101), "nid": float64(489)}})
	if m, ok := directBuildRes.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("direct TakeBuildQuest unoffered class quest must fail, got %#v", directBuildRes)
	}

	enterAndClear := func(qid, cid, wantHP, wantAtk int) {
		conn.SetSceneInfo(32, 500)
		tr.reset()
		if _, err := npcH.ClickNpc(ctx, []interface{}{float64(489)}); err != nil {
			t.Fatalf("ClickNpc(489) battle menu err: %v", err)
		}
		listCall, ok := tr.findLast("onList")
		if !ok {
			t.Fatalf("quest %d expected onList battle menu", qid)
		}
		opts := listCall.args[3].([]map[string]interface{})
		if _, err := npcH.NpcScript(ctx, []interface{}{opts[0]["func"]}); err != nil {
			t.Fatalf("quest %d NpcScript battle err: %v", qid, err)
		}
		bid := conn.GetBattleID()
		b, _ := cs.GetBattle(bid)
		if b == nil {
			t.Fatalf("quest %d battle not started", qid)
		}
		enemies := b.GetParticipantsBySide(combatdomain.SideEnemy)
		if len(enemies) != 1 || enemies[0].MaxHP != wantHP || enemies[0].Attack != wantAtk {
			t.Fatalf("quest %d unexpected scaled enemy: %+v (want HP=%d Atk=%d)", qid, enemies, wantHP, wantAtk)
		}
		_ = cs.EndBattle(ctx.Context, b, combatdomain.SidePlayer)
		conn.SetBattleID("")
		_, _ = qs.UpdateObjectiveProgress(ctx.Context, 500, domainquest.ObjectiveKillMonster, cid, 1)
	}

	wantOrder := []int{6001, 6051, 6101, 6401, 6701, 6801}
	finishMap := map[int]int{6001: 3, 6051: 32, 6101: 32, 6401: 32, 6701: 32, 6801: 32}

	for round, wantQID := range wantOrder {
		if wantQID == 6801 {
			char.Level = 80
			_ = charRepo.Update(ctx.Context, char)
		}
		conn.SetSceneInfo(32, 500)
		tr.reset()
		if _, err := npcH.ClickNpc(ctx, []interface{}{float64(489)}); err != nil {
			t.Fatalf("round %d ClickNpc(489) err: %v", round+1, err)
		}
		offerCall, ok := tr.findLast("onClassQuest")
		if !ok {
			t.Fatalf("round %d expected onClassQuest callback", round+1)
		}
		offerPayload := offerCall.args[0].(map[string]interface{})
		if offerPayload["flag"] != 1 {
			t.Fatalf("round %d expected offer flag 1, got %+v", round+1, offerPayload)
		}
		offerData := offerPayload["data"].(map[string]interface{})
		qid := offerData["qid"].(int)
		if qid != wantQID {
			t.Fatalf("round %d rolled quest %d, want %d", round+1, qid, wantQID)
		}

		tr.reset()
		if _, err := questH.TakeQuest(ctx, []interface{}{float64(qid), float64(489)}); err != nil {
			t.Fatalf("quest %d TakeQuest err: %v", qid, err)
		}
		if tr.count("onAddChaQuest") != 1 {
			t.Fatalf("quest %d expected exactly 1 onAddChaQuest", qid)
		}

		switch qid {
		case 6051:
			for _, nid := range []int{1681, 1682, 1683} {
				_, _ = npcH.ClickNpc(ctx, []interface{}{float64(nid)})
				_, _ = npcH.ClickNpc(ctx, []interface{}{float64(nid)})
			}
		case 6101:
			_ = itemRepo.Create(ctx.Context, &domainitem.Item{CharacterID: 500, TemplateID: 500, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2})
		case 6701:
			enterAndClear(6701, 1068, 771, 282)
			enterAndClear(6701, 1068, 771, 282)
		case 6801:
			enterAndClear(6801, 635, 12711, 753)
		}

		conn.SetSceneInfo(finishMap[qid], 500)
		res, err := questH.FinishQuest(ctx, []interface{}{map[string]interface{}{"i": float64(qid)}})
		if err != nil || res.(map[string]interface{})["flag"] != true {
			t.Fatalf("quest %d FinishQuest failed: res=%#v err=%v", qid, res, err)
		}
	}
}
