// FIX_80A_R1 real-handler integration tests for R2 (mid-battle kick) and R3 scenarios.
package npc_test

import (
	"context"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
)

func (h *dtHarness) enterRun(t *testing.T, ids []int64) *dungeonrun.Run {
	t.Helper()
	for _, cid := range ids {
		_, _ = h.itemSvc.AddItemToSlot(context.Background(), cid, 293, domainitem.ItemTypeConsumable, 1, true, domainitem.SlotTypeBag)
	}
	if _, err := h.npcH.NpcScript(h.ctx(ids[0]), []interface{}{"inst_door_enter_kho_bau_dai_mac"}); err != nil {
		t.Fatalf("enterRun NpcScript: %v", err)
	}
	run, ok := h.runSvc.ActiveRunForChar(ids[0])
	if !ok {
		t.Fatal("expected active run after entry")
	}
	return run
}

func TestDesertTreasure_MidBattleKickEvictsImmediatelyOnEndBattle(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2}, 14)
	run := h.enterRun(t, []int64{1, 2})
	for _, cid := range []int64{1, 2} {
		h.conns[cid].SetSceneInfo(504, cid)
		h.sceneMgr.MoveToScene(1, 500, 504, h.conns[cid])
	}

	res, err := h.npcH.ClickNpc(h.ctx(1), []interface{}{float64(689)})
	if err != nil {
		t.Fatalf("ClickNpc(689): %v", err)
	}
	battleID := res.(map[string]interface{})["battleId"].(string)
	h.conns[1].SetBattleID(battleID)
	h.conns[2].SetBattleID(battleID)

	if _, err := h.groupH.GroupKick(h.ctx(1), []interface{}{float64(2)}); err != nil {
		t.Fatalf("GroupKick(2): %v", err)
	}
	if !h.runSvc.HasPendingEvict(2) {
		t.Fatal("expected player 2 marked pending evict while in battle")
	}
	if m, _ := h.conns[2].GetSceneInfo(); m != 504 {
		t.Fatalf("kicked player in battle must stay on map 504 until EndBattle, got %d", m)
	}

	battle, _ := h.bRepo.GetByID(battleID)
	_ = h.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	if _, err := h.combatH.EndBattle(h.ctx(2), []interface{}{battleID}); err != nil {
		t.Fatalf("combatH.EndBattle(2): %v", err)
	}

	if m, _ := h.conns[2].GetSceneInfo(); m != 9 {
		t.Fatalf("R2: player 2 must be evicted to map 9 immediately on EndBattle, got map %d", m)
	}
	if h.conns[2].GetInstanceRunID() != 0 {
		t.Fatalf("R2: player 2 instanceRunID must be 0, got %d", h.conns[2].GetInstanceRunID())
	}
	if _, still := h.runSvc.ActiveRunForChar(2); still {
		t.Fatalf("R2: player 2 must be left from run %d immediately", run.ID)
	}
	if h.countBagItem(2, 4673) != 1 || h.countBagItem(2, 5122) != 1 {
		t.Fatalf("R2: kicked player who won Pharaoh must still receive rewards: 4673=%d 5122=%d", h.countBagItem(2, 4673), h.countBagItem(2, 5122))
	}
}

func TestDesertTreasure_LeaderLeavesMemberStaysAndBecomesLeader(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2, 3}, 14)
	_ = h.enterRun(t, []int64{1, 2, 3})

	h.conns[1].SetSceneInfo(9, 1)
	h.sceneMgr.MoveToScene(1, 500, 9, h.conns[1])

	run, ok := h.runSvc.ActiveRunForChar(2)
	if !ok || run.LeaderID != 2 {
		t.Fatalf("expected member 2 (earliest join_order) promoted to leader, got ok=%v run=%+v", ok, run)
	}
	for _, cid := range []int64{2, 3} {
		if m, _ := h.conns[cid].GetSceneInfo(); m != 500 {
			t.Fatalf("member %d should stay in map 500, got %d", cid, m)
		}
	}
}

