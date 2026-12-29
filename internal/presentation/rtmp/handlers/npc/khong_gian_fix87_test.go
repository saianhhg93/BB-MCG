// FIX_87 Part A tests: Không Gian Đa Chiều entry, gates, exits, remote guards, isolation, expiry, and quest 5001.
package npc_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	kgTicketID   = 2352
	kgTicketName = "Sách Không Gian Đa Chiều"
	kgEntryNPC   = 1172
	kgDownNPC    = 2199
	kgUpNPC      = 2200
	kgExitNPC    = 2201
	kgReckNPC    = 1166
	kgFloor1Map  = 516
	kgFloor2Map  = 577
	kgVillageMap = 55
	kgQuestID    = 5001
	kgEntryKey   = "inst_door_enter_khong_gian_da_chieu"
	kgEntryMsg   = "Không Gian Đa Chiều có hai tầng, mỗi chuyến 60 phút. Yêu cầu cấp 50, mỗi người mang theo một [Sách Không Gian Đa Chiều]. Tầng 1 toàn quái bay, nhớ chuẩn bị vật phẩm bay."
	kgExitMsg    = "Bước qua vết nứt này sẽ rời khỏi Không Gian Đa Chiều. Muốn vào lại phải có Sách khác."
)

func newKhongGianTrip(t *testing.T, startMap int, ids ...int64) (*dungeonTrip, *time.Time) {
	t.Helper()
	h := newDTHarness(t, ids, startMap)
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	h.runSvc.SetClock(func() time.Time { return now })

	maps := []models.MapTemplate{
		{ID: 55, Name: "Điêu Linh Thôn", SafeX: 800, SafeY: 180, Width: 2000, Height: 1440, T: 1},
		{ID: 516, Name: "Tầng 1 Không Gian Đa Chiều", SafeX: 1500, SafeY: 1300, Width: 3200, Height: 2400, T: -1, CopyFlag: 3},
		{ID: 577, Name: "Tầng 2 Không Gian Đa Chiều", SafeX: 1225, SafeY: 700, Width: 1500, Height: 1000, T: -1, CopyFlag: 3},
	}
	npcs := []models.NpcTemplate{
		{ID: kgReckNPC, Name: "Reck - Cháu Trai Thôn Trưởng", PosMapID: 55, PosX: 1383, PosY: 373},
		{ID: kgEntryNPC, Name: "Lão Ông Điêu Linh", PosMapID: 55, PosX: 256, PosY: 1107},
		{ID: kgDownNPC, Name: "Vết Nứt Không Gian (Chuyển Xuống 1 Tầng)", PosMapID: 516, PosX: 1500, PosY: 1300},
		{ID: kgUpNPC, Name: "Vết Nứt Không Gian (Chuyển Lên 1 Tầng)", PosMapID: 577, PosX: 840, PosY: 520},
		{ID: kgExitNPC, Name: "Vết Nứt Không Gian (Rời Khỏi)", PosMapID: 516, PosX: 350, PosY: 2200},
	}
	items := []models.ItemTemplateTemplate{
		{ID: kgTicketID, Name: kgTicketName, T: 1440, StackMax: 1, Type: 508, UseType: 4},
		{ID: 293, Name: "Nghi Thức Thạch Bản", T: 1440, StackMax: 1, Type: 508, UseType: 4},
	}
	quests := []models.QuestTemplate{
		{ID: kgQuestID, Name: "Trục Xoay Không Gian", MinLevel: 50, MaxLevel: 160, StartNPC: kgReckNPC, FinishNPC: kgReckNPC, Rt: 2, Rn: 50000, Lm: 1, Type: 6, At: 1},
	}
	awards := []models.QuestAwardTemplate{
		{ID: 2070, Qid: kgQuestID, ItemID: kgTicketID, Num: 1, Kind: 1, Type: 29, B: 1},
	}
	loadJSONRows := func(table string, v interface{}) {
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
	loadJSONRows(models.TableMap, maps)
	loadJSONRows(models.TableNpc, npcs)
	loadJSONRows(models.TableItemTemplate, items)
	loadJSONRows(models.TableQuest, quests)
	loadJSONRows(models.TableQuestAward, awards)

	for _, id := range ids {
		h.charRepo.chars[id].Level = 50
		h.charRepo.chars[id].BagSlots = 60
		h.charRepo.chars[id].Money = 100000
	}
	h.itemSvc.SetGameDataManager(h.gd)
	h.itemSvc.SetCharacterRepository(h.charRepo)
	return &dungeonTrip{dtHarness: h, ids: ids}, &now
}

func giveBookAt(t *testing.T, d *dungeonTrip, cid int64, tid int, slotType domainitem.SlotType, slotIdx int, bound bool, expiryMs int64) *domainitem.Item {
	t.Helper()
	it := &domainitem.Item{
		CharacterID: cid,
		TemplateID:  tid,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    slotType,
		SlotIndex:   slotIdx,
		StackCount:  1,
		IsBound:     bound,
		Properties:  map[string]interface{}{"t": strconv.FormatInt(expiryMs, 10)},
	}
	if err := d.itemRepo.Create(context.Background(), it); err != nil {
		t.Fatalf("create book: %v", err)
	}
	return it
}

func allItemsOf(t *testing.T, d *dungeonTrip, cid int64, tid int) []*domainitem.Item {
	t.Helper()
	items, err := d.itemSvc.GetAllItems(context.Background(), cid)
	if err != nil {
		t.Fatal(err)
	}
	var out []*domainitem.Item
	for _, it := range items {
		if it != nil && it.TemplateID == tid {
			out = append(out, it)
		}
	}
	return out
}

func TestKhongGian_SoloEntryAndPrompt(t *testing.T) {
	d, now := newKhongGianTrip(t, kgVillageMap, 1)
	giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())

	d.click(1, kgEntryNPC)
	prompt, _ := d.menu(1)
	if prompt != kgEntryMsg {
		t.Fatalf("NPC 1172 prompt = %q, want %q", prompt, kgEntryMsg)
	}
	d.pick(1, "Vào phụ bản")
	d.at(kgFloor1Map, 1)
	if got := len(allItemsOf(t, d, 1, kgTicketID)); got != 0 {
		t.Fatalf("books left = %d, want 0", got)
	}
	run, ok := d.runSvc.ActiveRunForChar(1)
	if !ok {
		t.Fatal("expected active run after entering")
	}
	if dur := run.EndAt.Sub(run.StartedAt); dur != 60*time.Minute {
		t.Fatalf("run duration = %v, want 60m", dur)
	}
}

