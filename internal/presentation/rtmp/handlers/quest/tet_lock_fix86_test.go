// FIX_86 Part A tests verifying all 12 Tet quests are locked year-round at the service layer.
package quest

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

const wantTetLockMessage = "Phần quà này nhận tại Sứ Giả Năm Mới trong dịp Tết."

var fix86LockedQuestIDs = []int{
	1686, 1687, 1688, 1689,
	1690, 1691, 1692, 1693,
	1762, 1763, 1764, 1765,
}

func newFIX86QuestEnv(t *testing.T, level int) (*Handler, *appquest.Service, *lifecycleTestCharacterRepo, *lifecycleTestQuestRepo, *lifecycleTestItemRepo, *gamedata.Manager, *infrartmp.RPCContext) {
	t.Helper()
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)

	quests := []models.QuestTemplate{
		{ID: 1686, Name: "Lì Xì Năm Mới", Type: 6, Gender: 2, MinLevel: 25, MaxLevel: 34, StartNPC: -2, FinishNPC: 721, MoneyNum: 500, MoneyType: 1},
		{ID: 1687, Name: "Lì Xì Năm Mới", Type: 6, Gender: 2, MinLevel: 35, MaxLevel: 44, StartNPC: -2, FinishNPC: 721, MoneyNum: 700, MoneyType: 3},
		{ID: 1688, Name: "Lì Xì Năm Mới", Type: 6, Gender: 2, MinLevel: 45, MaxLevel: 54, StartNPC: -2, FinishNPC: 721, MoneyNum: 1000, MoneyType: 3},
		{ID: 1689, Name: "Tân Niên Đại Hồng Bao", Type: 6, Gender: 2, MinLevel: 55, MaxLevel: 160, StartNPC: -2, FinishNPC: 721, MoneyNum: 1500, MoneyType: 3},
		{ID: 1690, Name: "Lì Xì \"Tự\" 1", Type: 6, Gender: 2, MinLevel: 30, MaxLevel: 200, StartNPC: -2, FinishNPC: -1, MoneyNum: 0, MoneyType: 1},
		{ID: 1691, Name: "Lì Xì \"Tự\" 2", Type: 6, Gender: 2, MinLevel: 10, MaxLevel: 160, StartNPC: -2, FinishNPC: 13, MoneyNum: 0, MoneyType: 1},
		{ID: 1692, Name: "Lì Xì \"Tự\" 3", Type: 6, Gender: 2, MinLevel: 10, MaxLevel: 160, StartNPC: -2, FinishNPC: 13, MoneyNum: 0, MoneyType: 1},
		{ID: 1693, Name: "Lễ Bao Kim \"Tự\"", Type: 6, Gender: 2, MinLevel: 10, MaxLevel: 160, StartNPC: -2, FinishNPC: 13, MoneyNum: 0, MoneyType: 1},
		{ID: 1762, Name: "Kẹo Mừng Năm Mới", Type: 6, Gender: 2, MinLevel: 25, MaxLevel: 34, StartNPC: -2, FinishNPC: 14, MoneyNum: 0, MoneyType: 1, AwardExpRe: 30000},
		{ID: 1763, Name: "Kẹo Mừng Năm Mới", Type: 6, Gender: 2, MinLevel: 35, MaxLevel: 44, StartNPC: -2, FinishNPC: 14, MoneyNum: 0, MoneyType: 2, AwardExpRe: 50000},
		{ID: 1764, Name: "Kẹo Mừng Năm Mới", Type: 6, Gender: 2, MinLevel: 45, MaxLevel: 54, StartNPC: -2, FinishNPC: 14, MoneyNum: 0, MoneyType: 2, AwardExpRe: 80000},
		{ID: 1765, Name: "Kẹo Mừng Năm Mới", Type: 6, Gender: 2, MinLevel: 55, MaxLevel: 160, StartNPC: -2, FinishNPC: 14, MoneyNum: 0, MoneyType: 2, AwardExpRe: 100000},
		{ID: 5417, Name: "Làm Thiệp Năm Mới", Type: 6, Gender: 2, MinLevel: 50, MaxLevel: 200, StartNPC: 243, FinishNPC: 243, MoneyNum: 0, MoneyType: 1},
		{ID: 9901, Name: "Nhiệm Vụ Ngày Thường", Type: 6, Gender: 2, MinLevel: 1, MaxLevel: 200, StartNPC: 10, FinishNPC: 10, MoneyNum: 100, MoneyType: 1},
	}
	rawQuests := make([]json.RawMessage, 0, len(quests))
	for _, q := range quests {
		b, err := json.Marshal(q)
		if err != nil {
			t.Fatalf("marshal quest %d: %v", q.ID, err)
		}
		rawQuests = append(rawQuests, b)
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, rawQuests); err != nil {
		t.Fatalf("load quest table: %v", err)
	}

	rawReqs := []json.RawMessage{}
	addReq := func(qid, itemID, num int) {
		b, _ := json.Marshal(models.QuestRequireTemplate{Qid: float64(qid), Kind: 1, Type: 29, ItemID: float64(itemID), Num: float64(num), Q: -1})
		rawReqs = append(rawReqs, b)
	}
	addReq(1691, 1161, 1)
	addReq(1691, 1162, 1)
	addReq(1692, 1161, 1)
	addReq(1692, 1162, 1)
	addReq(1692, 1163, 1)
	addReq(1693, 1161, 1)
	addReq(1693, 1162, 1)
	addReq(1693, 1163, 1)
	addReq(1693, 1164, 1)
	for _, qid := range []int{1762, 1763, 1764, 1765} {
		addReq(qid, 1288, 100)
	}
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, rawReqs)

	char := domainchar.NewCharacter(uuid.New(), "TetHero", 1, 1)
	char.ID = 100
	char.Level = level
	char.MoneyBind = 10
	char.Money = 20
	char.GoldBind = 30
	char.Gold = 40
	char.Experience = 50
	char.BagSlotNum = 30

	charRepo := &lifecycleTestCharacterRepo{char: char}
	questRepo := newLifecycleTestQuestRepo()
	itemRepo := newLifecycleTestItemRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	questSvc := appquest.NewService(questRepo, logger)
	questSvc.SetGameDataManager(gd)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetItemService(itemSvc)

	h := NewHandler(questSvc, logger)
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)
	h.SetAutoTaskSweepService(appquest.NewAutoTaskSweepService(nil, charRepo, nil))

	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetSceneInfo(9, 1)
	ctx := &infrartmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "100",
		Connection:  conn,
	}
	return h, questSvc, charRepo, questRepo, itemRepo, gd, ctx
}

