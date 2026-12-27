// FIX_79_R1 tests for R1 (SendLedgerBagUpdates callbacks) and R4 (SendStageFlushResult on partial error).
package utils

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type ledgerTestTransport struct {
	calls []ledgerTestCall
}

type ledgerTestCall struct {
	method string
	args   []interface{}
}

func (t *ledgerTestTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.calls = append(t.calls, ledgerTestCall{method: method, args: args})
	return nil
}
func (t *ledgerTestTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *ledgerTestTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *ledgerTestTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *ledgerTestTransport) Close() error                                          { return nil }
func (t *ledgerTestTransport) Kind() string                                          { return "rtmp" }

func (t *ledgerTestTransport) all(method string) [][]interface{} {
	var out [][]interface{}
	for _, c := range t.calls {
		if c.method == method {
			out = append(out, c.args)
		}
	}
	return out
}

func makeLedgerTestItemSvc() *appitem.Service {
	gm := gamedata.NewManager(nil, zap.NewNop())
	raw, _ := json.Marshal(models.ItemTemplateTemplate{ID: 4926, Name: "Tui HLVT 1", StackMax: 99999})
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{raw})
	svc := appitem.NewService(nil, zap.NewNop())
	svc.SetGameDataManager(gm)
	return svc
}

func TestFIX79R1_R1_SendLedgerBagUpdatesUsesValidCallbacks(t *testing.T) {
	tr := &ledgerTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	itemSvc := makeLedgerTestItemSvc()

	added := &domainitem.Item{ID: 101, CharacterID: 1, TemplateID: 4926, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	stacked := &domainitem.Item{ID: 102, CharacterID: 1, TemplateID: 3627, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 5}
	deleted := &domainitem.Item{ID: 103, CharacterID: 1, TemplateID: 3677, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 0}

	changes := appitem.LedgerChanges{
		Added: []*domainitem.Item{added},
		Stacks: []appitem.InventoryChange{
			{Item: stacked, Deleted: false},
			{Item: deleted, Deleted: true},
		},
		TempBag: true,
	}

	SendLedgerBagUpdates(context.Background(), conn, itemSvc, 1, changes)

	if got := len(tr.all("onAddCharactorSlot")); got != 1 {
		t.Fatalf("expected 1 onAddCharactorSlot, got %d (calls=%+v)", got, tr.calls)
	}
	upCalls := tr.all("onUpChaSlotStackNum")
	if len(upCalls) != 1 {
		t.Fatalf("expected 1 onUpChaSlotStackNum, got %d (calls=%+v)", len(upCalls), tr.calls)
	}
	wantSID := float64(stacked.CalculateSID())
	if len(upCalls[0]) != 3 || upCalls[0][0] != float64(102) || upCalls[0][1] != float64(5) || upCalls[0][2] != wantSID {
		t.Fatalf("onUpChaSlotStackNum args=%+v, want [102 5 %v]", upCalls[0], wantSID)
	}
	if got := len(tr.all("onDelCharactorSlot")); got != 1 {
		t.Fatalf("expected 1 onDelCharactorSlot, got %d", got)
	}
	if got := len(tr.all("onUpdateCharactorSlot")); got != 0 {
		t.Fatalf("must not emit onUpdateCharactorSlot, got %d", got)
	}
	if got := len(tr.all("onUpdateTempBag")); got != 0 {
		t.Fatalf("must not emit onUpdateTempBag, got %d", got)
	}
	if got := len(tr.all("onAddItem")); got != 0 {
		t.Fatalf("must not emit raw-DTO onAddItem, got %d", got)
	}
}

func TestFIX79R1_R4_SendStageFlushResultPushesEvenOnError(t *testing.T) {
	tr := &ledgerTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	itemSvc := makeLedgerTestItemSvc()

	added := &domainitem.Item{ID: 201, CharacterID: 1, TemplateID: 4926, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	res := &stagerun.FlushResult{
		GrantedCount: 1,
		Remaining:    1,
		Changes:      appitem.LedgerChanges{Added: []*domainitem.Item{added}},
	}
	SendStageFlushResult(context.Background(), conn, itemSvc, 1, res, errors.New("second bundle failed"), zap.NewNop(), "corridor")
	if got := len(tr.all("onAddCharactorSlot")); got != 1 {
		t.Fatalf("expected 1 onAddCharactorSlot even when flushErr!=nil, got %d", got)
	}
}
