// FIX_46 handler tests: every box is opened through UseItem as Flash (RTMP) and as H5 (WebSocket), with the real
// mount service, and the callbacks are read from the transport of that client.
package item

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	appmount "mcgame-server/internal/application/mount"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"

	"go.uber.org/zap"
)

type fix46FeatureRepo struct {
	domainfeature.Repository
	mu    sync.Mutex
	state *domainfeature.CharacterFeatureState
}

func (r *fix46FeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state == nil {
		return nil, nil
	}
	return []*domainfeature.CharacterFeatureState{r.state}, nil
}

func (r *fix46FeatureRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state = state
	return nil
}

func newFix46Bench(t *testing.T, protocol string, boxID, stack int) (*fix43Bench, *fix44Transport, *appmount.Service) {
	t.Helper()
	rows := giftseed.Rows(t, giftseed.SpecificBox, boxID)
	b := newFix43Bench(t, protocol, 0, stack, models.ItemTemplateTemplate{ID: int64(boxID), Name: "Túi", Type: 550}, rows)
	for _, tpl := range giftseed.Equipment(t, rows) {
		b.load(models.TableEquiptTemplate, tpl)
	}
	for id := int64(1); id <= 20; id++ {
		b.load(models.TableMountDress, models.MountDressTemplate{ID: id, Name: fmt.Sprintf("Thú cưỡi %d", id), EffectiveTime: 720})
	}
	mounts := appmount.NewService(&fix46FeatureRepo{}, nil, b.handler.gameData, zap.NewNop())
	b.handler.itemService.SetMountGranter(mounts)
	out := &fix44Transport{kind: protocol}
	b.ctx.Connection.SetTransport(out)
	b.handler.sendCallbackFn = nil
	return b, out, mounts
}

func TestFix46_BagBoxesOverRPC(t *testing.T) {
	cases := map[int]map[int]int{
		1186: {16: 20}, 1187: {16: 30}, 1188: {16: 40},
		1207: {7: 10, 18: 10, 27: 10, 25: 10, 22: 10}, 1211: {24: 10, 28: 10, 26: 10, 21: 10, 23: 10},
		1327: {1303: 9, 1033: 1, 721: 1, 1036: 1, 719: 5, 731: 1, 718: 1, 1325: 1},
		4793: {3228: 100}, 7292: {2436: 1},
	}
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for boxID, want := range cases {
			b, out, _ := newFix46Bench(t, protocol, boxID, 1)
			if result := b.use(); result["success"] != true || b.boxLeft() != 0 || !reflect.DeepEqual(b.received(), want) {
				t.Fatalf("box %d: %#v gave %v", boxID, result, b.received())
			}
			if sent := len(out.all("onAddCharactorSlot")); sent != len(b.repo.items) {
				t.Fatalf("box %d: client saw %d stacks, bag has %d", boxID, sent, len(b.repo.items))
			}
		}
	})
}

func TestFix46_FullBagKeepsTheBox(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for boxID, slots := range map[int]int{1188: 4, 1210: 5, 1327: 8, 7298: 8} {
			b, out, _ := newFix46Bench(t, protocol, boxID, 1)
			b.occupy(slots - 1)
			before := len(b.repo.items)
			if result := b.use(); result["success"] == true || b.boxLeft() != 1 || len(b.repo.items) != before || !out.mentions("không đủ chỗ trống") {
				t.Fatalf("box %d: %#v, left %d", boxID, result, b.boxLeft())
			}
		}
	})
}

