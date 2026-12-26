// FIX_77_R1 N7: covers the 8 previously missing test cases from TASK_FIX77 section 8
// (#2 bag chest 4837, #3 pet train without pet, #6 loop 9 Upsert fail refund, #7 rollback at every
// post-reward step, #10 RefreshCallBoard excludes active/completed-today, #12 bag-full keeps item & pet,
// #16 real 5191-5193 + medal UseItem no exploit, #17 all 32 rt=10 quest fees).
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type n7FailLoopRepo struct {
	*fakeLoopRepo
	failUpsert     bool
	failDeactivate bool
	upsertCalls    int
	failUpsertAt   int
}

func (r *n7FailLoopRepo) Upsert(ctx context.Context, st *domainquest.LoopState) (*domainquest.LoopState, error) {
	r.upsertCalls++
	if r.failUpsert || (r.failUpsertAt > 0 && r.upsertCalls == r.failUpsertAt) {
		return nil, errors.New("loop upsert failed")
	}
	return r.fakeLoopRepo.Upsert(ctx, st)
}

func (r *n7FailLoopRepo) Deactivate(ctx context.Context, charID int64, lid int) (bool, error) {
	if r.failDeactivate {
		return false, errors.New("loop deactivate failed")
	}
	return r.fakeLoopRepo.Deactivate(ctx, charID, lid)
}

func TestFIX77R1_N7_Items2_3_6_LoopBagNoPetAndUpsertRefund(t *testing.T) {
	ctx := context.Background()
	loops := []models.QuestLoopTemplate{
		{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 30, MaxLevel: 160},
		{ID: 5, Name: "Rèn Luyện Pet", Num: 20, Refresh: 600, MinLevel: 50, MaxLevel: 160},
		{ID: 9, Name: "200 Vòng", Num: 200, Refresh: 259200, MinLevel: 70, MaxLevel: 160},
	}
	quests := []models.QuestTemplate{
		{ID: 4001, Name: "TA", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 5001, Name: "PT", Type: 7, SubType: "7-5", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 9001, Name: "200", Type: 7, SubType: "7-9", MinLevel: 1, MaxLevel: 160, Gender: 2},
	}
	svc, c, _, loopRepo, _, _ := newFIX77LoopEnv(t, 100, loops, quests)
	itemRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{}}}
	iSvc := appitem.NewService(itemRepo, zap.NewNop())
	iSvc.SetGameDataManager(svc.gameDataManager)
	iSvc.SetCharacterRepository(svc.charRepo)
	svc.SetItemService(iSvc)

	if _, _, err := svc.TakeLoop(ctx, c.ID, 4); err != nil {
		t.Fatal(err)
	}
	count4837 := func() int {
		n := 0
		for _, it := range itemRepo.items {
			if it.TemplateID == 4837 {
				n += it.StackCount
			}
		}
		return n
	}
	for r := 1; r <= 10; r++ {
		if _, _, err := svc.CompleteQuest(ctx, c.ID, 4001); err != nil {
			t.Fatalf("round %d: %v", r, err)
		}
		if r == 5 && count4837() != 1 {
			t.Fatalf("after round 5 want 1 chest 4837 in bag, got %d", count4837())
		}
		if r == 10 && count4837() != 2 {
			t.Fatalf("after round 10 want 2 chests 4837 in bag, got %d", count4837())
		}
	}

	c.Experience = 0
	if _, _, err := svc.TakeLoop(ctx, c.ID, 5); err != nil {
		t.Fatal(err)
	}
	if _, res, err := svc.CompleteQuest(ctx, c.ID, 5001); err != nil || c.Experience != 0 {
		t.Fatalf("pet train without pet must complete cleanly with 0 char EXP: err=%v exp=%d", err, c.Experience)
	} else if notices, _ := res["notices"].([]string); len(notices) == 0 {
		t.Fatalf("expected notice when completing pet train without active pet")
	}

	c.Money = 150000
	failLoop := &n7FailLoopRepo{fakeLoopRepo: loopRepo, failUpsert: true}
	svc.SetLoopRepository(failLoop)
	if _, _, err := svc.TakeLoop(ctx, c.ID, 9); err == nil {
		t.Fatal("expected TakeLoop(9) failure when loopRepo.Upsert fails")
	}
	if c.Money != 150000 {
		t.Fatalf("TakeLoop(9) Upsert failure must refund silver: got %d want 150000", c.Money)
	}
}

