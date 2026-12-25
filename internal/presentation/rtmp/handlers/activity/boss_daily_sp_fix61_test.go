// FIX_61 R1 test for BossDailyBattle: sends onUPP {currentSp: 150} before onBattleStart when saved SP is 10.
package activity

import (
	"context"
	"sync"
	"testing"

	appactivity "mcgame-server/internal/application/activity"
	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type actSPCall struct {
	method string
	args   []interface{}
}

type actSPTransport struct {
	mu    sync.Mutex
	calls []actSPCall
}

func (t *actSPTransport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, actSPCall{method: m, args: a})
	return nil
}
func (t *actSPTransport) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return t.WriteCommand(ctx, m, a)
}
func (t *actSPTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *actSPTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *actSPTransport) Kind() string                                          { return "mock" }
func (t *actSPTransport) Close() error                                          { return nil }

type actSPPetRepo struct{ domainpet.Repository }

func (actSPPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}

func TestFIX61_R1_BossDailyBattleSendsFullSPBeforeBattleStart(t *testing.T) {
	char := &domainchar.Character{ID: 7, Name: "Hero", Level: 80, MaxHP: 1000, CurrentHP: 1000, MaxMP: 500, CurrentMP: 500, MaxSP: 150, CurrentSP: 10}
	charRepo := memrepo.NewCharacters(char)
	combatSvc := appcombat.NewService(postgres.NewInMemoryBattleRepository(), nil, nil, charRepo, nil, actSPPetRepo{}, zap.NewNop())

	tr := &actSPTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("7")

	h := NewHandler(nil, zap.NewNop())
	h.SetBossDailyService(appactivity.NewBossDailyService(charRepo, zap.NewNop()))
	h.SetCombatService(combatSvc)

	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "7", Connection: conn}
	if _, err := h.BossDailyBattle(ctx, []interface{}{float64(2204)}); err != nil {
		t.Fatalf("BossDailyBattle err: %v", err)
	}
	uppIdx, startIdx := -1, -1
	for i, c := range tr.calls {
		if c.method == "onUPP" {
			if p, ok := c.args[0].(map[string]interface{}); ok && p["currentSp"] == 150 && uppIdx == -1 {
				uppIdx = i
			}
		}
		if c.method == "onBattleStart" && startIdx == -1 {
			startIdx = i
		}
	}
	if uppIdx == -1 || startIdx == -1 || uppIdx >= startIdx {
		t.Fatalf("expected onUPP {currentSp: 150} before onBattleStart, got %v", tr.calls)
	}
}