func assertQuestRejected(t *testing.T, label string, resp interface{}) {
	t.Helper()
	m, ok := resp.(map[string]interface{})
	if !ok {
		t.Fatalf("%s: expected rejection map, got %T (%v)", label, resp, resp)
	}
	if flag, _ := m["flag"].(bool); flag {
		t.Fatalf("%s: expected flag=false, got %v", label, m)
	}
	if info, _ := m["info"].(string); info != wantTetLockMessage {
		t.Fatalf("%s: expected info %q, got %q", label, wantTetLockMessage, info)
	}
}

func TestFIX86A_LuckyMoneyExploitAndAll12Locked(t *testing.T) {
	h, questSvc, charRepo, _, itemRepo, gd, ctx := newFIX86QuestEnv(t, 60)

	for _, qid := range fix86LockedQuestIDs {
		tpl := gd.GetQuest(qid)
		if tpl == nil {
			t.Fatalf("missing template for %d", qid)
		}
		charRepo.char.Level = int(tpl.MinLevel)
		if charRepo.char.Level < 1 {
			charRepo.char.Level = 30
		}
		beforeMoneyBind := charRepo.char.MoneyBind
		beforeMoney := charRepo.char.Money
		beforeGoldBind := charRepo.char.GoldBind
		beforeGold := charRepo.char.Gold
		beforeExp := charRepo.char.Experience
		beforeItems := len(itemRepo.items)

		for _, npcID := range []int{-1, 243, 721} {
			resp, err := h.TakeQuest(ctx, []interface{}{float64(qid), float64(npcID)})
			if err != nil {
				t.Fatalf("TakeQuest(%d, %d) err: %v", qid, npcID, err)
			}
			assertQuestRejected(t, "TakeQuest", resp)
		}

		respBuild, err := h.TakeBuildQuest(ctx, []interface{}{float64(qid), float64(243)})
		if err != nil {
			t.Fatalf("TakeBuildQuest(%d) scalar err: %v", qid, err)
		}
		assertQuestRejected(t, "TakeBuildQuest scalar", respBuild)

		respBuildMap, err := h.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(qid), "nid": float64(243)}})
		if err != nil {
			t.Fatalf("TakeBuildQuest(%d) map err: %v", qid, err)
		}
		assertQuestRejected(t, "TakeBuildQuest map", respBuildMap)

		respFinish, err := h.FinishQuest(ctx, []interface{}{float64(qid)})
		if err != nil {
			t.Fatalf("FinishQuest(%d) err: %v", qid, err)
		}
		assertQuestRejected(t, "FinishQuest", respFinish)

		if ok, reason := questSvc.CanAcceptQuestWithSnapshot(ctx.Context, charRepo.char, tpl, map[int]bool{}, map[int]bool{}); ok || reason != wantTetLockMessage {
			t.Fatalf("CanAcceptQuestWithSnapshot(%d): got ok=%v reason=%q", qid, ok, reason)
		}
		if _, _, _, err := questSvc.AcceptQuestWithFeeInfo(ctx.Context, charRepo.char.ID, qid, nil); err == nil || appquest.RuleErrorMessage(err) != wantTetLockMessage {
			t.Fatalf("AcceptQuestWithFeeInfo(%d): got err=%v", qid, err)
		}
		if _, _, err := questSvc.CompleteQuestWithChoice(ctx.Context, charRepo.char.ID, qid, 0); err == nil || appquest.RuleErrorMessage(err) != wantTetLockMessage {
			t.Fatalf("CompleteQuestWithChoice(%d): got err=%v", qid, err)
		}

		if charRepo.char.MoneyBind != beforeMoneyBind || charRepo.char.Money != beforeMoney || charRepo.char.GoldBind != beforeGoldBind || charRepo.char.Gold != beforeGold || charRepo.char.Experience != beforeExp || len(itemRepo.items) != beforeItems {
			t.Fatalf("quest %d mutated character or bag state", qid)
		}
	}
}

