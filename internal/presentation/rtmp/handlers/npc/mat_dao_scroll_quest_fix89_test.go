// FIX_89 review tests: Mat Dao scroll entry outside open hours, Quest 4638 at NPC 300, and 240-minute scroll duration.
package npc_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

func TestMatDao_ScrollOutsideOpenHoursAndQuest4638AtNPC300(t *testing.T) {
	d, now, _ := newMatDaoTrip(t, mdExitMap, 1)
	*now = time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	d.charRepo.chars[1].Level = 121
	q := []models.QuestTemplate{
		{ID: 4638, Name: "Đến Mật Đạo Chờ Tin", Type: 2, MinLevel: 121, MaxLevel: 160, StartNPC: 541, FinishNPC: 300, Lm: -1},
	}
	b, _ := json.Marshal(q)
	var rows []json.RawMessage
	_ = json.Unmarshal(b, &rows)
	if err := d.gd.GetCache().LoadTable(models.TableQuest, rows); err != nil {
		t.Fatalf("load quest 4638: %v", err)
	}
	if _, err := d.questSvc.AcceptQuest(context.Background(), 1, 4638, nil); err != nil {
		t.Fatalf("accept 4638: %v", err)
	}
	if err := d.npcH.EnterMatDaoByScroll(d.ctx(1), 1, 60*time.Minute); err != nil {
		t.Fatalf("scroll enter at 10:00 ICT failed: %v", err)
	}
	d.at(mdFloor1Map, 1)
	if d.charRepo.chars[1].Gold != 100 {
		t.Fatalf("scroll entry must not deduct gold: %d", d.charRepo.chars[1].Gold)
	}

	d.click(1, mdExitNPC)
	var initPayload map[string]interface{}
	for _, m := range d.spies[1].msgs {
		if m.method == "npcFuncInit" && len(m.args) > 0 {
			if p, ok := m.args[0].(map[string]interface{}); ok {
				initPayload = p
			}
		}
	}
	if initPayload == nil {
		t.Fatalf("expected npcFuncInit from NPC 300, got %+v", d.spies[1].msgs)
	}
	if initPayload["npcType"] != 9 {
		t.Fatalf("NPC 300 npcType = %v, want 9 (transport)", initPayload["npcType"])
	}
	nq, _ := initPayload["npcQuest"].(map[string]interface{})
	qlist, _ := nq["list"].(map[string]interface{})
	if qlist["4638"] == nil {
		t.Fatalf("NPC 300 must include quest 4638, got %+v", nq)
	}
	if _, _, err := d.questSvc.CompleteQuest(context.Background(), 1, 4638); err != nil {
		t.Fatalf("finish 4638 at NPC 300 failed: %v", err)
	}

	if _, err := d.npcH.NpcFuncOther(d.ctx(1), []interface{}{float64(mdExitNPC), float64(1)}); err != nil {
		t.Fatalf("exit via 300: %v", err)
	}
	d.at(mdExitMap, 1)
	*now = time.Date(2026, 12, 29, 21, 0, 0, 0, gametime.ICT)
	d.script(1, mdEntryKey)
	d.at(mdFloor1Map, 1)
}

func TestMatDao_Scroll4HoursDuration(t *testing.T) {
	d, _, _ := newMatDaoTrip(t, mdExitMap, 1)
	if err := d.npcH.EnterMatDaoByScroll(d.ctx(1), 1, dungeonrun.MatDaoScroll4HDur); err != nil {
		t.Fatalf("4h scroll enter failed: %v", err)
	}
	d.at(mdFloor1Map, 1)
	run, ok := d.runSvc.ActiveRunForChar(1)
	if !ok || run.Dungeon != dungeonrun.MatDaoKey {
		t.Fatalf("expected active mat_dao run, got %v %v", run, ok)
	}
	if dur := run.EndAt.Sub(run.StartedAt); dur != 240*time.Minute {
		t.Fatalf("4h scroll run duration = %v, want 240m", dur)
	}
}
