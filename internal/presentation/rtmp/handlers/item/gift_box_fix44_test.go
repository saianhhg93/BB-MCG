// FIX_44 handler tests: every box is opened through UseItem once as Flash (RTMP) and once as H5 (WebSocket),
// and the callbacks are read from the transport the real client would receive them on.
package item

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"

	"go.uber.org/zap"
)

type fix44Transport struct {
	mu    sync.Mutex
	kind  string
	calls []fix43Call
}

func (t *fix44Transport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, fix43Call{method: method, args: args})
	return nil
}

func (t *fix44Transport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *fix44Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix44Transport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix44Transport) Kind() string                                          { return t.kind }
func (t *fix44Transport) Close() error                                          { return nil }

func (t *fix44Transport) all(method string) [][]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out [][]interface{}
	for _, c := range t.calls {
		if c.method == method {
			out = append(out, c.args)
		}
	}
	return out
}

func (t *fix44Transport) mentions(text string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.calls {
		if strings.Contains(fmt.Sprint(c.args...), text) {
			return true
		}
	}
	return false
}

func newFix44Bench(t *testing.T, protocol string, boxID, classID, stack int) (*fix43Bench, *fix44Transport) {
	t.Helper()
	rows := giftseed.Rows(t, giftseed.NewbieBoxes, boxID)
	b := newFix43Bench(t, protocol, 0, stack, models.ItemTemplateTemplate{ID: int64(boxID), Name: "Túi", Type: 550}, rows)
	b.char.ClassID = classID
	for _, tpl := range giftseed.Equipment(t, rows) {
		b.load(models.TableEquiptTemplate, tpl)
	}
	out := &fix44Transport{kind: protocol}
	b.ctx.Connection.SetTransport(out)
	b.handler.sendCallbackFn = nil
	return b, out
}

func (b *fix43Bench) occupy(free int) {
	for slot := 1; slot < domainitem.DefaultBagSlots-free; slot++ {
		id := int64(20000 + slot)
		b.repo.items[id] = &domainitem.Item{ID: id, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 99}
	}
}

func TestFix44_MoneyBoxesUpdateBothClients(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, boxID := range []int{845, 1106, 1107} {
			b, out := newFix44Bench(t, protocol, boxID, 2, 1)
			if result := b.use(); result["success"] != true || b.char.GoldBind != 1000 || b.boxLeft() != 0 {
				t.Fatalf("box %d: %#v goldBind %d left %d", boxID, result, b.char.GoldBind, b.boxLeft())
			}
			calls := out.all("onAddMoney")
			if len(calls) != 1 || calls[0][1] != "goldBind" || calls[0][2] != float64(1000) || fmt.Sprint(calls[0][3]) != "1000" {
				t.Fatalf("box %d: onAddMoney %#v", boxID, calls)
			}
			if !out.mentions("Nhận được 1000 Kim Phiếu.") {
				t.Fatalf("box %d: no message", boxID)
			}
		}
	})
}

func TestFix44_LevellingBoxOverRPC(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b, out := newFix44Bench(t, protocol, 997, 2, 1)
		b.occupy(2)
		if result := b.use(); result["success"] == true || b.boxLeft() != 1 || !out.mentions("không đủ chỗ trống") {
			t.Fatalf("two free slots: %#v, left %d", result, b.boxLeft())
		}
		b, _ = newFix44Bench(t, protocol, 997, 2, 1)
		b.use()
		if got := b.received(); len(got) != 3 || got[1140] != 1 || got[329] != 1 || got[2056] != 1 {
			t.Fatalf("received %v", got)
		}
	})
}

