// FIX_94 tests: both doors of Không Gian Ma Chiến, the thin air, the boss, its gate, the way out and Researcher XX, over the real handlers.
package npc_test

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	"mcgame-server/internal/application/dungeonrun"
	appsb "mcgame-server/internal/application/scheduleboss"
	appwarspace "mcgame-server/internal/application/warspace"
	domainpet "mcgame-server/internal/domain/pet"
	domainsb "mcgame-server/internal/domain/scheduleboss"
	"mcgame-server/internal/gamedata/models"
	warspacehandler "mcgame-server/internal/presentation/rtmp/handlers/warspace"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type wsStore struct {
	domainsb.StateRepo
	mu  sync.Mutex
	row *domainsb.BossState
}

func (m *wsStore) Get(context.Context, int, int) (*domainsb.BossState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.row == nil {
		return nil, nil
	}
	cp := *m.row
	return &cp, nil
}

func (m *wsStore) InsertMissing(_ context.Context, rows []domainsb.BossState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.row = &rows[0]
	return nil
}

func (m *wsStore) MarkKilled(_ context.Context, _, _ int, _ int64, next, now time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.row.IsAlive {
		return false, nil
	}
	m.row.IsAlive, m.row.LastKilledAt, m.row.NextSpawnAt = false, &now, next
	return true, nil
}

type wsPets struct{ made int }

func (p *wsPets) HasPetCapacity(context.Context, int64, int) (bool, error) { return true, nil }

func (p *wsPets) ContractPetsWithQuality(_ context.Context, _ int64, ids []int, _ int) ([]*domainpet.Pet, error) {
	p.made++
	return []*domainpet.Pet{{ID: 9, TemplateID: ids[0], Name: "Dê Con II"}}, nil
}

type wsTrip struct {
	*dungeonTrip
	space *warspacehandler.Handler
	buffs *memrepo.Buffs
	boss  *appsb.Service
	pets  *wsPets
	now   time.Time
}

func newWarSpaceTrip(t *testing.T, startMap int, ids ...int64) *wsTrip {
	t.Helper()
	d := newDungeonTrip(t, startMap, ids...)
	load := func(table string, v interface{}) {
		b, _ := json.Marshal(v)
		var rows []json.RawMessage
		_ = json.Unmarshal(b, &rows)
		if err := d.gd.GetCache().LoadTable(table, rows); err != nil {
			t.Fatal(err)
		}
	}
	maps := []models.MapTemplate{
		{ID: 9, Name: "Đông Huyền Thành", SafeX: 2057, SafeY: 1309, T: 1}, {ID: 30, Name: "Quyến Cố Thành", SafeX: 900, SafeY: 500, T: 1},
		{ID: 47, Name: "Không Gian Ma Chiến", SafeX: 1225, SafeY: 700, T: -1, CopyFlag: 3},
	}
	for _, p := range dungeonrun.WarSpaceGatePlaces {
		maps = append(maps, models.MapTemplate{ID: int64(p.MapID), Name: "Map " + strconv.Itoa(p.MapID), SafeX: 100, SafeY: 100, T: 1})
	}
	load(models.TableMap, maps)
	load(models.TableNpc, []models.NpcTemplate{
		{ID: 1094, Name: "Cổng Vào Không Gian Ma Chiến", PosMapID: 30, PosX: 1245, PosY: 481}, {ID: 171, Name: "Ma Chiến"},
		{ID: 242, Name: "Cổng Dịch Chuyển Không Gian Ma Chiến"}, {ID: 377, Name: "Nghiên Cứu Gia XX", PosMapID: 9, PosX: 2232, PosY: 890},
	})
	load(models.TableBuff, []models.BuffTemplate{{ID: 1175, Name: "Thiếu Dưỡng Khí"}})
	load(models.TableNpcCreature, []models.NpcCreatureTemplate{{ID: 1, Nid: 171, Cid: 324, Level: 110, BossFlag: 1}})
	for _, id := range ids {
		c := d.charRepo.chars[id]
		c.Gold, c.GoldBind, c.SelectedGoldType = 200, 0, 4
	}
	w := &wsTrip{dungeonTrip: d, buffs: memrepo.NewBuffs(), pets: &wsPets{}, now: time.Unix(1_800_000_000, 0)}
	store := &wsStore{}
	w.boss = appsb.New(store, appsb.NewConfigCache([]domainsb.BossConfig{{NID: 171, MapID: 23, Level: 110, Kind: domainsb.Ground, Tier: "mythic", IsActive: true}}), nil, nil, zap.NewNop())
	d.combatSvc.SetScheduleBossService(w.boss)
	w.space = warspacehandler.NewHandler(warspacehandler.Deps{
		Space:    appwarspace.New(store, 1, func() time.Time { return w.now }),
		Workshop: &appwarspace.Workshop{Items: d.itemSvc, Pets: w.pets, Name: strconv.Itoa},
		Battles:  d.combatH, Enemies: d.combatSvc, Doors: d.npcH, Data: d.gd, Server: d.srv,
	})
	w.boss.SetKillObserver(w.space.OnBossKilled)
	d.npcH.SetWarSpace(w.space)
	d.npcH.SetEntryBuffs(appbuff.NewService(w.buffs, d.gd, zap.NewNop()))
	w.space.Tick(context.Background())
	return w
}

