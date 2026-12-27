// Part E tests: immediate onUPP for couragePoint/pvePoint/stoneSealPoint and bag slot count for 3012x3 (stack_max=1).
package item

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX79E_RewardCallbacksImmediateCurrencyUPP(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "PointHero", 1, 0)
	c.ID = 123
	c.CouragePoint = 30
	c.PvePoint = 500
	c.StoneSealPoint = 10

	h := &Handler{logger: zap.NewNop()}
	tr := &fix44Transport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "123", Connection: conn}

	res := map[string]interface{}{
		"granted_currencies": []appitem.GrantedCurrencyResult{
			{ClientKey: "couragePoint", Delta: 30, Total: 30, Label: "Điểm Dũng Khí"},
			{ClientKey: "pvePoint", Delta: 500, Total: 500, Label: "Điểm PVE Pet"},
			{ClientKey: "stoneSealPoint", Delta: 10, Total: 10, Label: "Điểm Ấn Thạch"},
		},
	}
	h.sendStructuredRewardCallbacks(ctx, res, c)

	addCalls := tr.all("onAddMoney")
	uppCalls := tr.all("onUPP")
	if len(addCalls) != 3 {
		t.Fatalf("expected 3 onAddMoney callbacks, got %d", len(addCalls))
	}
	if len(uppCalls) != 3 {
		t.Fatalf("expected 3 immediate onUPP callbacks, got %d", len(uppCalls))
	}
	want := map[string]int{"couragePoint": 30, "pvePoint": 500, "stoneSealPoint": 10}
	for _, args := range uppCalls {
		m, ok := args[0].(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected onUPP payload: %#v", args)
		}
		for k, v := range m {
			if want[k] != v {
				t.Fatalf("onUPP %s=%v, want %d", k, v, want[k])
			}
			delete(want, k)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing onUPP keys: %#v", want)
	}
}
