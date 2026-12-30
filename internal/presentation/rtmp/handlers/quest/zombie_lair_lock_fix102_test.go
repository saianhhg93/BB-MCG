// FIX_102 Part B tests verifying the 4 Zombie Lair quests (5468, 5469, 5471, 5472) are locked year-round.
package quest

import (
	"encoding/json"
	"testing"

	appquest "mcgame-server/internal/application/quest"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

var fix102LockedQuestIDs = []int{5468, 5469, 5471, 5472}

func loadFIX102Quests(t *testing.T, gd *gamedata.Manager) {
	t.Helper()
	quests := []models.QuestTemplate{
		{ID: 5468, Name: "Nhiệm Vụ Binh Đoàn Cương Thi", Type: 6, Gender: 2, MinLevel: 50, MaxLevel: 200, StartNPC: 1633, FinishNPC: 1633},
		{ID: 5469, Name: "Cổ Đồng đổi exp nhân vật", Type: 6, Gender: 2, MinLevel: 50, MaxLevel: 200, StartNPC: 1633, FinishNPC: 1633},
		{ID: 5471, Name: "Triệu Tập Vua Cương Thi", Type: 6, Gender: 2, MinLevel: 50, MaxLevel: 200, StartNPC: 1940, FinishNPC: 1940},
		{ID: 5472, Name: "Cổ Đồng đổi exp pet", Type: 6, Gender: 2, MinLevel: 50, MaxLevel: 200, StartNPC: 1633, FinishNPC: 1633},
	}
	raw := make([]json.RawMessage, 0, len(quests))
	for _, q := range quests {
		b, err := json.Marshal(q)
		if err != nil {
			t.Fatalf("marshal quest %d: %v", q.ID, err)
		}
		raw = append(raw, b)
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, raw); err != nil {
		t.Fatalf("load quest table: %v", err)
	}
}

func assertZLLockRejected(t *testing.T, label string, resp interface{}) {
	t.Helper()
	m, ok := resp.(map[string]interface{})
	if !ok {
		t.Fatalf("%s: expected rejection map, got %T (%v)", label, resp, resp)
	}
	if flag, _ := m["flag"].(bool); flag {
		t.Fatalf("%s: expected flag=false, got %v", label, m)
	}
	if info, _ := m["info"].(string); info != appquest.MsgZombieLairQuestLocked {
		t.Fatalf("%s: expected info %q, got %q", label, appquest.MsgZombieLairQuestLocked, info)
	}
}

func TestFIX102_ZombieLairQuestsLockedYearRound(t *testing.T) {
	h, questSvc, charRepo, questRepo, itemRepo, gd, ctx := newFIX86QuestEnv(t, 120)
	loadFIX102Quests(t, gd)

	for _, qid := range fix102LockedQuestIDs {
		tpl := gd.GetQuest(qid)
		if tpl == nil {
			t.Fatalf("missing template for %d", qid)
		}
		beforeMoneyBind := charRepo.char.MoneyBind
		beforeGold := charRepo.char.Gold
		beforeExp := charRepo.char.Experience
		beforeItems := len(itemRepo.items)

		for _, npcID := range []int{-1, 1633, 1940} {
			resp, err := h.TakeQuest(ctx, []interface{}{float64(qid), float64(npcID)})
			if err != nil {
				t.Fatalf("TakeQuest(%d, %d) err: %v", qid, npcID, err)
			}
			assertZLLockRejected(t, "TakeQuest", resp)
		}

		respBuild, err := h.TakeBuildQuest(ctx, []interface{}{float64(qid), float64(1633)})
		if err != nil {
			t.Fatalf("TakeBuildQuest(%d) scalar err: %v", qid, err)
		}
		assertZLLockRejected(t, "TakeBuildQuest scalar", respBuild)

		respBuildMap, err := h.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(qid), "nid": float64(1633)}})
		if err != nil {
			t.Fatalf("TakeBuildQuest(%d) map err: %v", qid, err)
		}
		assertZLLockRejected(t, "TakeBuildQuest map", respBuildMap)

		respFinish, err := h.FinishQuest(ctx, []interface{}{float64(qid)})
		if err != nil {
			t.Fatalf("FinishQuest(%d) err: %v", qid, err)
		}
		assertZLLockRejected(t, "FinishQuest", respFinish)

		if ok, reason := questSvc.CanAcceptQuestWithSnapshot(ctx.Context, charRepo.char, tpl, map[int]bool{}, map[int]bool{}); ok || reason != appquest.MsgZombieLairQuestLocked {
			t.Fatalf("CanAcceptQuestWithSnapshot(%d): got ok=%v reason=%q", qid, ok, reason)
		}
		if _, _, _, err := questSvc.AcceptQuestWithFeeInfo(ctx.Context, charRepo.char.ID, qid, nil); err == nil || appquest.RuleErrorMessage(err) != appquest.MsgZombieLairQuestLocked {
			t.Fatalf("AcceptQuestWithFeeInfo(%d): got err=%v", qid, err)
		}
		if _, _, err := questSvc.CompleteQuestWithChoice(ctx.Context, charRepo.char.ID, qid, 0); err == nil || appquest.RuleErrorMessage(err) != appquest.MsgZombieLairQuestLocked {
			t.Fatalf("CompleteQuestWithChoice(%d): got err=%v", qid, err)
		}

		if err := questRepo.Save(ctx.Context, domainquest.NewQuestProgress(charRepo.char.ID, qid, nil)); err != nil {
			t.Fatalf("seed active %d: %v", qid, err)
		}
		respPreActive, err := h.FinishQuest(ctx, []interface{}{float64(qid)})
		if err != nil {
			t.Fatalf("FinishQuest pre-active %d err: %v", qid, err)
		}
		assertZLLockRejected(t, "FinishQuest pre-active", respPreActive)

		if charRepo.char.MoneyBind != beforeMoneyBind || charRepo.char.Gold != beforeGold || charRepo.char.Experience != beforeExp || len(itemRepo.items) != beforeItems {
			t.Fatalf("quest %d mutated character or bag state", qid)
		}
	}
}
