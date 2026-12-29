// FIX_89 Part A tests: Mat Dao entry window, 20 gold fee, daily limit, party validation, rollback, NPC 1119, gate 1947, NPC 300 exit, and reconnect.
package npc_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

const (
	mdEntryNPC   = 61
	mdFloor3NPC  = 1119
	mdExitNPC    = 300
	mdFloor1Map  = 140106
	mdFloor2Map  = 140105
	mdFloor3Map  = 140104
	mdExitMap    = 15
	mdEntryKey   = "inst_door_enter_mat_dao"
	mdEntryMsg   = "Quân đoàn Hắc Lĩnh đang tràn vào Mật Đạo. Mở 21:00–22:00 mỗi ngày, cấp 30 trở lên, phí 20 vàng mỗi người, mỗi ngày vào một lần và ở tối đa 60 phút. Quái mạnh theo người cấp cao nhất trong nhóm."
	mdClosedMsg  = "Mật Đạo chỉ mở từ 21:00 đến 22:00 hằng ngày."
)

type memMatDaoDailyLimiter struct {
	mu   sync.Mutex
	used map[string]int
}

func newMemMatDaoDailyLimiter() *memMatDaoDailyLimiter {
	return &memMatDaoDailyLimiter{used: make(map[string]int)}
}

func (m *memMatDaoDailyLimiter) key(charID int64, itemID int, day time.Time) string {
	return fmt.Sprintf("%s|%d|%d", day.Format("2006-01-02"), charID, itemID)
}

func (m *memMatDaoDailyLimiter) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.key(charID, itemID, day)
	if m.used[k] >= limit {
		return false, nil
	}
	m.used[k]++
	return true, nil
}

func (m *memMatDaoDailyLimiter) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.key(charID, itemID, day)
	m.used[k] -= amount
	if m.used[k] < 0 {
		m.used[k] = 0
	}
	return nil
}

func newMatDaoTrip(t *testing.T, startMap int, ids ...int64) (*dungeonTrip, *time.Time, *memMatDaoDailyLimiter) {
	t.Helper()
	h := newDTHarness(t, ids, startMap)
	now := time.Date(2026, 12, 29, 21, 0, 0, 0, gametime.ICT)
	h.runSvc.SetClock(func() time.Time { return now })
	limiter := newMemMatDaoDailyLimiter()
	h.npcH.SetDailyUseLimiter(limiter)

	maps := []models.MapTemplate{
		{ID: 9, Name: "Đông Huyền Thành", SafeX: 2057, SafeY: 1309, Width: 3000, Height: 2000, T: 1},
		{ID: 15, Name: "Lê Dương Bắc", SafeX: 1126, SafeY: 760, Width: 2500, Height: 1800, T: 1},
		{ID: 140106, Name: "Mật Đạo 1", SafeX: 216, SafeY: 122, Width: 2000, Height: 1200, T: -1, CopyFlag: 3, ExpMulti: 2.0},
		{ID: 140105, Name: "Mật Đạo 2", SafeX: 1225, SafeY: 700, Width: 2000, Height: 1200, T: -1, CopyFlag: 3, ExpMulti: 2.0},
		{ID: 140104, Name: "Mật Đạo 3", SafeX: 1225, SafeY: 700, Width: 2000, Height: 1200, T: -1, CopyFlag: 3, ExpMulti: 2.5},
	}
	npcs := []models.NpcTemplate{
		{ID: mdEntryNPC, Name: "Trưởng Cận Vệ Mật Đạo", PosMapID: 15, PosX: 1746, PosY: 602},
		{ID: mdFloor3NPC, Name: "Sứ Giả Dịch Chuyển Tầng 3 Mật Đạo", PosMapID: 140105, PosX: 260, PosY: 150},
		{ID: mdExitNPC, Name: "Mật Đạo Tiểu Binh", PosMapID: 140106, PosX: 1346, PosY: 716, Type: 9, FuncInfo: "|15,Lê Dương Bắc,1000,1763,637|"},
	}
	gates := []models.SceneitemInstanceTemplate{
		{ID: 1947, Name: "Mật Đạo 2", PosMapID: 140104, PosX: 100, PosY: 100},
	}
	loadJSON := func(table string, v interface{}) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(b, &rows); err != nil {
			t.Fatal(err)
		}
		if err := h.gd.GetCache().LoadTable(table, rows); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	loadJSON(models.TableMap, maps)
	loadJSON(models.TableNpc, npcs)
	loadJSON(models.TableSceneitemInstance, gates)

	for _, id := range ids {
		h.charRepo.chars[id].Level = 50
		h.charRepo.chars[id].Gold = 100
		h.charRepo.chars[id].GoldBind = 100
		h.charRepo.chars[id].SelectedGoldType = 4
		h.charRepo.chars[id].Money = 5000
		h.charRepo.chars[id].MoneyBind = 5000
		h.charRepo.chars[id].SelectedMoneyType = 2
	}
	h.itemSvc.SetGameDataManager(h.gd)
	h.itemSvc.SetCharacterRepository(h.charRepo)
	return &dungeonTrip{dtHarness: h, ids: ids}, &now, limiter
}

