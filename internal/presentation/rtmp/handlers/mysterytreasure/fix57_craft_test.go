// FIX_57 regression test on Flash and H5: a craft spends the material, fills the Mật Bảo bag, raises the proficiency, and
// tells the client the crafts left with updateMysTreMakeTimes and a bare number.
package mysterytreasure

import (
	"context"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix57Wire struct {
	kind string
	sent map[string][]interface{}
}

func (w *fix57Wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.sent[method] = args
	return nil
}
func (w *fix57Wire) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return w.WriteCommand(ctx, m, a)
}
func (w *fix57Wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix57Wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix57Wire) Kind() string                                          { return w.kind }
func (w *fix57Wire) Close() error                                          { return nil }

func TestFix57_CraftRaisesProficiency(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		h, svc, _ := newTestHandler(t)
		bag := &fakeItemBag{items: map[int64]*domainitem.Item{
			100: {ID: 100, CharacterID: 1, TemplateID: 7, ColorCode: 2, StackCount: 9},
		}, consumed: map[int64]int{}}
		svc.SetItemBag(bag)
		wire := &fix57Wire{kind: kind, sent: map[string][]interface{}{}}
		ctx := ctxFor("1")
		ctx.Connection = rtmp.NewConnection(1, nil, nil, zap.NewNop())
		ctx.Connection.SetProtocol(kind)
		ctx.Connection.SetTransport(wire)
		craft := []interface{}{float64(1), map[string]interface{}{"1": map[string]interface{}{"idx": float64(100)}}, map[string]interface{}{"1": float64(1)}}

		if _, err := h.MakeMysTre(ctx, craft); err != nil || bag.consumed[100] != 0 {
			t.Fatalf("%s: crafted an unknown recipe: %v %v", kind, bag.consumed, err)
		}
		if _, err := svc.LearnRecipe(ctx.Context, 1, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := h.MakeMysTre(ctx, craft); err != nil {
			t.Fatal(err)
		}
		st, _ := svc.Load(ctx.Context, 1)
		if bag.consumed[100] != 1 || st.SkiPt != 10 || len(st.Bag) != 1 {
			t.Fatalf("%s: consumed %v, proficiency %d, bag %v", kind, bag.consumed, st.SkiPt, st.Bag)
		}
		if data := wire.sent["updateMysTreMakeData"]; len(data) != 1 || data[0].(map[string]interface{})["skiPt"] != float64(10) {
			t.Fatalf("%s: updateMysTreMakeData %v", kind, data)
		}
		if left := wire.sent["updateMysTreMakeTimes"]; len(left) != 1 || left[0] != float64(st.MakeLimit.N) {
			t.Fatalf("%s: updateMysTreMakeTimes %v", kind, left)
		}
		if wire.sent["updateMysTreBag"] == nil {
			t.Fatalf("%s: the bag was not pushed", kind)
		}
	}
}
