// Regression tests verifying Explorer Medal level-ups push live onUPP and onInitViewProp callbacks.
package activity

import (
	"context"
	"sync"
	"testing"

	appexplorermedal "mcgame-server/internal/application/explorermedal"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type emCapturedCmd struct {
	method string
	args   []interface{}
}

type emCaptureTransport struct {
	mu   sync.Mutex
	cmds []emCapturedCmd
}

func (t *emCaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, emCapturedCmd{method: method, args: args})
	return nil
}

func (t *emCaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *emCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *emCaptureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *emCaptureTransport) Kind() string                                         { return "ws" }
func (t *emCaptureTransport) Close() error                                         { return nil }

type emStatRefreshStub struct {
	maxHPBonus int
}

func (s *emStatRefreshStub) ApplyCharacterElementState(context.Context, *domainchar.Character) {}
func (s *emStatRefreshStub) ApplyCharacterMakerSetState(context.Context, *domainchar.Character) {}
func (s *emStatRefreshStub) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFlat(domainchar.PropMaxHP, s.maxHPBonus)
	return b
}

func TestExplorerMedalLevelUpPushesLiveStatRefresh(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "emhero", 50, 0)
	char.ID = 92
	char.Gold = 1000

	featureRepo := &premiumHandlerStatFeatureRepo{}
	_ = featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: 92,
		FeatureKey:  domainfeature.FeatureExplorerMedal,
		State:       map[string]interface{}{"info": "0|100|60"},
	})
	charRepo := &premiumHandlerCharacterRepo{char: char}

	svc := appexplorermedal.NewService(featureRepo, loadExplorerMedalTestGameData(t))
	svc.SetCharacterRepository(charRepo)

	h := NewHandler(nil, zap.NewNop())
	h.SetExplorerMedalService(svc)
	h.SetCharacterRepository(charRepo)
	h.SetStatRefreshService(&emStatRefreshStub{maxHPBonus: 50})

	tr := &emCaptureTransport{}
	conn := rtmp.NewConnection(11, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("92")
	rpcCtx := &rtmp.RPCContext{ConnID: 11, CharacterID: "92", Context: ctx, Connection: conn}

	assertStatPushed := func(label string) {
		t.Helper()
		hasStatUPP := false
		hasView := false
		for _, c := range tr.cmds {
			if c.method == "onInitViewProp" {
				hasView = true
			}
			if c.method == "onUPP" && len(c.args) > 0 {
				if m, ok := c.args[0].(map[string]interface{}); ok {
					if _, okHP := m["hpMax"]; okHP {
						hasStatUPP = true
					}
				}
			}
		}
		if !hasStatUPP || !hasView {
			t.Fatalf("%s expected stat onUPP + onInitViewProp, got %+v", label, tr.cmds)
		}
	}

	if _, err := h.LevelUpEMedal(rpcCtx, nil); err != nil {
		t.Fatalf("LevelUpEMedal err=%v", err)
	}
	assertStatPushed("LevelUpEMedal")

	tr.cmds = nil
	if _, err := h.LevelUpEMedalByGold(rpcCtx, []interface{}{float64(92), float64(1)}); err != nil {
		t.Fatalf("LevelUpEMedalByGold err=%v", err)
	}
	assertStatPushed("LevelUpEMedalByGold")
}