func TestMatDao_OpenWindowAndPrompt(t *testing.T) {
	d, now, _ := newMatDaoTrip(t, mdExitMap, 1)

	d.click(1, mdEntryNPC)
	prompt, _ := d.menu(1)
	if prompt != mdEntryMsg {
		t.Fatalf("NPC 61 prompt = %q, want %q", prompt, mdEntryMsg)
	}

	for _, closed := range []time.Time{
		time.Date(2026, 12, 29, 20, 59, 59, 0, gametime.ICT),
		time.Date(2026, 12, 29, 22, 0, 0, 0, gametime.ICT),
	} {
		*now = closed
		d.script(1, mdEntryKey)
		d.at(mdExitMap, 1)
		if !d.heard(1, mdClosedMsg) {
			t.Fatalf("at %v expected %q, got %v", closed, mdClosedMsg, d.said(1))
		}
		if d.charRepo.chars[1].Gold != 100 || d.charRepo.chars[1].GoldBind != 100 {
			t.Fatalf("at %v gold changed: gold=%d bind=%d", closed, d.charRepo.chars[1].Gold, d.charRepo.chars[1].GoldBind)
		}
	}

	*now = time.Date(2026, 12, 29, 21, 0, 0, 0, gametime.ICT)
	d.script(1, mdEntryKey)
	d.at(mdFloor1Map, 1)
	run, ok := d.runSvc.ActiveRunForChar(1)
	if !ok || run.Dungeon != dungeonrun.MatDaoKey {
		t.Fatalf("expected active mat_dao run at 21:00:00, got %v %v", run, ok)
	}
	if dur := run.EndAt.Sub(run.StartedAt); dur != 60*time.Minute {
		t.Fatalf("duration = %v, want 60m", dur)
	}

	d2, now2, _ := newMatDaoTrip(t, mdExitMap, 1)
	*now2 = time.Date(2026, 12, 29, 21, 59, 59, 0, gametime.ICT)
	d2.script(1, mdEntryKey)
	d2.at(mdFloor1Map, 1)
}

func TestMatDao_GoldFeeAndSelectedType(t *testing.T) {
	d, _, _ := newMatDaoTrip(t, mdExitMap, 1)
	d.charRepo.chars[1].Gold = 19
	d.charRepo.chars[1].GoldBind = 100
	d.charRepo.chars[1].SelectedGoldType = 4
	d.script(1, mdEntryKey)
	d.at(mdExitMap, 1)
	if d.charRepo.chars[1].Gold != 19 || d.charRepo.chars[1].GoldBind != 100 {
		t.Fatalf("19 gold must be rejected untouched, got gold=%d bind=%d", d.charRepo.chars[1].Gold, d.charRepo.chars[1].GoldBind)
	}

	d.charRepo.chars[1].Gold = 20
	d.script(1, mdEntryKey)
	d.at(mdFloor1Map, 1)
	if d.charRepo.chars[1].Gold != 0 || d.charRepo.chars[1].GoldBind != 100 {
		t.Fatalf("expected 20 unbound gold deducted, got gold=%d bind=%d", d.charRepo.chars[1].Gold, d.charRepo.chars[1].GoldBind)
	}

	d2, _, _ := newMatDaoTrip(t, mdExitMap, 1)
	d2.charRepo.chars[1].Gold = 100
	d2.charRepo.chars[1].GoldBind = 50
	d2.charRepo.chars[1].SelectedGoldType = 3
	d2.script(1, mdEntryKey)
	d2.at(mdFloor1Map, 1)
	if d2.charRepo.chars[1].Gold != 100 || d2.charRepo.chars[1].GoldBind != 30 {
		t.Fatalf("expected 20 bound gold deducted, got gold=%d bind=%d", d2.charRepo.chars[1].Gold, d2.charRepo.chars[1].GoldBind)
	}
	foundUPP := false
	for _, m := range d2.spies[1].msgs {
		if m.method == "onUPP" && len(m.args) > 0 {
			if payload, ok := m.args[0].(map[string]interface{}); ok {
				if payload["goldBind"] == int64(30) {
					foundUPP = true
				}
			}
		}
	}
	if !foundUPP {
		t.Fatalf("expected onUPP with goldBind=30, got %+v", d2.spies[1].msgs)
	}
}