func (w *wsTrip) spawns(mapID, channelID int) map[string]interface{} {
	list := map[string]interface{}{}
	w.space.AddTo(list, mapID, channelID)
	return list
}

func (w *wsTrip) gateMap() int {
	w.t.Helper()
	for _, p := range dungeonrun.WarSpaceGatePlaces {
		if w.spawns(p.MapID, 1)["242"] != nil {
			return p.MapID
		}
	}
	return 0
}

func (w *wsTrip) stand(mapID int) {
	for _, id := range w.ids {
		w.conns[id].SetSceneInfo(mapID, id)
		w.charRepo.chars[id].MapID = mapID
	}
}

func TestWarSpacePaidDoorChargesEveryoneAndLeavesThinAir(t *testing.T) {
	w := newWarSpaceTrip(t, 30, 1, 2)
	if w.spawns(30, 2)["1094"] == nil {
		t.Fatal("the paid door is missing at Quyến Cố Thành")
	}
	w.click(1, 1094)
	w.pick(1, "Vào phụ bản")
	w.at(47, 1, 2)
	for _, id := range w.ids {
		if g := w.charRepo.chars[id].Gold; g != 25 {
			t.Fatalf("player %d has %d gold, want 25", id, g)
		}
		rows, _ := w.buffs.ListByCharacter(context.Background(), id)
		if len(rows) != 1 || rows[0].BuffID != 1175 || rows[0].ExpiresAt == nil {
			t.Fatalf("player %d thin air: %+v", id, rows)
		}
		if left := time.Until(*rows[0].ExpiresAt); left < 89*time.Minute || left > 90*time.Minute {
			t.Fatalf("thin air lasts %v", left)
		}
	}
	run, _ := w.runSvc.ActiveRunForChar(1)
	if run.EndAt.Sub(run.StartedAt) != time.Hour {
		t.Fatalf("stay %v", run.EndAt.Sub(run.StartedAt))
	}
	if w.spawns(47, 1)["242"] == nil {
		t.Fatal("no way out on map 47")
	}
	w.click(1, 242)
	w.pick(1, "Quay về Quyến Cố Thành")
	w.at(30, 1)
	w.at(47, 2)
}

func TestWarSpacePaidDoorRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		set  func(w *wsTrip)
		want string
	}{
		"level": {func(w *wsTrip) { w.charRepo.chars[2].Level = 79 }, "chưa đạt cấp 80"},
		"gold":  {func(w *wsTrip) { w.charRepo.chars[2].Gold = 174 }, "không đủ 175 vàng"},
		"air": {func(w *wsTrip) {
			_, _ = appbuff.NewService(w.buffs, w.gd, zap.NewNop()).AddOrRefresh(context.Background(), 2, appbuff.AddRequest{BuffID: 1175, BuffType: 1, Duration: time.Hour})
		}, "đang Thiếu Dưỡng Khí"},
	} {
		w := newWarSpaceTrip(t, 30, 1, 2)
		tc.set(w)
		w.script(1, "inst_door_enter_khong_gian_ma_chien")
		w.at(30, 1, 2)
		if !w.heard(1, tc.want) || w.charRepo.chars[1].Gold != 200 {
			t.Fatalf("%s: heard %v, gold %d", name, w.said(1), w.charRepo.chars[1].Gold)
		}
	}
	w := newWarSpaceTrip(t, 9, 1)
	w.script(1, "inst_door_enter_khong_gian_ma_chien")
	w.at(9, 1)
}

