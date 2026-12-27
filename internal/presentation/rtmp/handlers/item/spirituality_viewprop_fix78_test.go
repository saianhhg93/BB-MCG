// FIX_78 Part A tests (#1, #2, #3): verifies single onInitViewProp with persisted spirituality
// after single Kết Tinh use, batch openPackageBatch (sent strictly after charService.Update),
// and failed item use leaving spirituality and stack intact.
package item

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type spyCharRepo struct {
	domainchar.Repository
	mu        sync.Mutex
	char      *domainchar.Character
	onUpdate  func()
	updateCnt int
	failNext  bool
}

func (r *spyCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *r.char
	return &cp, nil
}

func (r *spyCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	if r.failNext {
		r.failNext = false
		r.mu.Unlock()
		return context.DeadlineExceeded
	}
	cp := *c
	r.char = &cp
	r.updateCnt++
	fn := r.onUpdate
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
	return nil
}

func TestFIX78A_SingleAndBatchSpiritualityInitViewProp(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		tpl := models.ItemTemplateTemplate{ID: 2795, Name: "Kết Tinh Thần Tu", Type: 550, UseType: 1, StackMax: 99}
		rows := []models.ItemAwardTemplate{{ID: 1, ItemID: 2795, AwardID: 241, Type: 35, Count: 20000, Rate: 10000, Payload: map[string]interface{}{"guaranteed": true}}}

		b, out, _ := newFix57Bench(t, protocol, tpl, 1, rows)
		if res := b.use(); res["success"] != true {
			t.Fatalf("%s single use failed: %#v", protocol, res)
		}
		calls := out.all("onInitViewProp")
		if len(calls) != 1 {
			t.Fatalf("%s single use: expected 1 onInitViewProp, got %d", protocol, len(calls))
		}
		props, _ := calls[0][0].(map[string]interface{})
		if props["spirituality"] != "20000" {
			t.Fatalf("%s single use: onInitViewProp spirituality=%#v, want 20000", protocol, props["spirituality"])
		}

		bBatch, outBatch, _ := newFix57Bench(t, protocol, tpl, 5, rows)
		var mu sync.Mutex
		updateAt := -1
		initViewAt := -1
		events := 0
		spy := &spyCharRepo{
			char: bBatch.char,
			onUpdate: func() {
				mu.Lock()
				updateAt = events
				events++
				mu.Unlock()
			},
		}
		bBatch.handler.charService = appchar.NewService(spy, bBatch.handler.logger)
		bBatch.handler.itemService.SetCharacterRepository(spy)
		bBatch.handler.sendCallbackFn = nil
		outSeq := &seqTransport{fix44Transport: outBatch, onMethod: func(method string) {
			if method == "onInitViewProp" {
				mu.Lock()
				initViewAt = events
				events++
				mu.Unlock()
			}
		}}
		bBatch.ctx.Connection.SetTransport(outSeq)

		if _, err := bBatch.handler.UseMultiItem(bBatch.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(5)}); err != nil {
			t.Fatalf("%s batch use error: %v", protocol, err)
		}
		batchCalls := outBatch.all("onInitViewProp")
		if len(batchCalls) != 1 {
			t.Fatalf("%s batch use: expected 1 onInitViewProp, got %d", protocol, len(batchCalls))
		}
		if updateAt < 0 || initViewAt <= updateAt {
			t.Fatalf("%s batch use: expected onInitViewProp after Update (updateAt=%d initViewAt=%d)", protocol, updateAt, initViewAt)
		}
		batchProps, _ := batchCalls[0][0].(map[string]interface{})
		if batchProps["spirituality"] != "100000" {
			t.Fatalf("%s batch use: spirituality=%#v, want 100000", protocol, batchProps["spirituality"])
		}

		bFail, outFail, _ := newFix57Bench(t, protocol, tpl, 1, rows)
		bFail.char.Spirituality = "500"
		_, err := bFail.handler.UseMultiItem(bFail.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(5)})
		if err != nil {
			t.Fatal(err)
		}
		if len(outFail.all("onInitViewProp")) != 0 || bFail.char.Spirituality != "500" || bFail.boxLeft() != 1 {
			t.Fatalf("%s failed batch must not emit onInitViewProp or change state: sp=%q left=%d", protocol, bFail.char.Spirituality, bFail.boxLeft())
		}
	})
}

type seqTransport struct {
	*fix44Transport
	onMethod func(string)
}

func (t *seqTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	if t.onMethod != nil {
		t.onMethod(method)
	}
	return t.fix44Transport.WriteCommand(ctx, method, args)
}

func (t *seqTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