func TestFIX77R1_N7_Item7_LoopRollbackEveryPostRewardStep(t *testing.T) {
	steps := []string{"milestone_item", "loop_upsert", "grant_next", "loop_deactivate", "delete_done", "spirituality_delete_done"}
	for _, step := range steps {
		t.Run(step, func(t *testing.T) {
			ctx := context.Background()
			loops := []models.QuestLoopTemplate{
				{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 30, MaxLevel: 160},
				{ID: 7, Name: "Thần Tu", Num: 10, Refresh: 600, MinLevel: 50, MaxLevel: 160},
			}
			quests := []models.QuestTemplate{
				{ID: 4001, Name: "TA1", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2},
				{ID: 4002, Name: "TA2", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2},
				{ID: 7001, Name: "TT1", Type: 7, SubType: "7-7", MinLevel: 1, MaxLevel: 160, Gender: 2},
			}
			svc, c, petRepo, baseLoop, baseQ, medals := newFIX77LoopEnv(t, 100, loops, quests)
			itemRepo := &r1FailCreateItemRepo{
				cbItemRepo: &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{}}},
			}
			iSvc := appitem.NewService(itemRepo, zap.NewNop())
			iSvc.SetGameDataManager(svc.gameDataManager)
			iSvc.SetCharacterRepository(svc.charRepo)
			svc.SetItemService(iSvc)

			_ = petRepo.Save(ctx, &domainpet.Pet{ID: 1, CharacterID: c.ID, Level: 50, Experience: 123, IsFollowing: true})
			c.Experience, c.Money, c.ExpBattle, c.Spirituality = 500, 1000, 10, "5"
			loopRepo := &n7FailLoopRepo{fakeLoopRepo: baseLoop}
			svc.SetLoopRepository(loopRepo)

			loopID := 4
			if step == "spirituality_delete_done" {
				loopID = 7
			}
			_, qp, err := svc.TakeLoop(ctx, c.ID, loopID)
			if err != nil {
				t.Fatal(err)
			}
			activeQID := qp.QuestID
			stList, _ := baseLoop.GetAll(ctx, c.ID)
			st := stList[0]
			switch step {
			case "milestone_item":
				st.Ft = 4
				itemRepo.failTemplateID = 4837
			case "loop_upsert":
				st.Ft = 4
				loopRepo.failUpsert = true
			case "grant_next":
				st.Ft = 4
				baseQ.saveErr = errors.New("save next failed")
			case "loop_deactivate":
				st.Ft = 9
				loopRepo.failDeactivate = true
			case "delete_done", "spirituality_delete_done":
				st.Ft = 9
				svc.questRepo = &fix77DeleteFailQuestRepo{feeTestQuestRepo: baseQ, failDelete: true}
			}
			_, _ = baseLoop.Upsert(ctx, st)

			if _, _, err := svc.CompleteQuest(ctx, c.ID, activeQID); err == nil {
				t.Fatalf("step %s: expected CompleteQuest error", step)
			}
			gotC, _ := svc.charRepo.FindByID(ctx, c.ID)
			if gotC.Experience != 500 || gotC.Money != 1000 || gotC.ExpBattle != 10 || gotC.Spirituality != "5" {
				t.Fatalf("step %s: char not rolled back: exp=%d money=%d eb=%d sp=%q", step, gotC.Experience, gotC.Money, gotC.ExpBattle, gotC.Spirituality)
			}
			if p, _ := petRepo.FindByID(ctx, 1); p.Experience != 123 {
				t.Fatalf("step %s: pet EXP not rolled back: %d want 123", step, p.Experience)
			}
			for _, it := range itemRepo.items {
				if it.TemplateID == 4837 && it.StackCount > 0 {
					t.Fatalf("step %s: chest 4837 left in bag after rollback", step)
				}
			}
			if len(medals.counts) != 0 {
				t.Fatalf("step %s: medal left in bag after rollback: %+v", step, medals.counts)
			}
		})
	}
}

