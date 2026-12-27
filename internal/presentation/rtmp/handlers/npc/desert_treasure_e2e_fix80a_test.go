// FIX_80A_R1 real-handler E2E test: 2-player party traverses Kho Báu Đại Mạc via actual RPC handlers.
package npc_test

import (
	"context"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
)

func (h *dtHarness) fightAndFinish(t *testing.T, leaderID int64, npcID int, participants []int64) string {
	t.Helper()
	res, err := h.npcH.ClickNpc(h.ctx(leaderID), []interface{}{float64(npcID)})
	if err != nil {
		t.Fatalf("ClickNpc(%d) err: %v", npcID, err)
	}
	resp, ok := res.(map[string]interface{})
	if !ok || resp["success"] != true {
		t.Fatalf("ClickNpc(%d) failed: %+v", npcID, res)
	}
	battleID, _ := resp["battleId"].(string)
	battle, err := h.bRepo.GetByID(battleID)
	if err != nil || battle == nil {
		t.Fatalf("battle %s not found for npc %d", battleID, npcID)
	}
	_ = h.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	for _, pid := range participants {
		if _, err := h.combatH.EndBattle(h.ctx(pid), []interface{}{battleID}); err != nil {
			t.Fatalf("combatH.EndBattle(npc=%d, p=%d): %v", npcID, pid, err)
		}
	}
	return battleID
}

func (h *dtHarness) seedActiveQuest(cid int64, qid int, objs ...domainquest.Objective) {
	_ = h.questRepo.Save(context.Background(), &domainquest.QuestProgress{
		CharacterID: cid, QuestID: qid, Status: domainquest.QuestStatusActive, Objectives: objs,
	})
}

func (h *dtHarness) countBagItem(cid int64, tid int) int {
	items, _ := h.itemSvc.GetInventory(context.Background(), cid)
	n := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.SlotType == domainitem.SlotTypeBag {
			n += it.StackCount
		}
	}
	return n
}