func TestWarSpaceBossOpensAFreeGateForOneHour(t *testing.T) {
	w := newWarSpaceTrip(t, 23, 1, 2)
	if w.spawns(23, 1)["171"] == nil || w.spawns(23, 2)["171"] != nil || w.gateMap() != 0 {
		t.Fatal("before the kill: boss on channel 1 only and no gate")
	}
	w.click(1, 171)
	b, _ := w.combatSvc.GetPlayerBattle(2)
	if b == nil || b.BossCtx == nil || b.BossCtx.BossNID != 171 || b.BossCtx.Source != "schedule" {
		t.Fatalf("the group is not in the boss battle: %+v; heard %v", b, w.said(1))
	}
	for i := 0; i < 2; i++ {
		if err := w.boss.OnBossKilled(context.Background(), 171, 1, 1); err != nil {
			t.Fatal(err)
		}
	}
	gate := w.gateMap()
	if gate == 0 || w.spawns(23, 1)["171"] != nil || !w.heard(1, "Map "+strconv.Itoa(gate)) {
		t.Fatalf("after the kill: gate %d, heard %v", gate, w.said(1))
	}
	if n := len(w.all(1, "onSystemMidMsg")); n != 1 {
		t.Fatalf("announced %d times", n)
	}
	if w.spawns(gate, 2)["242"] != nil {
		t.Fatal("the gate stands on another channel")
	}
}

func TestWarSpaceFreeGateRules(t *testing.T) {
	w := newWarSpaceTrip(t, 23, 1)
	_ = w.boss.OnBossKilled(context.Background(), 171, 1, 1)
	gate := w.gateMap()
	w.script(1, "ma_chien_gate_enter")
	if gate != 15 {
		t.Fatalf("gate on map %d, want 15", gate)
	}
	w.at(23, 1)
	w.stand(gate)
	w.charRepo.chars[1].Level = 49
	w.click(1, 242)
	w.pick(1, "Vào")
	w.at(gate, 1)
	w.charRepo.chars[1].Level = 50
	w.conns[1].SetChannelID(2)
	w.script(1, "ma_chien_gate_enter")
	w.at(gate, 1)
	w.conns[1].SetChannelID(1)
	w.now = w.now.Add(time.Hour)
	w.script(1, "ma_chien_gate_enter")
	w.at(gate, 1)
	if !w.heard(1, "đã đóng lại") {
		t.Fatalf("heard %v", w.said(1))
	}
	w.now = w.now.Add(-time.Minute)
	w.script(1, "ma_chien_gate_enter")
	w.at(47, 1)
	if w.charRepo.chars[1].Gold != 200 {
		t.Fatalf("the free gate cost %d gold", 200-w.charRepo.chars[1].Gold)
	}
	w.now = w.now.Add(time.Minute)
	w.space.Tick(context.Background())
	if w.gateMap() != 0 {
		t.Fatal("the gate is still shown after one hour")
	}
}

func TestWarSpaceBossRefusals(t *testing.T) {
	w := newWarSpaceTrip(t, 23, 1, 2)
	w.click(2, 171)
	if !w.heard(2, "nhóm trưởng") {
		t.Fatalf("a member started the fight: %v", w.said(2))
	}
	w.stand(30)
	w.click(1, 171)
	w.stand(23)
	w.conns[1].SetChannelID(2)
	w.click(1, 171)
	if b, _ := w.combatSvc.GetPlayerBattle(1); b != nil {
		t.Fatal("the boss was fought from afar")
	}
}

func TestWarSpaceResearcher(t *testing.T) {
	w := newWarSpaceTrip(t, 9, 1)
	w.click(1, 377)
	if len(w.all(1, "onList")) != 0 {
		t.Fatal("the workshop opens without any part")
	}
	for _, id := range dungeonrun.WarSpacePartIDs {
		w.give(1, id, 1)
	}
	w.click(1, 377)
	w.pick(1, "Lắp ráp")
	if w.pets.made != 0 || !w.heard(1, "[1526]") {
		t.Fatalf("made %d, heard %v", w.pets.made, w.said(1))
	}
	w.give(1, 1526, 1)
	w.stand(30)
	w.script(1, "ma_chien_assemble")
	if w.pets.made != 0 {
		t.Fatal("assembled from another map")
	}
	w.stand(9)
	w.script(1, "ma_chien_assemble")
	w.script(1, "ma_chien_assemble")
	if w.pets.made != 1 || len(w.all(1, "onAddPet")) != 1 || w.countBagItem(1, 1526) != 0 {
		t.Fatalf("made %d, told %d", w.pets.made, len(w.all(1, "onAddPet")))
	}
}