func TestFIX77R1_N7_Items10_12_RefreshFilterAndBagFull(t *testing.T) {
	ctx := context.Background()
	quests := []models.QuestTemplate{
		{ID: 9101, Name: "Active", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 9102, Name: "DoneToday", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 9103, Name: "Valid", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 100},
		{ID: 9199, Name: "WrongLv", Type: 9, MinLevel: 150, MaxLevel: 160, Gender: 2},
	}
	gd := newCBTestGD(t, quests)
	reqItem, _ := json.Marshal(models.QuestRequireTemplate{ID: 1, Qid: 9103, Kind: 1, ItemID: 7, Num: 1})
	reqPet, _ := json.Marshal(models.QuestRequireTemplate{ID: 2, Qid: 9103, Kind: 3, ItemID: 99, Num: 1})
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, []json.RawMessage{reqItem, reqPet})
	eqItem, _ := json.Marshal(models.ItemTemplateTemplate{ID: 9901, Name: "Quà", Kind: 1, StackMax: 1})
	eqItem2, _ := json.Marshal(models.ItemTemplateTemplate{ID: 9902, Name: "Quà2", Kind: 1, StackMax: 1})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{eqItem, eqItem2})
	aw1, _ := json.Marshal(models.QuestAwardTemplate{ID: 1, Qid: 9103, Type: 29, ItemID: 9901, Num: 1})
	aw2, _ := json.Marshal(models.QuestAwardTemplate{ID: 2, Qid: 9103, Type: 29, ItemID: 9902, Num: 1})
	_ = gd.GetCache().LoadTable(models.TableQuestAward, []json.RawMessage{aw1, aw2})

	c := domainchar.NewCharacter(uuid.New(), "Filter", 1, 0)
	c.ID, c.Level, c.BagSlots = 1, 50, 60
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	iRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{nextID: 100, items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 1, TemplateID: 731, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2},
		2: {ID: 2, CharacterID: 1, TemplateID: 7, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1},
	}}}
	iSvc := appitem.NewService(iRepo, zap.NewNop())
	iSvc.SetGameDataManager(gd)
	iSvc.SetCharacterRepository(&atCharRepo{c: c})
	petRepo := &fix77LoopPetRepo{pets: map[int64]*domainpet.Pet{
		10: {ID: 10, CharacterID: 1, TemplateID: 99, Level: 10},
	}}
	pSvc := apppet.NewService(petRepo, zap.NewNop())

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetItemService(iSvc)
	svc.SetPetService(pSvc)
	svc.SetFeatureStateRepository(memrepo.NewFeatures())

	if _, err := svc.AcceptQuest(ctx, c.ID, 9101, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 9102, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 9102); err != nil {
		t.Fatal(err)
	}

	_, resp, err := svc.RefreshCallBoard(ctx, c.ID, 0)
	if err != nil || resp["f"] != true {
		t.Fatalf("RefreshCallBoard failed: err=%v resp=%#v", err, resp)
	}
	rows := resp["data"].([]map[string]interface{})
	if len(rows) != 1 || rows[0]["id"] != 9103 {
		t.Fatalf("RefreshCallBoard must only include 9103, got %#v", rows)
	}

	c.BagSlotNum = 1
	usedSlots := make(map[int]bool, 30)
	for _, it := range iRepo.items {
		if it.SlotType == domainitem.SlotTypeBag {
			usedSlots[it.SlotIndex] = true
		}
	}
	dummyID := int64(500)
	for slot := 0; slot < 30; slot++ {
		if usedSlots[slot] {
			continue
		}
		dummyID++
		iRepo.items[dummyID] = &domainitem.Item{
			ID: dummyID, CharacterID: 1, TemplateID: 9901, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1,
		}
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 9103, svc.GetInitialObjectives(9103)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 9103); RuleErrorMessage(err) != MsgBagFull {
		t.Fatalf("expected MsgBagFull, got %v", err)
	}
	if qp, err := qRepo.FindByCharacterAndQuest(ctx, c.ID, 9103); err != nil || qp == nil || qp.Status != domainquest.QuestStatusActive {
		t.Fatalf("quest 9103 must remain active after MsgBagFull: qp=%#v err=%v", qp, err)
	}
	if iRepo.items[2] == nil || iRepo.items[2].StackCount != 1 {
		t.Fatalf("collected item must remain intact on bag-full error: %#v", iRepo.items[2])
	}
	if p, err := petRepo.FindByID(ctx, 10); err != nil || p == nil {
		t.Fatalf("submitted pet must remain intact on bag-full error: err=%v p=%v", err, p)
	}
}