func TestDesertTreasure_FullTwoPlayerE2E(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2}, 14)
	ctx := context.Background()
	_, _ = h.itemSvc.AddItemToSlot(ctx, 1, 293, domainitem.ItemTypeConsumable, 1, true, domainitem.SlotTypeBag)
	_, _ = h.itemSvc.AddItemToSlot(ctx, 2, 293, domainitem.ItemTypeConsumable, 1, true, domainitem.SlotTypeBag)

	if _, err := h.npcH.NpcScript(h.ctx(1), []interface{}{"inst_door_enter_kho_bau_dai_mac"}); err != nil {
		t.Fatalf("entry NpcScript: %v", err)
	}
	if _, ok := h.runSvc.ActiveRunForChar(1); !ok {
		t.Fatal("expected active run after entering via NPC 198")
	}

	_, _ = h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1418)})
	if m, _ := h.conns[1].GetSceneInfo(); m != 500 {
		t.Fatalf("gate 1418 must reject before 1457, moved to %d", m)
	}

	h.seedActiveQuest(1, 1457,
		domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 324, Required: 1},
		domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 323, Required: 1},
	)
	h.fightAndFinish(t, 1, 684, []int64{1, 2})
	h.fightAndFinish(t, 1, 685, []int64{1, 2})
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1457)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1457) failed: res=%+v err=%v", res, err)
	}
	if _, err := h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1418)}); err != nil {
		t.Fatalf("SceneChange(1418): %v", err)
	}
	for _, pid := range []int64{1, 2} {
		if m, _ := h.conns[pid].GetSceneInfo(); m != 501 {
			t.Fatalf("p%d expected map 501, got %d", pid, m)
		}
	}

	h.fightAndFinish(t, 1, 898, []int64{1, 2})
	h.seedActiveQuest(1, 1458)
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1458)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1458) failed: res=%+v err=%v", res, err)
	}
	h.seedActiveQuest(1, 1459, domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 326, Required: 1})
	h.fightAndFinish(t, 1, 686, []int64{1, 2})
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1459)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1459) failed: res=%+v err=%v", res, err)
	}
	if _, err := h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1420)}); err != nil {
		t.Fatalf("SceneChange(1420): %v", err)
	}
	for _, pid := range []int64{1, 2} {
		if m, _ := h.conns[pid].GetSceneInfo(); m != 502 {
			t.Fatalf("p%d expected map 502, got %d", pid, m)
		}
	}

	if _, err := h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1427)}); err != nil {
		t.Fatalf("SceneChange(1427): %v", err)
	}
	if ch, _ := h.charSvc.GetByID(ctx, 1); ch.MapID != 502 || ch.PosX != 2835 || ch.PosY != 387 {
		t.Fatalf("portal 1427->1428 mismatch: map=%d (%d,%d)", ch.MapID, ch.PosX, ch.PosY)
	}

	h.seedActiveQuest(1, 1460)
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1460)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1460) failed: res=%+v err=%v", res, err)
	}
	h.seedActiveQuest(1, 1461, domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 325, Required: 1})
	h.fightAndFinish(t, 1, 687, []int64{1, 2})
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1461)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1461) failed: res=%+v err=%v", res, err)
	}
	h.seedActiveQuest(1, 5418, domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 327, Required: 1})
	h.fightAndFinish(t, 1, 688, []int64{1, 2})
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(5418)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(5418) failed: res=%+v err=%v", res, err)
	}
	if _, err := h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1422)}); err != nil {
		t.Fatalf("SceneChange(1422): %v", err)
	}
	for _, pid := range []int64{1, 2} {
		if m, _ := h.conns[pid].GetSceneInfo(); m != 503 {
			t.Fatalf("p%d expected map 503, got %d", pid, m)
		}
	}

	h.seedActiveQuest(1, 1462, domainquest.Objective{Type: domainquest.ObjectiveCollectItem, Target: 295, Required: 1})
	if _, err := h.npcH.ClickNpc(h.ctx(1), []interface{}{float64(195)}); err != nil {
		t.Fatalf("ClickNpc(195): %v", err)
	}
	if h.countBagItem(1, 295) != 1 {
		t.Fatal("expected item 295 from chest 195")
	}
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1462)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1462) failed: res=%+v err=%v", res, err)
	}
	if _, err := h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1425)}); err != nil {
		t.Fatalf("SceneChange(1425): %v", err)
	}
	for _, pid := range []int64{1, 2} {
		if m, _ := h.conns[pid].GetSceneInfo(); m != 504 {
			t.Fatalf("p%d expected map 504, got %d", pid, m)
		}
	}

	h.seedActiveQuest(1, 1463, domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 321, Required: 1})
	h.fightAndFinish(t, 1, 689, []int64{1, 2})
	for _, pid := range []int64{1, 2} {
		if h.countBagItem(pid, 4673) != 1 || h.countBagItem(pid, 5122) != 1 {
			t.Fatalf("p%d missing Pharaoh items: 4673=%d 5122=%d", pid, h.countBagItem(pid, 4673), h.countBagItem(pid, 5122))
		}
		ch, _ := h.charSvc.GetByID(ctx, pid)
		if ch.MoneyBind != 77039 {
			t.Fatalf("p%d expected Pharaoh moneyBind 77039, got %d", pid, ch.MoneyBind)
		}
	}
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1463)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1463) failed: res=%+v err=%v", res, err)
	}

	if _, err := h.npcH.NpcScript(h.ctx(1), []interface{}{"inst_exit_194"}); err != nil {
		t.Fatalf("exit 194 p1: %v", err)
	}
	if run, ok := h.runSvc.ActiveRunForChar(2); !ok || run.LeaderID != 2 || run.Dungeon != dungeonrun.DesertTreasureKey {
		t.Fatalf("expected p2 promoted to leader after p1 exited via NPC 194, got ok=%v run=%+v", ok, run)
	}
	if _, err := h.npcH.NpcScript(h.ctx(2), []interface{}{"inst_exit_194"}); err != nil {
		t.Fatalf("exit 194 p2: %v", err)
	}
	for _, pid := range []int64{1, 2} {
		if m, _ := h.conns[pid].GetSceneInfo(); m != 14 {
			t.Fatalf("p%d expected map 14 after exit 194, got %d", pid, m)
		}
		if h.conns[pid].GetInstanceRunID() != 0 {
			t.Fatalf("p%d instanceRunID should be 0 after exit 194", pid)
		}
		if _, still := h.runSvc.ActiveRunForChar(pid); still {
			t.Fatalf("p%d must not remain in run after exit 194", pid)
		}
	}
}
