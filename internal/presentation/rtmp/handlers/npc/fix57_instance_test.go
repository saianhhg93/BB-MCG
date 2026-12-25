// FIX_57 regression tests on Flash and H5: the door of Mê Huyễn Động leads to the instance map 2003, and the steles,
// bosses, portals and exits of Thám Hiểm Di Tích and Mê Huyễn Động open in the order of the original scripts.
package npc

import (
	"context"
	"fmt"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/instancerun"
	appitem "mcgame-server/internal/application/item"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix57Wire struct {
	kind string
	mu   sync.Mutex
	sent map[string][][]interface{}
}

func (w *fix57Wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sent[method] = append(w.sent[method], args)
	return nil
}
func (w *fix57Wire) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return w.WriteCommand(ctx, m, a)
}
func (w *fix57Wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix57Wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix57Wire) Kind() string                                          { return w.kind }
func (w *fix57Wire) Close() error                                          { return nil }

type fix57Lists struct{ revealed []map[int]struct{} }

func (l *fix57Lists) PushNPCList(_ context.Context, _ *infrartmp.Connection, _ int64, _ int, revealed map[int]struct{}) {
	l.revealed = append(l.revealed, revealed)
}

type fix57Trip struct {
	t     *testing.T
	h     *Handler
	ctx   *infrartmp.RPCContext
	wire  *fix57Wire
	runs  *instancerun.Service
	lists *fix57Lists
	items *memrepo.Items
}

func newFix57Trip(t *testing.T, kind string) *fix57Trip {
	t.Helper()
	log := zap.NewNop()
	rows := []string{`{"id":3018,"name":"Hoa Mê Ảo","stack_max":99}`}
	for id := 6099; id <= 6103; id++ {
		rows = append(rows, fmt.Sprintf(`{"id":%d,"name":"Bảo Thạch %d","stack_max":99}`, id, id))
	}
	data := memrepo.GameData(t, map[string][]string{"TBL_ITEM_TEMPLATE": rows})
	items := memrepo.NewItems(&domainitem.Item{
		ID: 900, CharacterID: 1, TemplateID: 3018, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, StackCount: 1,
	})
	repo := &npcHealCharacterRepo{char: &domainchar.Character{ID: 1, Name: "tester", Level: 80, MapID: 33, BagSlots: 60}}
	itemService := appitem.NewService(items, log)
	itemService.SetGameDataManager(data)
	itemService.SetCharacterRepository(repo)
	scenes := infrartmp.NewSceneManager()
	h := NewHandler(appscene.NewService(repo, nil, nil, nil, log), appchar.NewService(repo, log), nil, scenes, nil, log)
	h.SetGameDataManager(data)
	h.itemService = itemService
	trip := &fix57Trip{t: t, h: h, runs: instancerun.NewService(), lists: &fix57Lists{}, items: items,
		wire: &fix57Wire{kind: kind, sent: map[string][][]interface{}{}}}
	h.SetInstanceRuns(trip.runs, trip.lists)
	conn := infrartmp.NewConnection(1, nil, nil, log)
	conn.SetProtocol(kind)
	conn.SetTransport(trip.wire)
	conn.SetCharacter("1")
	conn.SetSceneInfo(33, 1)
	trip.ctx = &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn, ConnID: 1}
	return trip
}

func (r *fix57Trip) mapID() int {
	id, _ := r.ctx.Connection.GetSceneInfo()
	return id
}

func (r *fix57Trip) click(npcID int) bool {
	r.t.Helper()
	handled, _, err := r.h.tryHandleInstanceRunClick(r.ctx, 1, npcID)
	if err != nil {
		r.t.Fatalf("click %d: %v", npcID, err)
	}
	return handled
}

func (r *fix57Trip) enter(key string, want int) {
	r.t.Helper()
	if _, err := r.h.handleInstanceDoorScript(r.ctx, 1, "inst_door_enter_"+key); err != nil {
		r.t.Fatal(err)
	}
	r.at(want)
}

func (r *fix57Trip) at(want int) {
	r.t.Helper()
	enter := r.wire.sent["onSceneEnter"]
	if r.mapID() != want || len(enter) == 0 || enter[len(enter)-1][0] != want {
		r.t.Fatalf("on map %d, want %d; onSceneEnter %v", r.mapID(), want, enter)
	}
}