func TestFIX77R1_N7_Items16_17_MedalsAndAll32Rt10Quests(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	rt10Specs := []struct {
		id, typ int
		rn      int64
	}{
		{1662, 6, 30000}, {1669, 6, 1000}, {1670, 6, 5000}, {1671, 6, 10000},
		{5191, 6, 100}, {5192, 6, 500}, {5193, 6, 1000}, {1952, 4, 15000},
		{2464, 1, 5000}, {2465, 1, 5000}, {2466, 1, 5000}, {2467, 1, 5000}, {2468, 1, 5000}, {2469, 1, 5000},
		{4038, 1, 5000}, {4039, 1, 5000}, {4040, 1, 5000}, {4041, 1, 5000}, {4042, 1, 5000}, {4043, 1, 5000},
		{5407, 1, 5000}, {5408, 1, 5000}, {5409, 1, 5000}, {5410, 1, 5000}, {5411, 1, 5000}, {5412, 1, 5000},
		{5295, 10, 15000}, {5298, 10, 15000}, {5301, 10, 15000}, {5304, 10, 15000}, {5307, 10, 15000}, {5310, 10, 15000},
	}
	var qRaw []json.RawMessage
	for _, s := range rt10Specs {
		b, _ := json.Marshal(models.QuestTemplate{ID: int64(s.id), Name: "Q", Type: float64(s.typ), Rt: 10, Rn: float64(s.rn), Gender: 2})
		qRaw = append(qRaw, b)
	}
	b1102, _ := json.Marshal(models.QuestTemplate{ID: 1102, Name: "Test", Type: 6, Rt: 10, Rn: 0, Gender: 2})
	qRaw = append(qRaw, b1102)
	_ = gd.GetCache().LoadTable(models.TableQuest, qRaw)

	for _, a := range []models.QuestAwardTemplate{
		{ID: 1, Qid: 5191, Type: 29, ItemID: 1085, Num: 1},
		{ID: 2, Qid: 5192, Type: 29, ItemID: 1453, Num: 1},
		{ID: 3, Qid: 5193, Type: 29, ItemID: 1086, Num: 1},
	} {
		b, _ := json.Marshal(a)
		_ = gd.GetCache().LoadTable(models.TableQuestAward, []json.RawMessage{b})
	}
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 1085, Name: "HC Vàng", UseType: 1, Kind: 5, StackMax: 99},
		{ID: 1453, Name: "HC Thiếu Tướng", UseType: 1, Kind: 5, StackMax: 99},
		{ID: 1086, Name: "HC Tướng Quân", UseType: 1, Kind: 5, StackMax: 99},
	} {
		b, _ := json.Marshal(it)
		_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{b})
	}
	for _, ia := range []models.ItemAwardTemplate{
		{ID: 1, ItemID: 1085, Type: 35, AwardID: 242, Count: 100, Rate: 100},
		{ID: 2, ItemID: 1453, Type: 35, AwardID: 242, Count: 500, Rate: 100},
		{ID: 3, ItemID: 1086, Type: 35, AwardID: 242, Count: 1000, Rate: 100},
	} {
		b, _ := json.Marshal(ia)
		_ = gd.GetCache().LoadTable(models.TableItemAward, []json.RawMessage{b})
	}

	c := domainchar.NewCharacter(uuid.New(), "CT32", 1, 0)
	c.ID, c.Level, c.BagSlots, c.ExpBattle = 1, 100, 60, 1600
	charRepo := &atCharRepo{c: c}
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	iRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{}}}
	iSvc := appitem.NewService(iRepo, zap.NewNop())
	iSvc.SetGameDataManager(gd)
	iSvc.SetCharacterRepository(charRepo)
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(charRepo)
	svc.SetItemService(iSvc)

	for _, qid := range []int{5191, 5192, 5193} {
		if _, err := svc.AcceptQuest(ctx, c.ID, qid, nil); err != nil {
			t.Fatalf("accept %d: %v", qid, err)
		}
		if _, _, err := svc.CompleteQuest(ctx, c.ID, qid); err != nil {
			t.Fatalf("complete %d: %v", qid, err)
		}
	}
	if c.ExpBattle != 0 {
		t.Fatalf("after 5191-5193 expected 0 ExpBattle, got %d", c.ExpBattle)
	}
	for _, it := range iRepo.items {
		if _, _, err := iSvc.UseItem(ctx, c, it.ID, &appitem.UseContext{}); err != nil {
			t.Fatalf("UseItem medal %d failed: %v", it.TemplateID, err)
		}
	}
	if c.ExpBattle != 1600 {
		t.Fatalf("5191-5193 + UseItem medal exploit: started 1600, ended %d", c.ExpBattle)
	}

	if _, err := svc.AcceptQuest(ctx, c.ID, 1102, nil); RuleErrorMessage(err) != MsgFeatureNotOpen {
		t.Fatalf("1102 must stay closed, got %v", err)
	}
	for _, s := range rt10Specs {
		qRepo.active = nil
		qRepo.history = nil
		c.ExpBattle = s.rn - 1
		wantMsg := fmt.Sprintf("Không đủ Chiến tích, cần %d.", s.rn)
		if _, err := svc.AcceptQuest(ctx, c.ID, s.id, nil); RuleErrorMessage(err) != wantMsg {
			t.Fatalf("qid=%d short 1: got %q want %q", s.id, RuleErrorMessage(err), wantMsg)
		}
		c.ExpBattle = s.rn
		qRepo.saveErr = errors.New("save fail")
		if _, err := svc.AcceptQuest(ctx, c.ID, s.id, nil); err == nil || c.ExpBattle != s.rn {
			t.Fatalf("qid=%d save fail refund: err=%v eb=%d want %d", s.id, err, c.ExpBattle, s.rn)
		}
		qRepo.saveErr = nil
		if _, err := svc.AcceptQuest(ctx, c.ID, s.id, nil); err != nil || c.ExpBattle != 0 {
			t.Fatalf("qid=%d charge: err=%v eb=%d want 0", s.id, err, c.ExpBattle)
		}
	}
	qRepo.active = []*domainquest.QuestProgress{{ID: 88, CharacterID: c.ID, QuestID: 1662, Status: domainquest.QuestStatusActive}}
	c.ExpBattle = 0
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 1662); err != nil {
		t.Fatalf("pre-accepted 1662 must complete cleanly: %v", err)
	}
}
