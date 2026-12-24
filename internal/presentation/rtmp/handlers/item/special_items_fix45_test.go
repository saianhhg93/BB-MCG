// FIX_45 handler tests: every special item is used once as Flash and once as H5, and no answer may be an
// internal error. The summon stone is only spent when its battle has started.
package item

import (
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/giftseed"
	pkgerrors "mcgame-server/pkg/errors"
)

func newFix45Bench(t *testing.T, protocol string, id, kind, stack int) *fix43Bench {
	t.Helper()
	b := newFix43Bench(t, protocol, 0, stack, models.ItemTemplateTemplate{ID: int64(id), Name: "Vật phẩm", Type: float64(kind)},
		giftseed.Rows(t, giftseed.SkillKeys, id))
	b.ctx.Connection.SetTransport(&fix44Transport{kind: protocol})
	return b
}

func transportOf(b *fix43Bench) *fix44Transport {
	out := &fix44Transport{kind: b.ctx.Connection.GetSession().Protocol}
	b.ctx.Connection.SetTransport(out)
	b.handler.sendCallbackFn = nil
	return out
}

func TestFix45_KeysAndShardPushTheirRewards(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for id, kind := range map[int]int{1578: 509, 1564: 509, 4724: 550} {
			b := newFix45Bench(t, protocol, id, kind, 1)
			out := transportOf(b)
			if resp := b.use(); resp["success"] != true {
				t.Fatalf("item %d: %v", id, resp)
			}
			if b.boxLeft() != 0 || len(out.all("onDelCharactorSlot")) != 1 {
				t.Fatalf("item %d: %d left, slot pushes %v", id, b.boxLeft(), out.all("onDelCharactorSlot"))
			}
			if id == 4724 {
				if b.char.PvePoint != 100 {
					t.Fatalf("points = %d", b.char.PvePoint)
				}
			} else if len(b.received()) != 1 || len(out.all("onAddCharactorSlot")) != 1 {
				t.Fatalf("key %d: %v", id, b.received())
			}
		}
	})
}

func TestFix45_ShardStackIsOpenedAtOnce(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix45Bench(t, protocol, 4724, 550, 5)
		transportOf(b)
		if _, err := b.handler.UseMultiItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(4)}); err != nil {
			t.Fatal(err)
		}
		if b.char.PvePoint != 400 || b.boxLeft() != 1 {
			t.Fatalf("points %d, left %d", b.char.PvePoint, b.boxLeft())
		}
	})
}

func TestFix45_FullBagKeepsKeyAndTellsPlayer(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix45Bench(t, protocol, 1578, 509, 2)
		out := transportOf(b)
		b.occupy(0)
		b.use()
		if b.boxLeft() != 2 || !out.mentions("không đủ chỗ") {
			t.Fatalf("left %d, message sent %v", b.boxLeft(), out.mentions("không đủ chỗ"))
		}
	})
}

func TestFix45_HintItemsAnswerWithAMessage(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for id, want := range map[int]string{appitem.PetSpecialViewCardID: "Dị Tướng", appitem.SpaceWingCertificate: "chưa mở sử dụng"} {
			b := newFix45Bench(t, protocol, id, 525, 3)
			out := transportOf(b)
			if resp := b.use(); resp["success"] != true || b.boxLeft() != 3 || !out.mentions(want) {
				t.Fatalf("item %d: resp %v, left %d", id, resp, b.boxLeft())
			}
		}
	})
}

func TestFix45_SummonStoneIsSpentOnlyWhenBattleStarts(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, tc := range []struct {
			err   error
			stack int
			left  int
			multi bool
			text  string
		}{
			{nil, 2, 1, false, ""}, {nil, 1, 0, false, ""}, {nil, 5, 4, true, ""},
			{pkgerrors.ErrInBattle, 2, 2, false, "trận chiến"}, {errors.New("down"), 2, 2, true, "Không thể triệu hồi"},
		} {
			b := newFix45Bench(t, protocol, appitem.SummonStoneID, 550, tc.stack)
			out := transportOf(b)
			started := 0
			b.handler.SetSummonBattleStarter(func(_ *rtmp.RPCContext, characterID int64, creatureID int) error {
				if characterID != 1 || creatureID != 591 || b.boxLeft() != tc.stack {
					t.Fatalf("started with char %d creature %d stack %d", characterID, creatureID, b.boxLeft())
				}
				started++
				return tc.err
			})
			if tc.multi {
				if _, err := b.handler.UseMultiItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(tc.stack)}); err != nil {
					t.Fatal(err)
				}
			} else {
				b.use()
			}
			if started != 1 || b.boxLeft() != tc.left || (tc.text != "" && !out.mentions(tc.text)) {
				t.Fatalf("%+v: started %d, left %d", tc, started, b.boxLeft())
			}
		}
	})
}

func TestFix45_UnusableItemIsNotAnInternalError(t *testing.T) {
	resp := rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem)
	if resp.Error == nil || resp.Error.Code != 400 {
		t.Fatalf("response = %+v", resp)
	}
}