func TestMatDao_DailyLimitAndNextDay(t *testing.T) {
	d, now, _ := newMatDaoTrip(t, mdExitMap, 1)
	d.script(1, mdEntryKey)
	d.at(mdFloor1Map, 1)
	if _, err := d.npcH.NpcFuncOther(d.ctx(1), []interface{}{float64(mdExitNPC), float64(1)}); err != nil {
		t.Fatalf("exit via 300: %v", err)
	}
	d.at(mdExitMap, 1)
	goldBefore := d.charRepo.chars[1].Gold

	d.script(1, mdEntryKey)
	d.at(mdExitMap, 1)
	if d.charRepo.chars[1].Gold != goldBefore {
		t.Fatalf("2nd entry same day deducted gold: %d -> %d", goldBefore, d.charRepo.chars[1].Gold)
	}

	*now = now.Add(24 * time.Hour)
	d.script(1, mdEntryKey)
	d.at(mdFloor1Map, 1)
	if d.charRepo.chars[1].Gold != goldBefore-20 {
		t.Fatalf("next day entry should deduct 20 gold: %d -> %d", goldBefore, d.charRepo.chars[1].Gold)
	}
}

func TestMatDao_PartyValidationAndCreateRunRollback(t *testing.T) {
	t.Run("one member lacks gold", func(t *testing.T) {
		d, now, _ := newMatDaoTrip(t, mdExitMap, 1, 2, 3)
		d.charRepo.chars[3].Gold = 19
		d.script(1, mdEntryKey)
		d.at(mdExitMap, 1, 2, 3)
		for _, id := range []int64{1, 2} {
			if d.charRepo.chars[id].Gold != 100 {
				t.Fatalf("member %d lost gold: %d", id, d.charRepo.chars[id].Gold)
			}
		}
		if d.charRepo.chars[3].Gold != 19 {
			t.Fatalf("member 3 gold changed: %d", d.charRepo.chars[3].Gold)
		}
		if !d.heard(1, "P3") {
			t.Fatalf("expected error naming P3, got %v", d.said(1))
		}
		*now = *now
	})

	t.Run("CreateRun fails refunds gold and daily limit for all three", func(t *testing.T) {
		d, _, _ := newMatDaoTrip(t, mdExitMap, 1, 2, 3)
		d.runRepo.failCreate = true
		d.script(1, mdEntryKey)
		d.at(mdExitMap, 1, 2, 3)
		for _, id := range []int64{1, 2, 3} {
			if d.charRepo.chars[id].Gold != 100 {
				t.Fatalf("member %d gold not refunded: %d", id, d.charRepo.chars[id].Gold)
			}
		}
		if !d.heard(1, "đã hoàn lại phí") {
			t.Fatalf("expected fee refund message, got %v", d.said(1))
		}
		d.runRepo.failCreate = false
		d.script(1, mdEntryKey)
		d.at(mdFloor1Map, 1, 2, 3)
	})
}

