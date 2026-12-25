// FIX_61 R1 tests for PVPStartClient and dispatchPVPBattleStart: each player receives onUPP {currentSp} for their own
// participant once before onBattleStart, never the opponent's SP.
package pk

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type pkSPCall struct {
	method string
	args   []interface{}
}

type pkSPTransport struct {
	mu    sync.Mutex
	calls []pkSPCall
}

func (t *pkSPTransport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, pkSPCall{method: m, args: a})
	return nil
}
func (t *pkSPTransport) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return t.WriteCommand(ctx, m, a)
}
func (t *pkSPTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *pkSPTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *pkSPTransport) Kind() string                                          { return "mock" }
func (t *pkSPTransport) Close() error                                          { return nil }

type pkSPPetRepo struct{ domainpet.Repository }

func (pkSPPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}

type pkSPSettingsRepo struct {
	domainchar.InterfaceSettingsRepository
}

func (pkSPSettingsRepo) GetByCharacterID(context.Context, int64) (map[string]interface{}, error) {
	return map[string]interface{}{"apvp": true}, nil
}

func assertSPBeforeBattleStart(t *testing.T, label string, calls []pkSPCall, wantSP int) {
	t.Helper()
	uppIdx, uppCount, startIdx := -1, 0, -1
	for i, c := range calls {
		if c.method == "onUPP" {
			if payload, ok := c.args[0].(map[string]interface{}); ok {
				if sp, ok := payload["currentSp"]; ok {
					uppCount++
					if sp != wantSP {
						t.Fatalf("%s: onUPP currentSp = %v, want %d", label, sp, wantSP)
					}
					if uppIdx == -1 {
						uppIdx = i
					}
				}
			}
		}
		if c.method == "onBattleStart" && startIdx == -1 {
			startIdx = i
		}
	}
	if uppCount != 1 {
		t.Fatalf("%s: expected 1 onUPP currentSp callback, got %d (%v)", label, uppCount, calls)
	}
	if startIdx == -1 || uppIdx >= startIdx {
		t.Fatalf("%s: expected onUPP (idx %d) before onBattleStart (idx %d)", label, uppIdx, startIdx)
	}
}

func TestFIX61_R1_PVPStartClientSyncsSPPerPlayer(t *testing.T) {
	c1 := &domainchar.Character{ID: 1, Name: "P1", Level: 80, MapID: 10, PosX: 1, PosY: 1, MaxHP: 1000, CurrentHP: 1000, MaxMP: 500, CurrentMP: 500, MaxSP: 150, CurrentSP: 10}
	c2 := &domainchar.Character{ID: 2, Name: "P2", Level: 80, MapID: 10, PosX: 2, PosY: 1, MaxHP: 1000, CurrentHP: 1000, MaxMP: 500, CurrentMP: 500, MaxSP: 150, CurrentSP: 45}
	charRepo := memrepo.NewCharacters(c1, c2)
	combatSvc := appcombat.NewService(postgres.NewInMemoryBattleRepository(), nil, nil, charRepo, nil, pkSPPetRepo{}, zap.NewNop())

	server := rtmp.NewServer(config.RTMPConfig{}, zap.NewNop(), rtmp.NewRPCDispatcher(zap.NewNop()))
	tr1, tr2 := &pkSPTransport{}, &pkSPTransport{}
	conn1 := server.AllocateConnection()
	conn1.SetTransport(tr1)
	conn1.SetCharacter("1")
	conn1.SetSceneInfo(10, 1)
	conn2 := server.AllocateConnection()
	conn2.SetTransport(tr2)
	conn2.SetCharacter("2")
	conn2.SetSceneInfo(10, 2)

	h := NewHandler(nil, server, zap.NewNop())
	h.SetCharacterService(appchar.NewService(charRepo, zap.NewNop()))
	h.SetCombatService(combatSvc)
	h.SetInterfaceSettingsRepository(pkSPSettingsRepo{})

	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn1}
	if _, err := h.PVPStartClient(ctx, []interface{}{float64(2)}); err != nil {
		t.Fatalf("PVPStartClient err: %v", err)
	}
	assertSPBeforeBattleStart(t, "attacker", tr1.calls, 150)
	assertSPBeforeBattleStart(t, "target", tr2.calls, 150)

	trA, trB := &pkSPTransport{}, &pkSPTransport{}
	cA := rtmp.NewConnection(3, nil, nil, zap.NewNop())
	cA.SetTransport(trA)
	cB := rtmp.NewConnection(4, nil, nil, zap.NewNop())
	cB.SetTransport(trB)
	b := combatdomain.NewBattle(combatdomain.BattleTypePVP, 10)
	b.AddParticipant(&combatdomain.Participant{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 111})
	b.AddParticipant(&combatdomain.Participant{ID: "2", EntityID: 2, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SideEnemy, IsAlive: true, MaxSP: 150, CurrentSP: 122})
	h.dispatchPVPBattleStart(cA, b, b.ToDTO()["cList"], 1, false)
	h.dispatchPVPBattleStart(cB, b, b.ToDTO()["cList"], 2, true)
	assertSPBeforeBattleStart(t, "distinct_p1", trA.calls, 111)
	assertSPBeforeBattleStart(t, "distinct_p2", trB.calls, 122)
}
