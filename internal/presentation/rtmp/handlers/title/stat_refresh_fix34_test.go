// Regression tests verifying SetTitle and SetActTitle push live onUPP and onInitViewProp on equip and unequip.
package title

import (
	"context"
	"sync"
	"testing"

	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type titleCapturedCmd struct {
	method string
	args   []interface{}
}

type titleCaptureTransport struct {
	mu   sync.Mutex
	cmds []titleCapturedCmd
}

func (t *titleCaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, titleCapturedCmd{method: method, args: args})
	return nil
}

func (t *titleCaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *titleCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *titleCaptureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *titleCaptureTransport) Kind() string                                         { return "ws" }
func (t *titleCaptureTransport) Close() error                                         { return nil }

func (t *titleCaptureTransport) hasStatPush() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	hasUPP := false
	hasView := false
	for _, c := range t.cmds {
		if c.method == "onUPP" {
			hasUPP = true
		}
		if c.method == "onInitViewProp" {
			hasView = true
		}
	}
	return hasUPP && hasView
}

type titleStatRefreshStub struct{}

func (titleStatRefreshStub) ApplyCharacterElementState(context.Context, *domainchar.Character) {}
func (titleStatRefreshStub) ApplyCharacterMakerSetState(context.Context, *domainchar.Character) {}
func (titleStatRefreshStub) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFlat(domainchar.PropAttack, 25)
	return b
}

func TestTitleEquipAndUnequipPushLiveStatRefresh(t *testing.T) {
	titleRepo := &ctTitleRepo{granted: []int{10, 20}}
	titleSvc := apptitle.NewService(titleRepo, zap.NewNop())
	char := domainchar.NewCharacter(uuid.New(), "TitleHero", 1, 0)
	char.ID = 77

	h := NewHandler(titleSvc, rtmp.NewSceneManager(), zap.NewNop())
	h.SetCharacterRepository(&ctCharRepo{c: char})
	h.SetItemService(titleStatRefreshStub{})

	tr := &titleCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("77")
	conn.SetSceneInfo(9, 77)
	ctx := &rtmp.RPCContext{ConnID: 1, CharacterID: "77", Context: context.Background(), Connection: conn}

	for _, tc := range []struct {
		name string
		fn   func(*rtmp.RPCContext, []interface{}) (interface{}, error)
		arg  float64
	}{
		{"SetTitle equip", h.SetTitle, 10},
		{"SetTitle unequip", h.SetTitle, -1},
		{"SetActTitle equip", h.SetActTitle, 20},
		{"SetActTitle unequip", h.SetActTitle, -1},
	} {
		tr.cmds = nil
		res, err := tc.fn(ctx, []interface{}{tc.arg})
		if err != nil {
			t.Fatalf("%s err=%v", tc.name, err)
		}
		m, ok := res.(map[string]interface{})
		if !ok || m["f"] != true {
			t.Fatalf("%s unexpected resp: %#v", tc.name, res)
		}
		if !tr.hasStatPush() {
			t.Fatalf("%s expected onUPP + onInitViewProp, got %+v", tc.name, tr.cmds)
		}
	}
}