func TestMatDao_RemoteEntryAndGatesAndNPC300(t *testing.T) {
	t.Run("remote entry from map 9 blocked", func(t *testing.T) {
		d, _, _ := newMatDaoTrip(t, 9, 1)
		d.script(1, mdEntryKey)
		d.at(9, 1)
		if d.charRepo.chars[1].Gold != 100 {
			t.Fatalf("remote entry changed gold: %d", d.charRepo.chars[1].Gold)
		}
	})

	t.Run("NPC 1119 and gate 1947 require active run", func(t *testing.T) {
		d, _, _ := newMatDaoTrip(t, mdFloor2Map, 1)
		d.click(1, mdFloor3NPC)
		d.at(mdFloor2Map, 1)

		d.conns[1].SetSceneInfo(mdFloor3Map, 1)
		d.sceneMgr.MoveToScene(1, mdFloor2Map, mdFloor3Map, d.conns[1])
		if _, err := d.sceneH.SceneChange(d.ctx(1), []interface{}{float64(1947)}); err != nil {
			t.Fatalf("SceneChange(1947): %v", err)
		}
		d.at(mdFloor3Map, 1)
	})

	t.Run("NPC 1119 moves party to floor 3 and gate 1947 returns to floor 2", func(t *testing.T) {
		d, _, _ := newMatDaoTrip(t, mdExitMap, 1, 2)
		d.script(1, mdEntryKey)
		d.at(mdFloor1Map, 1, 2)
		for _, id := range []int64{1, 2} {
			d.conns[id].SetSceneInfo(mdFloor2Map, id)
			d.sceneMgr.MoveToScene(1, mdFloor1Map, mdFloor2Map, d.conns[id])
			d.charRepo.chars[id].MapID = mdFloor2Map
		}
		d.click(1, mdFloor3NPC)
		d.at(mdFloor3Map, 1, 2)

		if _, err := d.sceneH.SceneChange(d.ctx(1), []interface{}{float64(1947)}); err != nil {
			t.Fatalf("SceneChange(1947): %v", err)
		}
		d.at(mdFloor2Map, 1, 2)
	})

	t.Run("NPC 300 leader exit brings member and closes run", func(t *testing.T) {
		d, _, _ := newMatDaoTrip(t, mdExitMap, 1, 2)
		d.script(1, mdEntryKey)
		d.at(mdFloor1Map, 1, 2)
		if _, err := d.npcH.NpcFuncOther(d.ctx(1), []interface{}{float64(mdExitNPC), float64(1)}); err != nil {
			t.Fatalf("NPC 300 exit: %v", err)
		}
		d.at(mdExitMap, 1, 2)
		if d.charRepo.chars[1].Money != 4000 {
			t.Fatalf("leader silver = %d, want 4000", d.charRepo.chars[1].Money)
		}
		if d.charRepo.chars[1].PosX != 1763 || d.charRepo.chars[1].PosY != 637 {
			t.Fatalf("leader pos = (%d,%d), want (1763,637)", d.charRepo.chars[1].PosX, d.charRepo.chars[1].PosY)
		}
		for _, id := range []int64{1, 2} {
			if _, ok := d.runSvc.ActiveRunForChar(id); ok {
				t.Fatalf("member %d still has active run after NPC 300 exit", id)
			}
			if d.conns[id].GetInstanceRunID() != 0 {
				t.Fatalf("member %d instanceRunID = %d, want 0", id, d.conns[id].GetInstanceRunID())
			}
		}
	})
}

func TestMatDao_ReconnectBeforeAndAfterExpiry(t *testing.T) {
	d, now, _ := newMatDaoTrip(t, mdExitMap, 1)
	d.script(1, mdEntryKey)
	d.at(mdFloor1Map, 1)
	run, ok := d.runSvc.ActiveRunForChar(1)
	if !ok {
		t.Fatal("missing run")
	}

	*now = now.Add(30 * time.Minute)
	ch1 := d.charRepo.chars[1].Clone()
	d.conns[1].SetInstanceRunID(0)
	d.life.HandlePreLogin(d.ctx(1), ch1)
	if ch1.MapID != mdFloor1Map || d.conns[1].GetInstanceRunID() != run.ID {
		t.Fatalf("reconnect before expiry failed: map=%d runID=%d want=%d", ch1.MapID, d.conns[1].GetInstanceRunID(), run.ID)
	}

	*now = now.Add(31 * time.Minute)
	ch2 := d.charRepo.chars[1].Clone()
	d.conns[1].SetInstanceRunID(0)
	d.life.HandlePreLogin(d.ctx(1), ch2)
	if ch2.MapID != 9 || d.conns[1].GetInstanceRunID() != 0 {
		t.Fatalf("reconnect after expiry failed: map=%d runID=%d want=9/0", ch2.MapID, d.conns[1].GetInstanceRunID())
	}
	if _, still := d.runSvc.ActiveRunForChar(1); still {
		t.Fatal("run should be closed after expired reconnect")
	}
}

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