func (r *fix57Trip) win(npcID int) {
	battle := &domaincombat.Battle{BossCtx: &domaincombat.BossContext{BossNID: npcID, Source: instanceBattleSource}}
	r.h.OnInstanceBattleWon(r.ctx, 1, battle)
	r.h.OnInstanceBattleWon(r.ctx, 1, battle)
}

func (r *fix57Trip) hidden(npcID int) bool {
	_, ok := r.runs.HiddenNPCs(1, r.mapID())[npcID]
	return ok
}

func forFix57Clients(t *testing.T, run func(*testing.T, *fix57Trip)) {
	for name, kind := range map[string]string{"Flash": "rtmp", "H5": "ws"} {
		t.Run(name, func(t *testing.T) { run(t, newFix57Trip(t, kind)) })
	}
}

func TestFix57_MeHuyenDongRunsOnItsInstanceMaps(t *testing.T) {
	forFix57Clients(t, func(t *testing.T, r *fix57Trip) {
		r.enter("me_huyen_dong", 2003)
		if r.items.Total(3018) != 0 {
			t.Fatal("the ticket was not taken")
		}
		if !r.hidden(1620) || !r.click(1620) || r.mapID() != 2003 {
			t.Fatal("the portal is open before Vong Hồn is beaten")
		}
		r.win(1619)
		if r.hidden(1620) || !r.hidden(1619) || len(r.lists.revealed) != 1 {
			t.Fatalf("after Vong Hồn: %v", r.lists.revealed)
		}
		r.click(1620)
		r.at(2004)
		r.win(1621)
		if !r.hidden(1624) {
			t.Fatal("Cự Ma Mê Huyễn came after one guard")
		}
		r.win(1622)
		if r.hidden(1624) || !r.hidden(1626) || !r.click(1626) {
			t.Fatal("the order of the last boss and the exit is wrong")
		}
		r.win(1624)
		if r.hidden(1626) || r.click(1626) {
			t.Fatal("the exit stays closed after the last boss")
		}
		if _, err := r.h.handleInstanceDoorScript(r.ctx, 1, "inst_exit_1626"); err != nil {
			t.Fatal(err)
		}
		r.at(33)
		if _, err := r.h.handleInstanceDoorScript(r.ctx, 1, "inst_door_enter_me_huyen_dong"); err != nil || r.mapID() != 33 {
			t.Fatalf("entered without a ticket: map %d, err %v", r.mapID(), err)
		}
	})
}

func TestFix57_ThamHiemFirstFloorOpensWithFiveStones(t *testing.T) {
	forFix57Clients(t, func(t *testing.T, r *fix57Trip) {
		r.enter("tham_hiem_di_tich", 582)
		r.click(2476)
		if r.runs.Done(1, 2476) {
			t.Fatal("a stele was filled without a stone")
		}
		for monster, gem := range instancerun.ElementalGems {
			r.win(monster)
			if r.items.Total(gem) != 1 || !r.hidden(monster) {
				t.Fatalf("monster %d gave %d of stone %d", monster, r.items.Total(gem), gem)
			}
		}
		filled := 0
		for stele, gem := range instancerun.SteleGems {
			if !r.hidden(2487) {
				t.Fatalf("the portal opened after %d steles", filled)
			}
			r.click(stele)
			r.click(stele)
			filled++
			if r.items.Total(gem) != 0 || !r.runs.Done(1, stele) {
				t.Fatalf("stele %d did not take stone %d", stele, gem)
			}
		}
		last := r.lists.revealed[len(r.lists.revealed)-1]
		if _, ok := last[2487]; !ok || r.hidden(2487) {
			t.Fatalf("the portal is still closed, revealed %v", last)
		}
		for _, step := range []struct{ npc, floor int }{{2487, 583}, {2492, 584}, {2493, 585}, {2496, 586}, {2499, 587}, {2507, 588}} {
			r.click(step.npc)
			r.at(step.floor)
		}
		r.win(2508)
		if !r.hidden(2512) {
			t.Fatal("the exit opened after one boss")
		}
		r.win(2509)
		if r.hidden(2512) {
			t.Fatal("the exit stays closed after both bosses")
		}
		r.enter("tham_hiem_di_tich", 582)
		if !r.hidden(2487) || r.hidden(2481) {
			t.Fatal("a new trip did not start over")
		}
	})
}