func TestDesertTreasure_TwoPlayerGroupLeaveKeepsSurvivor(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2}, 14)
	_ = h.enterRun(t, []int64{1, 2})

	if _, err := h.groupH.GroupLeave(h.ctx(2), nil); err != nil {
		t.Fatalf("GroupLeave(2): %v", err)
	}
	if m, _ := h.conns[2].GetSceneInfo(); m != 9 || h.conns[2].GetInstanceRunID() != 0 {
		t.Fatalf("leaving member 2 should be evicted to map 9, got map=%d run=%d", m, h.conns[2].GetInstanceRunID())
	}
	if _, ok := h.runSvc.ActiveRunForChar(1); !ok {
		t.Fatal("survivor leader 1 must remain in run after 2-player group disband")
	}

	h.seedActiveQuest(1, 1457,
		domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 324, Required: 1},
		domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 323, Required: 1},
	)
	h.fightAndFinish(t, 1, 684, []int64{1})
	h.fightAndFinish(t, 1, 685, []int64{1})
	if res, err := h.questH.FinishQuest(h.ctx(1), []interface{}{float64(1457)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("survivor FinishQuest(1457) failed: res=%+v err=%v", res, err)
	}
	if _, err := h.sceneH.SceneChange(h.ctx(1), []interface{}{float64(1418)}); err != nil {
		t.Fatalf("survivor SceneChange(1418): %v", err)
	}
	if m, _ := h.conns[1].GetSceneInfo(); m != 501 {
		t.Fatalf("survivor should advance to map 501, got %d", m)
	}
}

func TestDesertTreasure_ChangeLineSameVsDifferentChannel(t *testing.T) {
	h := newDTHarness(t, []int64{1}, 14)
	_ = h.enterRun(t, []int64{1})

	if _, err := h.authH.ChangeLine(h.ctx(1), []interface{}{float64(1)}); err != nil {
		t.Fatalf("same-channel ChangeLine: %v", err)
	}
	if m, _ := h.conns[1].GetSceneInfo(); m != 500 || h.conns[1].GetInstanceRunID() == 0 {
		t.Fatalf("same-channel ChangeLine must keep run on map 500, got map=%d run=%d", m, h.conns[1].GetInstanceRunID())
	}

	if _, err := h.authH.ChangeLine(h.ctx(1), []interface{}{float64(2)}); err != nil {
		t.Fatalf("different-channel ChangeLine: %v", err)
	}
	if m, _ := h.conns[1].GetSceneInfo(); m != 9 || h.conns[1].GetInstanceRunID() != 0 {
		t.Fatalf("different-channel ChangeLine must evict to map 9, got map=%d run=%d", m, h.conns[1].GetInstanceRunID())
	}
	if _, still := h.runSvc.ActiveRunForChar(1); still {
		t.Fatal("different-channel ChangeLine must mark member left")
	}
}

func TestDesertTreasure_UseTrackBlockedWithoutConsumingItem(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2}, 14)
	_, _ = h.groupH.GroupLeave(h.ctx(2), nil)
	_ = h.enterRun(t, []int64{1})
	_, _ = h.itemSvc.AddItemToSlot(context.Background(), 2, 1034, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)

	if _, err := h.itemH.UseTrack(h.ctx(2), []interface{}{"P1"}); err != nil {
		t.Fatalf("UseTrack err: %v", err)
	}
	if m, _ := h.conns[2].GetSceneInfo(); m != 14 {
		t.Fatalf("UseTrack must not teleport outsider into map 500, got %d", m)
	}
	if h.countBagItem(2, 1034) != 1 {
		t.Fatalf("UseTrack must not consume tracking item, got %d", h.countBagItem(2, 1034))
	}
}

func TestDesertTreasure_ThreePlayerBoss684QuestKillCredit(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2, 3}, 14)
	_ = h.enterRun(t, []int64{1, 2, 3})
	for _, cid := range []int64{1, 2, 3} {
		h.seedActiveQuest(cid, 1457,
			domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 324, Required: 1},
			domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 323, Required: 1},
		)
	}

	h.fightAndFinish(t, 1, 684, []int64{1, 2, 3})
	for _, cid := range []int64{1, 2, 3} {
		qp, _ := h.questRepo.FindByCharacterAndQuest(context.Background(), cid, 1457)
		if qp == nil || qp.Objectives[0].Current != 1 {
			t.Fatalf("expected p%d quest 1457 kill credit for 324 = 1, got %+v", cid, qp)
		}
	}
}
