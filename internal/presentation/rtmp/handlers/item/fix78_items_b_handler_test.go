// FIX_78 Part B6 handler test (#11b): 5919 used singly or in batch keeps stack intact,
// sends exact refusal notice, and emits zero EmitItemUsed events.
package item

import (
	"context"
	"testing"

	"go.uber.org/zap"
	appevents "mcgame-server/internal/application/events"
	"mcgame-server/internal/gamedata/models"
)

type countItemUsedListener struct {
	count int
}

func (l *countItemUsedListener) OnItemUsed(_ context.Context, _, _ int64, qty int) error {
	l.count += qty
	return nil
}

func TestFIX78B6_5919HandlerSingleAndBatchNoEmit(t *testing.T) {
	wantMsg := "Danh hiệu Kỳ Tài Dị Năng chưa mở, vật phẩm được giữ nguyên trong túi."
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		tpl := models.ItemTemplateTemplate{ID: 5919, Name: "Huy Chương Kỳ Tài Dị Năng", Type: 550, UseType: 1, StackMax: 10}
		b, out, _ := newFix57Bench(t, protocol, tpl, 5, nil)
		bus := appevents.NewBus(zap.NewNop())
		listener := &countItemUsedListener{}
		bus.Register(listener)
		b.handler.SetEventBus(bus)

		_ = b.use()
		if b.boxLeft() != 5 {
			t.Fatalf("%s single 5919 stack=%d, want 5", protocol, b.boxLeft())
		}
		if listener.count != 0 {
			t.Fatalf("%s single 5919 EmitItemUsed=%d, want 0", protocol, listener.count)
		}
		if !hasMidMsg(out, wantMsg) {
			t.Fatalf("%s single 5919 missing notice %q in %#v", protocol, wantMsg, out.all("onSystemMidMsgOrNote"))
		}

		bBatch, outBatch, _ := newFix57Bench(t, protocol, tpl, 5, nil)
		busBatch := appevents.NewBus(zap.NewNop())
		listenerBatch := &countItemUsedListener{}
		busBatch.Register(listenerBatch)
		bBatch.handler.SetEventBus(busBatch)

		raw, err := bBatch.handler.UseMultiItem(bBatch.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(5)})
		if err != nil {
			t.Fatalf("%s batch 5919 err: %v", protocol, err)
		}
		if bBatch.boxLeft() != 5 {
			t.Fatalf("%s batch 5919 stack=%d, want 5", protocol, bBatch.boxLeft())
		}
		if listenerBatch.count != 0 {
			t.Fatalf("%s batch 5919 EmitItemUsed=%d, want 0", protocol, listenerBatch.count)
		}
		if m, _ := raw.(map[string]interface{}); m["count"] != 0 {
			t.Fatalf("%s batch 5919 resp=%#v, want count=0", protocol, raw)
		}
		if !hasMidMsg(outBatch, wantMsg) {
			t.Fatalf("%s batch 5919 missing notice %q in %#v", protocol, wantMsg, outBatch.all("onSystemMidMsgOrNote"))
		}
	})
}

func hasMidMsg(out *fix44Transport, want string) bool {
	for _, args := range out.all("onSystemMidMsgOrNote") {
		if len(args) > 0 && args[0] == want {
			return true
		}
	}
	return false
}
