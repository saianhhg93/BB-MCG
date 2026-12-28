// FIX_61 R1 test for ClickWarMap (starinstance): sends onUPP {currentSp: 150} before onBattleStart when saved SP is 10.
package starinstance

import (
	"context"
	"sync"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	appstarinstance "mcgame-server/internal/application/starinstance"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type starSPCall struct {
	method string
	args   []interface{}
}

type starSPTransport struct {
	mu    sync.Mutex
	calls []starSPCall
}

func (t *starSPTransport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, starSPCall{method: m, args: a})
	return nil
}
func (t *starSPTransport) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return t.WriteCommand(ctx, m, a)
}
func (t *starSPTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *starSPTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *starSPTransport) Kind() string                                          { return "mock" }
func (t *starSPTransport) Close() error                                          { return nil }

func TestFIX61_R1_ClickWarMapSendsFullSPBeforeBattleStart(t *testing.T) {
	char := &domainchar.Character{ID: 7, Name: "Hero", Level: 80, CurrentHP: 500, MaxHP: 1000, MaxMP: 500, CurrentMP: 500, MaxSP: 150, CurrentSP: 10}
	charRepo := &fix54CharRepo{char: char}
	featRepo := &fix54FeatureRepo{}
	svc := appstarinstance.NewService(charRepo, featRepo, nil, zap.NewNop())
	combatSvc := appcombat.NewService(postgres.NewInMemoryBattleRepository(), nil, nil, charRepo, nil, &fix54PetRepo{}, zap.NewNop())

	tr := &starSPTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("7")

	h := NewHandler(svc, nil, charRepo, zap.NewNop())
	h.SetBattles(battlesFor(combatSvc, charRepo, conn), nil)

	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "7", Connection: conn}
	if _, err := h.ClickWarMap(ctx, []any{float64(1), float64(1)}); err != nil {
		t.Fatalf("ClickWarMap err: %v", err)
	}
	uppIdx, startIdx := -1, -1
	for i, c := range tr.calls {
		if c.method == "onUPP" {
			if p, ok := c.args[0].(map[string]interface{}); ok && p["currentSp"] == 10 && uppIdx == -1 {
				uppIdx = i
			}
		}
		if c.method == "onBattleStart" && startIdx == -1 {
			startIdx = i
		}
	}
	if uppIdx == -1 || startIdx == -1 || uppIdx >= startIdx {
		t.Fatalf("expected onUPP {currentSp: 10} before onBattleStart, got %v", tr.calls)
	}
}