func TestKhongGian_PartyEntryAndValidation(t *testing.T) {
	t.Run("three valid members", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2, 3)
		for _, id := range []int64{1, 2, 3} {
			giveBookAt(t, d, id, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		}
		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1, 2, 3)
		run1, ok := d.runSvc.ActiveRunForChar(1)
		if !ok {
			t.Fatal("leader missing active run")
		}
		for _, id := range []int64{1, 2, 3} {
			if got := len(allItemsOf(t, d, id, kgTicketID)); got != 0 {
				t.Fatalf("member %d books left = %d, want 0", id, got)
			}
			if r, in := d.runSvc.ActiveRunForChar(id); !in || r.ID != run1.ID {
				t.Fatalf("member %d not in leader run", id)
			}
		}
	})

	t.Run("one missing book", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2, 3)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		giveBookAt(t, d, 2, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1, 2, 3)
		if len(allItemsOf(t, d, 1, kgTicketID)) != 1 || len(allItemsOf(t, d, 2, kgTicketID)) != 1 {
			t.Fatal("tickets must not be taken when a member is missing a book")
		}
		if !d.heard(1, "P3") || !d.heard(1, "thiếu ["+kgTicketName+"]") {
			t.Fatalf("unexpected message: %v", d.said(1))
		}
	})

	t.Run("one under level 50", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2, 3)
		d.charRepo.chars[2].Level = 49
		for _, id := range []int64{1, 2, 3} {
			giveBookAt(t, d, id, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		}
		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1, 2, 3)
		for _, id := range []int64{1, 2, 3} {
			if len(allItemsOf(t, d, id, kgTicketID)) != 1 {
				t.Fatalf("member %d lost ticket on level failure", id)
			}
		}
		if !d.heard(1, "P2") || !d.heard(1, "cấp 50") {
			t.Fatalf("unexpected message: %v", d.said(1))
		}
	})

	t.Run("one expired book", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2, 3)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		giveBookAt(t, d, 2, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		giveBookAt(t, d, 3, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(-time.Minute).UnixMilli())
		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1, 2, 3)
		for _, id := range []int64{1, 2, 3} {
			if len(allItemsOf(t, d, id, kgTicketID)) != 1 {
				t.Fatalf("member %d lost or deleted ticket on expired failure", id)
			}
		}
		if !d.heard(1, "P3: ["+kgTicketName+"] đã hết hạn") {
			t.Fatalf("expected expired message naming P3, got %v", d.said(1))
		}
	})

	t.Run("non leader rejected", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2)
		for _, id := range []int64{1, 2} {
			giveBookAt(t, d, id, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		}
		d.script(2, kgEntryKey)
		d.at(kgVillageMap, 1, 2)
		for _, id := range []int64{1, 2} {
			if len(allItemsOf(t, d, id, kgTicketID)) != 1 {
				t.Fatalf("member %d lost ticket on non-leader attempt", id)
			}
		}
		if !d.heard(2, "trưởng nhóm") {
			t.Fatalf("expected leader-only message, got %v", d.said(2))
		}
	})
}