func TestFix46_MountBoxOverRPC(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b, out, mounts := newFix46Bench(t, protocol, 6635, 2)
		for opened := 1; opened <= 2; opened++ {
			if result := b.use(); result["success"] != true || b.boxLeft() != 2-opened {
				t.Fatalf("%#v, left %d", result, b.boxLeft())
			}
			calls := out.all("onUpdateDressList")
			if len(calls) != opened {
				t.Fatalf("onUpdateDressList %#v", calls)
			}
			args := calls[opened-1]
			left := time.Until(time.UnixMilli(int64(args[2].(float64))))
			want := time.Duration(opened) * 30 * 24 * time.Hour
			if args[0] != 1 || args[1] != 6 || left < want-time.Minute || left > want {
				t.Fatalf("args %#v, %v left, want %v", args, left, want)
			}
		}
		if !out.mentions("Ma Tinh Chi Vương") {
			t.Fatal("the message does not name the mount")
		}
		list, err := mounts.GetMountList(context.Background(), 1)
		if err != nil || !reflect.DeepEqual(list["mountList"], []int{6}) {
			t.Fatalf("mount list %v, %v", list, err)
		}
		if _, ok, err := mounts.BeginMountDress(context.Background(), 1, 6); err != nil || !ok {
			t.Fatalf("the mount cannot be ridden: %v %v", ok, err)
		}
	})
}

func TestFix46_PermanentMountKeepsTheBox(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b, out, mounts := newFix46Bench(t, protocol, 6636, 1)
		if err := mounts.GrantDress(context.Background(), 1, 7, 0); err != nil {
			t.Fatal(err)
		}
		if result := b.use(); result["success"] == true || b.boxLeft() != 1 || !out.mentions("sở hữu vĩnh viễn") {
			t.Fatalf("%#v, left %d", result, b.boxLeft())
		}
	})
}

func TestFix46_CrystalBoxesPushKimPhieu(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for i, amount := range []int64{10, 50, 100, 200, 300, 500, 1000} {
			b, out, _ := newFix46Bench(t, protocol, 3712+i, 1)
			b.use()
			calls := out.all("onAddMoney")
			if b.char.GoldBind != amount || b.boxLeft() != 0 || len(calls) != 1 || calls[0][1] != "goldBind" || calls[0][2] != float64(amount) {
				t.Fatalf("box %d: goldBind %d, %#v", 3712+i, b.char.GoldBind, calls)
			}
		}
	})
}

func TestFix46_FlightAndTigerBoxesOverRPC(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, boxID := range []int{6719, 7292} {
			b, out, _ := newFix46Bench(t, protocol, boxID, 1)
			b.use()
			calls := out.all("onAddCharactorSlot")
			if len(calls) != 1 {
				t.Fatalf("box %d: %#v", boxID, calls)
			}
			dto := calls[0][0].(map[string]interface{})
			var expiry int64
			_, _ = fmt.Sscan(fmt.Sprint(dto["t"]), &expiry)
			left := time.Until(time.UnixMilli(expiry))
			if fmt.Sprint(dto["color"]) != "4" || left < 30*24*time.Hour-time.Minute || left > 30*24*time.Hour+time.Minute {
				t.Fatalf("box %d: colour %v, %v left", boxID, dto["color"], left)
			}
		}
		b, _, _ := newFix46Bench(t, protocol, 7298, 1)
		b.pets.pets = []*domainpet.Pet{{ID: 5, TemplateID: 2290, Name: "Bạch Hổ Cuồng Nộ"}}
		if result := b.use(); result["success"] != true || !reflect.DeepEqual(b.pets.templateIDs, []int{2290}) {
			t.Fatalf("%#v pets %v", result, b.pets.templateIDs)
		}
	})
}

func TestFix46_ParallelOpeningGrantsOnce(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, boxID := range []int{1327, 3718, 6635} {
			b, out, _ := newFix46Bench(t, protocol, boxID, 1)
			var wg sync.WaitGroup
			for i := 0; i < 16; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					_, _ = b.handler.UseItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID)})
				}()
			}
			wg.Wait()
			items, money, dresses := len(b.received()), b.char.GoldBind, len(out.all("onUpdateDressList"))
			if b.boxLeft() != 0 || boxID == 1327 && items != 8 || boxID == 3718 && money != 1000 || boxID == 6635 && dresses != 1 {
				t.Fatalf("box %d: %d items, %d Kim Phiếu, %d mounts", boxID, items, money, dresses)
			}
		}
	})
}