func TestFix44_EquipmentBoxesOverRPC(t *testing.T) {
	cases := []struct{ box, pieces, color int }{{996, 1, 0}, {1068, 12, 4}, {1069, 12, 4}, {1108, 12, 3}, {1109, 12, 3}, {1110, 12, 3}}
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, c := range cases {
			for _, classID := range []int{1, 2} {
				b, out := newFix44Bench(t, protocol, c.box, classID, 1)
				if result := b.use(); result["success"] != true || b.boxLeft() != 0 {
					t.Fatalf("box %d: %#v", c.box, result)
				}
				sent := 0
				for _, args := range out.all("onAddCharactorSlot") {
					dto, _ := args[0].(map[string]interface{})
					color, prefix := fmt.Sprint(dto["color"]), fmt.Sprint(dto["preNameType"])
					if c.color > 0 && color != fmt.Sprint(c.color) || c.color == 0 && color != "3" && color != "4" {
						t.Fatalf("box %d sent colour %s", c.box, color)
					}
					if c.color != 4 && prefix != "5" {
						t.Fatalf("box %d sent prefix %s, want Trác Việt", c.box, prefix)
					}
					sent++
				}
				if sent != c.pieces || len(b.received()) != c.pieces {
					t.Fatalf("box %d class %d: client saw %d pieces, bag has %d", c.box, classID, sent, len(b.received()))
				}
			}
		}
	})
}

func TestFix44_ClasslessPlayerIsToldWhy(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b, out := newFix44Bench(t, protocol, 1108, 0, 1)
		if result := b.use(); result["success"] == true || b.boxLeft() != 1 || !out.mentions("chọn nghề") {
			t.Fatalf("%#v, left %d", result, b.boxLeft())
		}
	})
}

func TestFix44_ParallelOpeningGrantsOnce(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for boxID, want := range map[int]int{845: 0, 1108: 12} {
			b, out := newFix44Bench(t, protocol, boxID, 2, 1)
			var wg sync.WaitGroup
			for i := 0; i < 16; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					_, _ = b.handler.UseItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID)})
				}()
			}
			wg.Wait()
			if len(b.received()) != want || b.boxLeft() != 0 {
				t.Fatalf("box %d: %d items, left %d", boxID, len(b.received()), b.boxLeft())
			}
			if boxID == 845 && (b.char.GoldBind != 1000 || len(out.all("onAddMoney")) != 1) {
				t.Fatalf("goldBind %d, %d callbacks", b.char.GoldBind, len(out.all("onAddMoney")))
			}
		}
	})
}

type fix44BuffRepo struct {
	domainbuff.Repository
	mu   sync.Mutex
	rows []*domainbuff.Buff
}

func (r *fix44BuffRepo) ListByCharacter(context.Context, int64) ([]*domainbuff.Buff, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]*domainbuff.Buff(nil), r.rows...), nil
}

func (r *fix44BuffRepo) Upsert(_ context.Context, b *domainbuff.Buff) (*domainbuff.Buff, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b.ID = int64(len(r.rows) + 1)
	r.rows = append(r.rows, b)
	return b, nil
}

func (r *fix44BuffRepo) DeleteExpired(context.Context, int64, time.Time) (int64, error) {
	return 0, nil
}

func TestFix44_ReadingBookShowsTheBuff(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for bookID, buffID := range map[int]int{1140: 762, 329: 314, 2056: 1365} {
			b := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: int64(bookID), Name: "Sách", Type: 500}, nil)
			b.load(models.TableBuff, models.BuffTemplate{ID: int64(buffID), Name: "Buff"})
			out := &fix44Transport{kind: protocol}
			b.ctx.Connection.SetTransport(out)
			buffs := appbuff.NewService(&fix44BuffRepo{}, b.handler.gameData, zap.NewNop())
			b.handler.SetBuffService(buffs)
			b.handler.itemService.SetBuffService(buffs)
			if result := b.use(); result["success"] != true || b.boxLeft() != 0 {
				t.Fatalf("book %d: %#v", bookID, result)
			}
			calls := out.all("upLongBuff")
			if len(calls) != 1 {
				t.Fatalf("book %d: upLongBuff %#v", bookID, calls)
			}
			if payload := calls[0][0].(map[string]interface{}); payload["bid"] != buffID {
				t.Fatalf("book %d: payload %#v", bookID, payload)
			}
		}
	})
}