func TestFIX86A_PreActive1689CannotFinish(t *testing.T) {
	h, _, charRepo, questRepo, itemRepo, _, ctx := newFIX86QuestEnv(t, 60)

	qp := domainquest.NewQuestProgress(charRepo.char.ID, 1689, nil)
	if err := questRepo.Save(ctx.Context, qp); err != nil {
		t.Fatalf("seed active 1689: %v", err)
	}
	beforeGoldBind := charRepo.char.GoldBind
	beforeItems := len(itemRepo.items)

	resp, err := h.FinishQuest(ctx, []interface{}{float64(1689)})
	if err != nil {
		t.Fatalf("FinishQuest(1689) err: %v", err)
	}
	assertQuestRejected(t, "FinishQuest pre-active 1689", resp)

	if charRepo.char.GoldBind != beforeGoldBind {
		t.Fatalf("pre-active 1689 granted goldBind: before=%d after=%d", beforeGoldBind, charRepo.char.GoldBind)
	}
	if len(itemRepo.items) != beforeItems {
		t.Fatalf("pre-active 1689 mutated bag: before=%d after=%d", beforeItems, len(itemRepo.items))
	}
}

func TestFIX86A_AutoTaskAndSweepReject12TetQuests(t *testing.T) {
	h, _, charRepo, _, itemRepo, _, ctx := newFIX86QuestEnv(t, 60)
	beforeMoneyBind := charRepo.char.MoneyBind
	beforeGold := charRepo.char.Gold
	beforeExp := charRepo.char.Experience
	beforeItems := len(itemRepo.items)

	for _, qid := range fix86LockedQuestIDs {
		if _, err := h.AutoTaskStart(ctx, []interface{}{float64(qid)}); err != nil {
			t.Fatalf("AutoTaskStart(%d) err: %v", qid, err)
		}
		resSweep, err := h.TaskSweepSure(ctx, []interface{}{float64(qid), false, float64(1), float64(0)})
		if err != nil {
			t.Fatalf("TaskSweepSure(%d) err: %v", qid, err)
		}
		if m, ok := resSweep.(map[string]interface{}); ok {
			if tid, _ := m["taskId"].(int); tid != 0 {
				t.Fatalf("TaskSweepSure(%d) started unexpectedly: %v", qid, m)
			}
		}
		if _, err := h.TaskFinishByGold(ctx, []interface{}{float64(qid), float64(1), float64(1), float64(0), false}); err != nil {
			t.Fatalf("TaskFinishByGold(%d) err: %v", qid, err)
		}
	}

	if charRepo.char.MoneyBind != beforeMoneyBind || charRepo.char.Gold != beforeGold || charRepo.char.Experience != beforeExp || len(itemRepo.items) != beforeItems {
		t.Fatalf("autoTask/sweep mutated character state")
	}
}

func TestFIX86A_NormalQuests5417AndDailyStillWork(t *testing.T) {
	h, _, charRepo, _, _, _, ctx := newFIX86QuestEnv(t, 60)

	for _, tc := range []struct {
		qid   int
		npcID int
	}{
		{qid: 5417, npcID: 243},
		{qid: 9901, npcID: 10},
	} {
		if resp, err := h.TakeQuest(ctx, []interface{}{float64(tc.qid), float64(tc.npcID)}); err != nil || resp != nil {
			t.Fatalf("TakeQuest(%d) failed: resp=%v err=%v", tc.qid, resp, err)
		}
		resp, err := h.FinishQuest(ctx, []interface{}{float64(tc.qid)})
		if err != nil {
			t.Fatalf("FinishQuest(%d) err: %v", tc.qid, err)
		}
		m, ok := resp.(map[string]interface{})
		if !ok || m["flag"] != true {
			t.Fatalf("FinishQuest(%d) expected flag=true, got %v", tc.qid, resp)
		}
	}
	if charRepo.char.MoneyBind != 110 {
		t.Fatalf("expected normal daily quest to award 100 moneyBind (total 110), got %d", charRepo.char.MoneyBind)
	}
}