func TestKhongGian_GatesAndRemoteScriptGuards(t *testing.T) {
	d, now := newKhongGianTrip(t, kgVillageMap, 1, 2)
	for _, id := range []int64{1, 2} {
		giveBookAt(t, d, id, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
	}

	d.click(1, kgDownNPC)
	d.at(kgVillageMap, 1, 2)

	d.script(1, kgEntryKey)
	d.at(kgFloor1Map, 1, 2)

	d.click(1, kgUpNPC)
	d.at(kgFloor1Map, 1, 2)

	d.click(1, kgDownNPC)
	d.at(kgFloor2Map, 1, 2)

	d.script(1, "inst_exit_2201")
	d.at(kgFloor2Map, 1, 2)
	if _, ok := d.runSvc.ActiveRunForChar(1); !ok {
		t.Fatal("exit script from floor 2 must not close the run")
	}

	d.click(1, kgDownNPC)
	d.at(kgFloor2Map, 1, 2)

	d.click(1, kgUpNPC)
	d.at(kgFloor1Map, 1, 2)
}

func TestKhongGian_RemoteEntryAndExitFromMap9(t *testing.T) {
	d, now := newKhongGianTrip(t, 9, 1)
	giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
	d.script(1, kgEntryKey)
	d.at(9, 1)
	if len(allItemsOf(t, d, 1, kgTicketID)) != 1 {
		t.Fatal("remote entry script from map 9 must not consume book")
	}
	if _, ok := d.runSvc.ActiveRunForChar(1); ok {
		t.Fatal("remote entry script from map 9 must not create run")
	}
	d.script(1, "inst_exit_2201")
	d.at(9, 1)
}

func TestKhongGian_ToMovableRejected(t *testing.T) {
	d, _ := newKhongGianTrip(t, kgVillageMap, 1)
	for _, target := range []int{kgFloor1Map, kgFloor2Map} {
		res, err := d.sceneH.ToMovable(d.ctx(1), []interface{}{float64(target), float64(100), float64(100)})
		if err != nil {
			t.Fatalf("ToMovable(%d) err: %v", target, err)
		}
		m, _ := res.(map[string]interface{})
		if m["success"] != false {
			t.Fatalf("ToMovable(%d) succeeded: %v", target, res)
		}
		d.at(kgVillageMap, 1)
	}
}

func TestKhongGian_Exit2201AndExpiryCloseRun(t *testing.T) {
	t.Run("exit via 2201", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1)
		d.click(1, kgExitNPC)
		prompt, _ := d.menu(1)
		if prompt != kgExitMsg {
			t.Fatalf("NPC 2201 prompt = %q, want %q", prompt, kgExitMsg)
		}
		d.pick(1, "Quay về")
		d.at(kgVillageMap, 1)
		if _, ok := d.runSvc.ActiveRunForChar(1); ok {
			t.Fatal("run must close after leaving via 2201")
		}
		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1)
		if !d.heard(1, "thiếu ["+kgTicketName+"]") {
			t.Fatalf("re-entry without ticket should fail: %v", d.said(1))
		}
	})

	t.Run("timeout after 60 minutes", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(2*time.Hour).UnixMilli())
		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1)
		*now = now.Add(60*time.Minute + time.Second)
		d.life.Tick(context.Background(), *now)
		d.at(9, 1)
		if _, ok := d.runSvc.ActiveRunForChar(1); ok {
			t.Fatal("run must close after 60-minute expiry")
		}
		d.conns[1].SetSceneInfo(kgVillageMap, 1)
		d.sceneMgr.MoveToScene(1, 9, kgVillageMap, d.conns[1])
		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1)
	})
}

func TestKhongGian_TwoPartiesIsolated(t *testing.T) {
	d, now := newKhongGianTrip(t, kgVillageMap, 1, 2)
	clear(d.groupRepo.groups)
	giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
	giveBookAt(t, d, 2, kgTicketID, domainitem.SlotTypeBag, 0, true, now.Add(time.Hour).UnixMilli())
	d.script(1, kgEntryKey)
	d.script(2, kgEntryKey)
	d.at(kgFloor1Map, 1, 2)
	r1, ok1 := d.runSvc.ActiveRunForChar(1)
	r2, ok2 := d.runSvc.ActiveRunForChar(2)
	if !ok1 || !ok2 || r1.ID == r2.ID {
		t.Fatalf("expected distinct runs, got %v %v", r1, r2)
	}
	ids1 := d.sceneMgr.GetSceneCharacterIDs(1, kgFloor1Map, r1.ID)
	ids2 := d.sceneMgr.GetSceneCharacterIDs(1, kgFloor1Map, r2.ID)
	_, has1 := ids1[1]
	_, has2In1 := ids1[2]
	_, has2 := ids2[2]
	_, has1In2 := ids2[1]
	if len(ids1) != 1 || !has1 || has2In1 || len(ids2) != 1 || !has2 || has1In2 {
		t.Fatalf("instance isolation broken: run1=%v run2=%v", ids1, ids2)
	}
}

func TestKhongGian_Quest5001WorksOutsideRun(t *testing.T) {
	d, _ := newKhongGianTrip(t, kgVillageMap, 1)
	d.take(1, kgQuestID, kgReckNPC)
	ch, err := d.charSvc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Money != 50000 {
		t.Fatalf("silver after taking 5001 = %d, want 50000", ch.Money)
	}
	d.finish(1, kgQuestID)
	books := allItemsOf(t, d, 1, kgTicketID)
	if len(books) != 1 || books[0].SlotType != domainitem.SlotTypeBag {
		t.Fatalf("expected 1 book in SlotTypeBag after finishing 5001, got %+v", books)
	}
}
